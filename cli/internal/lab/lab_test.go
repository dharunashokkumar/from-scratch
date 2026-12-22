package lab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
	"github.com/dharunashokkumar/from-scratch/cli/internal/client"
)

type fakeLabServer struct {
	mu      sync.Mutex
	specs   map[string]protocol.LabSpec
	files   map[string]string // "<lesson>/<name>"
	results map[string][]protocol.LabResultRequest
}

func newLabServer(t *testing.T) (*fakeLabServer, *client.Client) {
	f := &fakeLabServer{specs: map[string]protocol.LabSpec{}, files: map[string]string{}, results: map[string][]protocol.LabResultRequest{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/lessons/{id}/lab", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		s, ok := f.specs[r.PathValue("id")]
		f.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("GET /api/lessons/{id}/files/{name}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		b, ok := f.files[r.PathValue("id")+"/"+r.PathValue("name")]
		f.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(b))
	})
	mux.HandleFunc("POST /api/lessons/{id}/lab/result", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		var req protocol.LabResultRequest
		json.NewDecoder(r.Body).Decode(&req)
		f.mu.Lock()
		f.results[r.PathValue("id")] = append(f.results[r.PathValue("id")], req)
		f.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return f, client.New(srv.URL, "tok", "test")
}

func (f *fakeLabServer) result(t *testing.T, id string) protocol.LabResultRequest {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	rs := f.results[id]
	if len(rs) != 1 {
		t.Fatalf("want 1 result for %s, got %d", id, len(rs))
	}
	return rs[0]
}

func TestHelpers(t *testing.T) {
	for in, want := range map[string]string{
		"docker:ubuntu-24.04":    "ubuntu:24.04",
		"docker:debian-bookworm": "debian:bookworm",
		"docker:alpine-3.20":     "alpine:3.20",
		"docker:postgres-17":     "postgres:17",
		"docker:ubuntu:24.04":    "ubuntu:24.04",
		"docker:ghcr.io/x/y:1":   "ghcr.io/x/y:1",
		"docker:busybox":         "busybox",
		EnvUbuntuSystemd:         SystemdImage,
		"local":                  "",
	} {
		if got := DockerImage(in); got != want {
			t.Errorf("DockerImage(%q) = %q want %q", in, got, want)
		}
	}
	if c := strings.Join(Compilers("cpp:g++-14"), ","); c != "g++-14,g++" {
		t.Error(c)
	}
	if c := strings.Join(Compilers(""), ","); c != "g++" {
		t.Error(c)
	}
	if NormalizeOutput("1 2  \n3 \r\n\n\n") != "1 2\n3" {
		t.Error("normalize trailing")
	}
	if NormalizeOutput(" 1  2") != " 1  2" {
		t.Error("normalize must keep inner/leading spaces")
	}
	if a, out, err := CompileArgs("g++ -std=c++20 -O2 -Wall -o main main.cpp", "main.cpp"); err != nil || out != "main" || a[0] != "-std=c++20" {
		t.Errorf("CompileArgs: %v %q %v", a, out, err)
	}
	for _, bad := range []string{"rm -rf /", "g++ main.cpp", "g++ -o ../x main.cpp", "g++ -o x main.cpp; ls", "g++ -fplugin=x.so -o x main.cpp"} {
		if _, _, err := CompileArgs(bad, "main.cpp"); err == nil {
			t.Errorf("CompileArgs(%q) accepted", bad)
		}
	}
	for _, bad := range []string{"../x", "a/b", "", "a..b", "-x"} {
		if ValidID(bad) == nil {
			t.Errorf("ValidID(%q) accepted", bad)
		}
	}
	if ValidID("linux-permissions") != nil {
		t.Error("valid id rejected")
	}
}

func TestLocalInteractive(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["linux-files"] = protocol.LabSpec{ID: "linux-files-lab", Kind: "terminal", Env: "local", Steps: []protocol.LabStep{
		{Prompt: "Create flag", Hint: "use touch", Check: "test -f flag || { touch flag; echo not yet; false; }"},
		{Prompt: "Impossible", Check: "false"},
	}}
	dir := t.TempDir()
	var out bytes.Buffer
	r := &Runner{C: c, O: Options{LessonID: "linux-files", Dir: dir, Yes: true, In: strings.NewReader("h\n\n\ns\n"), Out: &out}}
	o, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if o.StepsPassed != 1 || o.StepsTotal != 2 || o.Passed {
		t.Fatalf("%+v\n%s", o, out.String())
	}
	for _, s := range []string{"hint: use touch", "FAIL", "not yet", "PASS", "skipped"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("output lacks %q:\n%s", s, out.String())
		}
	}
	res := f.result(t, "linux-files")
	if res.LabID != "linux-files-lab" || res.Passed || res.StepsPassed != 1 || res.StepsTotal != 2 || !strings.Contains(res.Output, "step 2: SKIP") {
		t.Fatalf("%+v", res)
	}
}

func TestLocalCheckNeedsYes(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["l"] = protocol.LabSpec{ID: "l", Kind: "terminal", Env: "local", Steps: []protocol.LabStep{{Prompt: "p", Check: "true"}}}
	r := &Runner{C: c, O: Options{LessonID: "l", Dir: t.TempDir(), Check: true, Out: &bytes.Buffer{}}}
	if _, err := r.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("got %v", err)
	}
	r = &Runner{C: c, O: Options{LessonID: "l", Dir: t.TempDir(), Check: true, Yes: true, Out: &bytes.Buffer{}}}
	o, err := r.Run(context.Background())
	if err != nil || !o.Passed {
		t.Fatalf("%+v %v", o, err)
	}
}

func TestLocalRefusesSetup(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["bf"] = protocol.LabSpec{ID: "bf", Kind: "break-fix", Env: "local", Setup: "rm -rf ~", Check: "true"}
	r := &Runner{C: c, O: Options{LessonID: "bf", Dir: t.TempDir(), Check: true, Yes: true, Out: &bytes.Buffer{}}}
	if _, err := r.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "only run in docker") {
		t.Fatalf("got %v", err)
	}
}

func TestOtherKindPrintsSteps(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["d"] = protocol.LabSpec{ID: "d", Kind: "design", Steps: []protocol.LabStep{{Prompt: "Draw the system"}}}
	var out bytes.Buffer
	o, err := (&Runner{C: c, O: Options{LessonID: "d", Dir: t.TempDir(), Out: &out}}).Run(context.Background())
	if err != nil || o.Checked || !strings.Contains(out.String(), "Draw the system") || !strings.Contains(out.String(), "no automated checks") {
		t.Fatalf("%v %s", err, out.String())
	}
}

const sumCpp = `#include <iostream>
int main() { long long a, b; std::cin >> a >> b; if (a == 0) { for (;;) {} } std::cout << a + b << "\n"; }
`

func TestCppLab(t *testing.T) {
	if _, err := exec.LookPath("g++"); err != nil {
		t.Skip("g++ not installed")
	}
	f, c := newLabServer(t)
	f.specs["dsa-sum"] = protocol.LabSpec{ID: "dsa-sum-lab", Kind: "cpp", Env: "cpp:g++-14", Starter: "main.cpp",
		Tests:   []protocol.LabTest{{Input: "1 2\n", Expected: "3\n"}, {Name: "trailing space ok", Input: "40 2", Expected: "42 \n\n"}},
		Compile: "g++ -std=c++20 -O2 -Wall -o main main.cpp", Title: "Sum two", IO: "Input: a b"}
	f.files["dsa-sum/main.cpp"] = sumCpp
	dir := t.TempDir()
	var out bytes.Buffer
	o, err := (&Runner{C: c, O: Options{LessonID: "dsa-sum", Dir: dir, Check: true, Out: &out}}).Run(context.Background())
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !o.Passed || o.StepsPassed != 2 {
		t.Fatalf("%+v\n%s", o, out.String())
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "main.cpp")); string(b) != sumCpp {
		t.Fatal("starter not written")
	}
	if r := f.result(t, "dsa-sum"); !r.Passed || r.StepsTotal != 2 {
		t.Fatalf("%+v", r)
	}

	// Existing main.cpp is kept; a hanging test times out; wrong answers fail.
	f.specs["dsa-sum2"] = protocol.LabSpec{ID: "dsa-sum2-lab", Kind: "cpp", StarterSource: "ignored because main.cpp exists",
		Tests: []protocol.LabTest{{Input: "0 1", Expected: "1"}, {Input: "2 2", Expected: "5"}, {Input: "2 2", Expected: "4"}}}
	out.Reset()
	o, err = (&Runner{C: c, O: Options{LessonID: "dsa-sum2", Dir: dir, Check: true, Out: &out, TestTimeout: 300 * time.Millisecond}}).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if o.Passed || o.StepsPassed != 1 || !strings.Contains(out.String(), "timed out") || !strings.Contains(out.String(), "expected: 5") {
		t.Fatalf("%+v\n%s", o, out.String())
	}

	// Compile error.
	os.WriteFile(filepath.Join(dir, "main.cpp"), []byte("int main( {"), 0o644)
	out.Reset()
	o, err = (&Runner{C: c, O: Options{LessonID: "dsa-sum2", Dir: dir, Check: true, Out: &out, NoSubmit: true}}).Run(context.Background())
	if err != nil || o.Passed || !strings.Contains(out.String(), "Compile FAILED") {
		t.Fatalf("%+v %v\n%s", o, err, out.String())
	}
}

func dockerOK(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("docker lab test skipped in -short mode")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skip("docker not usable: ", err)
	}
}

func containerExists(name string) bool {
	return exec.Command("docker", "inspect", name).Run() == nil
}

func TestDockerBreakFix(t *testing.T) {
	dockerOK(t)
	f, c := newLabServer(t)
	id := fmt.Sprintf("test-bf-%d", os.Getpid())
	name := ContainerName(id)
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", name).Run() })
	// The lab keeps its state outside /lab so no root-owned files land in the
	// test's temp dir.
	f.specs[id] = protocol.LabSpec{ID: id + "-lab", Kind: "break-fix", Env: "docker:ubuntu-24.04", Setup: "setup.sh",
		Steps: []protocol.LabStep{{Prompt: "state exists", Check: "test -f /root/state", Solution: "SECRET-STEP"}, {Prompt: "no network", Check: "! getent ahosts example.com"}},
		Goal:  "fix the state", Check: "grep -q fixed /root/state", Solution: "echo SECRET-FIX > /root/state", Hints: []string{"look at /root/state"}}
	f.files[id+"/setup.sh"] = "echo broken > /root/state\n"
	var out bytes.Buffer
	o, err := (&Runner{C: c, O: Options{LessonID: id, Dir: t.TempDir(), Check: true, Out: &out}}).Run(context.Background())
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if o.StepsTotal != 3 || o.StepsPassed != 2 || o.Passed {
		t.Fatalf("%+v\n%s", o, out.String())
	}
	if strings.Contains(out.String(), "SECRET") || strings.Contains(out.String(), "look at /root/state") {
		t.Fatalf("--check printed a solution or a break-fix hint:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Step 3/3: fix the state") {
		t.Fatalf("--check must check the break-fix goal last:\n%s", out.String())
	}
	if containerExists(name) {
		t.Fatal("container not removed")
	}
	if r := f.result(t, id); r.Passed || r.StepsPassed != 2 {
		t.Fatalf("%+v", r)
	}

	// --keep leaves it running; a second run reuses it (no setup) and passes
	// once the learner fixed it.
	o, err = (&Runner{C: c, O: Options{LessonID: id, Dir: t.TempDir(), Check: true, Keep: true, NoSubmit: true, Out: &out}}).Run(context.Background())
	if err != nil || !containerExists(name) {
		t.Fatalf("keep: %v", err)
	}
	if b, err := exec.Command("docker", "exec", name, "bash", "-c", "echo fixed > /root/state").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	out.Reset()
	o, err = (&Runner{C: c, O: Options{LessonID: id, Dir: t.TempDir(), Check: true, NoSubmit: true, Out: &out}}).Run(context.Background())
	if err != nil || !o.Passed || !strings.Contains(out.String(), "Reusing") {
		t.Fatalf("%+v %v\n%s", o, err, out.String())
	}
	// --check never removes a container it did not create.
	if !containerExists(name) {
		t.Fatal("--check removed a kept container")
	}
}

func TestDockerRunArgs(t *testing.T) {
	has := func(a []string, seq ...string) bool {
		j := strings.Join(a, "\x00")
		return strings.Contains("\x00"+j+"\x00", "\x00"+strings.Join(seq, "\x00")+"\x00")
	}
	plain := DockerRunArgs(RunSpec{Name: ContainerName("l1"), LessonID: "l1", WorkDir: "/w", Image: DockerImage(EnvUbuntu), CapArgs: []string{"--cap-add", "NET_ADMIN"}})
	for _, seq := range [][]string{{"--name", "fs-lab-l1"}, {"--init"}, {"--network", "bridge"}, {"--memory", "1g"}, {"--pids-limit", "512"}, {"--cpus", "2"},
		{"--cap-add", "NET_ADMIN"}, {"-v", "/w:/lab"}, {"-w", "/lab", "ubuntu:24.04", "sleep", "infinity"}} {
		if !has(plain, seq...) {
			t.Errorf("plain args lack %v: %v", seq, plain)
		}
	}
	for _, bad := range []string{"--privileged", "--cgroupns=host", "/sys/fs/cgroup:/sys/fs/cgroup:rw", "none"} {
		if has(plain, bad) {
			t.Errorf("plain args have %s: %v", bad, plain)
		}
	}
	// WorkDir is ignored for the privileged env: never mounted.
	priv := DockerRunArgs(RunSpec{Name: PrivContainerName("l13"), LessonID: "l13", WorkDir: "/w", Image: DockerImage(EnvUbuntuSystemd), Privileged: true})
	for _, seq := range [][]string{{"--name", "fs-lab-priv-l13"}, {"--privileged"}, {"--cgroupns=host"}, {"-v", "/sys/fs/cgroup:/sys/fs/cgroup:rw"},
		{"--network", "bridge"}, {"--pids-limit", "1024"}, {"--cpus", "2"}, {"-w", "/lab", SystemdImage}} {
		if !has(priv, seq...) {
			t.Errorf("privileged args lack %v: %v", seq, priv)
		}
	}
	if priv[len(priv)-1] != SystemdImage {
		t.Errorf("privileged container must run the image's /sbin/init: %v", priv)
	}
	for _, bad := range []string{"--init", "/w:/lab", "sleep"} {
		if has(priv, bad) {
			t.Errorf("privileged args have %s: %v", bad, priv)
		}
	}
	if !Privileged(EnvUbuntuSystemd) || Privileged(EnvUbuntu) || Privileged("docker:debian-12") {
		t.Error("Privileged")
	}
	if !strings.Contains(systemdDockerfile, "STOPSIGNAL SIGRTMIN+3") || !strings.Contains(systemdDockerfile, "container=docker") || !strings.Contains(systemdDockerfile, `CMD ["/sbin/init"]`) {
		t.Error("systemd Dockerfile")
	}
}

func TestCapArgs(t *testing.T) {
	a, err := CapArgs([]string{"net_admin", "CAP_NET_RAW", "NET_ADMIN", "SYS_PTRACE"}, false)
	if err != nil || strings.Join(a, " ") != "--cap-add NET_ADMIN --cap-add NET_RAW --cap-add SYS_PTRACE" {
		t.Fatalf("%v %v", a, err)
	}
	// Networking netns labs need SYS_ADMIN in the plain env; "internet" is not a cap.
	if a, err := CapArgs([]string{"SYS_ADMIN", "NET_ADMIN", "internet"}, false); err != nil || strings.Join(a, " ") != "--cap-add SYS_ADMIN --cap-add NET_ADMIN" {
		t.Fatalf("SYS_ADMIN on plain env: %v %v", a, err)
	}
	if !NeedsNetwork(&protocol.LabSpec{Needs: []string{"internet"}}) || NeedsNetwork(&protocol.LabSpec{Needs: []string{"NET_ADMIN"}}) {
		t.Fatal("NeedsNetwork with needs: internet")
	}
	if a, err := CapArgs([]string{"SYS_ADMIN"}, true); err != nil || strings.Join(a, " ") != "--cap-add SYS_ADMIN" {
		t.Fatalf("SYS_ADMIN on privileged env: %v %v", a, err)
	}
	for _, bad := range []string{"SYS_MODULE", "ALL", "DAC_READ_SEARCH"} {
		if _, err := CapArgs([]string{bad}, true); err == nil || !strings.Contains(err.Error(), "does not grant") {
			t.Errorf("%s: %v", bad, err)
		}
	}
	if a, err := CapArgs(nil, false); err != nil || len(a) != 0 {
		t.Fatal(a, err)
	}
}

func TestShellAndNetwork(t *testing.T) {
	if h := ShellHint("fs-lab-x"); h != "docker exec -it fs-lab-x bash -c 'umask 022; exec bash -l'" {
		t.Error(h)
	}
	if a := strings.Join(ShellArgs("c"), " "); a != "exec -it -w /lab c bash -c umask 022; exec bash -l" {
		t.Error(a)
	}
	if a := checkArgs("c", "true"); a[len(a)-1] != "umask 022\ntrue" || strings.Join(a[:len(a)-1], " ") != "exec -w /lab c bash -c" {
		t.Error(a)
	}
	if a := strings.Join(setupArgs("c"), " "); !strings.Contains(a, "DEBIAN_FRONTEND=noninteractive") || !strings.Contains(a, "bash -e -s") || !strings.Contains(a, "umask 022") {
		t.Error(a)
	}
	if NeedsNetwork(&protocol.LabSpec{Steps: []protocol.LabStep{{Check: "true"}}}) {
		t.Error("no step needs the internet")
	}
	if !NeedsNetwork(&protocol.LabSpec{Steps: []protocol.LabStep{{Check: "true"}, {Check: "curl x", Internet: true}}}) {
		t.Error("a step needs the internet")
	}
}

// fakeDocker writes a docker stand-in that logs its arguments and only
// answers `docker info`.
func fakeDocker(t *testing.T) (bin, log string) {
	dir := t.TempDir()
	bin, log = filepath.Join(dir, "docker"), filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\ncase \"$1\" in info) echo 29.0; exit 0;; esac\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, log
}

func TestPrivilegedOptIn(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["sd"] = protocol.LabSpec{ID: "sd", Kind: "break-fix", Env: EnvUbuntuSystemd, Setup: "true", Check: "true"}
	bin, log := fakeDocker(t)
	ran := func() string { b, _ := os.ReadFile(log); return string(b) }

	var out bytes.Buffer
	_, err := (&Runner{C: c, O: Options{LessonID: "sd", Dir: t.TempDir(), Check: true, Docker: bin, Out: &out}}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "--allow-privileged") {
		t.Fatalf("--check without --allow-privileged: %v", err)
	}
	if !strings.Contains(out.String(), PrivilegedWarning) {
		t.Errorf("no warning:\n%s", out.String())
	}
	out.Reset()
	_, err = (&Runner{C: c, O: Options{LessonID: "sd", Dir: t.TempDir(), Docker: bin, In: strings.NewReader("\n"), Out: &out}}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "cancelled") || !strings.Contains(out.String(), "throwaway VM") || !strings.Contains(out.String(), "[y/N]") {
		t.Fatalf("interactive refusal: %v\n%s", err, out.String())
	}
	if l := ran(); strings.Contains(l, "run ") || strings.Contains(l, "build") || strings.Contains(l, "inspect") {
		t.Fatalf("docker was used beyond `info` before the opt-in:\n%s", l)
	}
	// With the opt-in it goes on (the fake docker then fails the image build).
	out.Reset()
	_, err = (&Runner{C: c, O: Options{LessonID: "sd", Dir: t.TempDir(), Check: true, AllowPrivileged: true, Docker: bin, Out: &out}}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "build "+SystemdImage) || !strings.Contains(out.String(), PrivilegedWarning) {
		t.Fatalf("opt-in: %v\n%s", err, out.String())
	}
	if !strings.Contains(ran(), "build -t "+SystemdImage+" -") {
		t.Fatalf("no image build:\n%s", ran())
	}

	// Capabilities outside the allowlist are refused before docker runs.
	f.specs["cap"] = protocol.LabSpec{ID: "cap", Kind: "terminal", Env: EnvUbuntu, Needs: []string{"SYS_MODULE"}, Steps: []protocol.LabStep{{Check: "true"}}}
	_, err = (&Runner{C: c, O: Options{LessonID: "cap", Dir: t.TempDir(), Check: true, Docker: bin, Out: &out}}).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "SYS_MODULE") {
		t.Fatalf("cap: %v", err)
	}
}

func TestBreakFixInteractive(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["bfl"] = protocol.LabSpec{ID: "bfl", Kind: "break-fix", Env: "local", TimeLimitMinutes: 1,
		Goal:     "Make the counter reach 3.",
		Check:    `n=$(cat c 2>/dev/null || echo 0); n=$((n+1)); echo $n > c; [ $n -ge 3 ] || { echo "count $n"; false; }`,
		Hints:    []string{"first hint", "second hint"},
		Rubric:   []string{"reads the evidence"},
		Solution: "echo 3 > c",
		Steps:    []protocol.LabStep{{Prompt: "after the fix", Check: "true"}}}
	t0 := time.Date(2026, 12, 21, 10, 0, 0, 0, time.Local)
	calls := 0
	clock := func() time.Time {
		calls++
		if calls == 1 {
			return t0
		}
		return t0.Add(2 * time.Minute)
	}
	// h h h (all hints), v (locked), check (fail 1), check (fail 2) -> "n",
	// v (shows it), check (pass), step 2 check.
	in := "h\nh\nh\nv\n\n\nn\nv\n\n\n"
	var out bytes.Buffer
	r := &Runner{C: c, O: Options{LessonID: "bfl", Dir: t.TempDir(), Yes: true, In: strings.NewReader(in), Out: &out}, now: clock}
	o, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !o.Passed || o.StepsPassed != 2 {
		t.Fatalf("%+v\n%s", o, s)
	}
	for _, want := range []string{"Self-review: a strong answer has\n    [ ] reads the evidence", "Time limit: 1 min, until 10:01", "Time is up", "Step 1/2: Make the counter reach 3.",
		"hint 1/2: first hint", "hint 2/2: second hint", "No more hints (you have seen all 2)", "unlocks after 2 failed checks (0 so far)",
		"show solution? [y/N]", "v solution", "solution:\n    echo 3 > c", "Step 2/2: after the fix"} {
		if !strings.Contains(s, want) {
			t.Errorf("output lacks %q:\n%s", want, s)
		}
	}
	if strings.Count(s, "show solution? [y/N]") != 1 || strings.Index(s, "show solution?") < strings.Index(s, "count 2") {
		t.Errorf("solution must be offered once, after the second failure:\n%s", s)
	}
	if strings.Count(s, "Time is up") != 1 {
		t.Error("time warning repeated")
	}
	if res := f.result(t, "bfl"); !strings.Contains(res.Output, "step 1: solution shown") {
		t.Errorf("%+v", res)
	}
}

func TestDockerPlainLive(t *testing.T) {
	dockerOK(t)
	f, c := newLabServer(t)
	id := fmt.Sprintf("test-plain-%d", os.Getpid())
	name := ContainerName(id)
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", name).Run() })
	// State lives outside /lab so no root-owned files land in the temp dir.
	f.specs[id] = protocol.LabSpec{ID: id + "-lab", Kind: "terminal", Env: EnvUbuntu,
		Setup: "getent hosts example.com || true\nls /sys/class/net > /root/net-during-setup\ntouch /root/from-setup\ntest \"$DEBIAN_FRONTEND\" = noninteractive\ntest \"$PWD\" = /lab\n",
		Steps: []protocol.LabStep{
			{Prompt: "setup had network", Check: "grep -qx eth0 /root/net-during-setup"},
			{Prompt: "setup used umask 022", Check: `test "$(stat -c %a /root/from-setup)" = 644`},
			{Prompt: "checks use umask 022, root, /lab", Check: `touch /root/from-check && test "$(stat -c %a /root/from-check)" = 644 && test "$(id -u)" = 0 && test "$PWD" = /lab`},
			// not /sys/class/net: some hosts add a bonding_masters file there
			{Prompt: "offline after setup", Check: `test "$(grep : /proc/net/dev | grep -vc ' lo:')" = 0`},
			{Prompt: "third try passes", Solution: "touch /root/done",
				Check: `n=$(cat /root/n 2>/dev/null || echo 0); n=$((n+1)); echo $n > /root/n; [ $n -ge 3 ] || { echo "try $n"; false; }`},
		}}
	// 4 passing checks, then fail, fail -> "y" to the solution, then pass.
	in := "\n\n\n\n\n\ny\n\n"
	var out bytes.Buffer
	o, err := (&Runner{C: c, O: Options{LessonID: id, Dir: t.TempDir(), Keep: true, NoSubmit: true, In: strings.NewReader(in), Out: &out}}).Run(context.Background())
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	s := out.String()
	if !o.Passed || o.StepsPassed != 5 {
		t.Fatalf("%+v\n%s", o, s)
	}
	for _, want := range []string{"the lab is now offline", ShellHint(name), "show solution? [y/N]", "solution:\n    touch /root/done"} {
		if !strings.Contains(s, want) {
			t.Errorf("output lacks %q:\n%s", want, s)
		}
	}
	if strings.Count(s, "show solution?") != 1 || strings.Index(s, "show solution?") < strings.Index(s, "try 2") {
		t.Errorf("solution must be offered after the second failure only:\n%s", s)
	}
	// The learner's shell (same args as --shell, without a TTY): root, /lab, umask 022.
	args := ShellArgs(name)
	args[1] = "-i"
	cmd := exec.Command("docker", args...)
	cmd.Stdin = strings.NewReader("touch /root/from-shell; stat -c %a /root/from-shell; id -u; pwd; umask\n")
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, b)
	}
	if got := strings.Fields(string(b)); len(got) < 4 || got[len(got)-4] != "644" || got[len(got)-3] != "0" || got[len(got)-2] != "/lab" || got[len(got)-1] != "0022" {
		t.Fatalf("shell: %q", b)
	}
}

// TestDockerSystemdLive needs a privileged container and builds an image with
// apt, so it only runs with FROMSCRATCH_TEST_PRIVILEGED=1 (on a throwaway VM).
func TestDockerSystemdLive(t *testing.T) {
	if os.Getenv("FROMSCRATCH_TEST_PRIVILEGED") != "1" {
		t.Skip("privileged systemd lab test skipped: set FROMSCRATCH_TEST_PRIVILEGED=1 on a throwaway VM (needs --privileged and apt access to build " + SystemdImage + ")")
	}
	dockerOK(t)
	f, c := newLabServer(t)
	id := fmt.Sprintf("test-sd-%d", os.Getpid())
	name := PrivContainerName(id)
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", name).Run() })
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "given.txt"), []byte("hi\n"), 0o644)
	f.specs[id] = protocol.LabSpec{ID: id + "-lab", Kind: "break-fix", Env: EnvUbuntuSystemd,
		Setup: "printf '[Service]\\nExecStart=/bin/sleep infinity\\n' > /etc/systemd/system/demo.service\nsystemctl daemon-reload\n",
		Goal:  "start demo", Check: "systemctl is-active --quiet demo", Solution: "systemctl start demo",
		Steps: []protocol.LabStep{{Prompt: "pid 1 is systemd", Check: `test "$(cat /proc/1/comm)" = systemd`},
			{Prompt: "work dir copied, not mounted", Check: `grep -qx hi /lab/given.txt && ! grep -q ' /lab ' /proc/mounts`}}}
	var out bytes.Buffer
	o, err := (&Runner{C: c, O: Options{LessonID: id, Dir: dir, Check: true, AllowPrivileged: true, Keep: true, NoSubmit: true, Out: &out}}).Run(context.Background())
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if o.StepsPassed != 2 || o.Passed || strings.Contains(out.String(), "systemctl start demo") {
		t.Fatalf("%+v\n%s", o, out.String())
	}
	if b, err := exec.Command("docker", "exec", name, "systemctl", "start", "demo").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	out.Reset()
	o, err = (&Runner{C: c, O: Options{LessonID: id, Dir: dir, Check: true, AllowPrivileged: true, NoSubmit: true, Out: &out}}).Run(context.Background())
	if err != nil || !o.Passed {
		t.Fatalf("%+v %v\n%s", o, err, out.String())
	}
}

func TestPostgresRunArgs(t *testing.T) {
	if DockerImage(EnvPostgres) != PostgresImage {
		t.Fatal(DockerImage(EnvPostgres))
	}
	a := strings.Join(DockerRunArgs(RunSpec{Name: "fs-lab-d1", LessonID: "d1", WorkDir: "/w", Image: PostgresImage, Postgres: true}), " ")
	for _, want := range []string{"-e POSTGRES_HOST_AUTH_METHOD=trust", "-e POSTGRES_DB=lab", "-e PGUSER=postgres", "-e PGDATABASE=lab",
		"-v /w:/lab", "postgres:17 -c shared_preload_libraries=pg_stat_statements -c logging_collector=on -c log_lock_waits=on"} {
		if !strings.Contains(a, want) {
			t.Errorf("postgres args lack %q: %s", want, a)
		}
	}
	if strings.Contains(a, "--init") || strings.Contains(a, "sleep infinity") || strings.Contains(a, "--privileged") {
		t.Errorf("postgres must be PID 1, unprivileged: %s", a)
	}
}

func TestDindRunArgs(t *testing.T) {
	if !Privileged(EnvDind) || DockerImage(EnvDind) != DindImage {
		t.Fatal("dind must be privileged and map to DindImage")
	}
	a := strings.Join(DockerRunArgs(RunSpec{Name: "fs-lab-priv-d1", LessonID: "d1", Image: DindImage, Privileged: true, Dind: true, ImagesTar: "/c/t.tar"}), " ")
	for _, want := range []string{"--privileged", "--network " + LabInternalNet, "-v /var/lib/docker", "-v /c/t.tar:/lab-images/images.tar:ro", "-w /lab " + DindImage} {
		if !strings.Contains(a, want) {
			t.Errorf("dind args lack %q: %s", want, a)
		}
	}
	for _, bad := range []string{"bridge", "--cgroupns", "/sys/fs/cgroup", ":/lab "} {
		if strings.Contains(a, bad) {
			t.Errorf("dind args must not contain %q: %s", bad, a)
		}
	}
	if got := DindBaseImages(); len(got) != 7 || got[len(got)-1] != "registry:2" {
		t.Errorf("base images: %v", got)
	}
}

// The CLI embeds a copy of content/tracks/docker/.lab-env; fail when they drift.
func TestDindFilesMatchContent(t *testing.T) {
	src := filepath.Join("..", "..", "..", "content", "tracks", "docker", ".lab-env")
	if _, err := os.Stat(src); err != nil {
		t.Skip("content/tracks/docker/.lab-env not present")
	}
	for _, f := range []string{"Dockerfile", "lab-entrypoint", "images.txt"} {
		want, err := os.ReadFile(filepath.Join(src, f))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := dindFiles.ReadFile("dind/" + f)
		if string(got) != string(want) {
			t.Errorf("cli/internal/lab/dind/%s differs from content/tracks/docker/.lab-env/%s: copy it over", f, f)
		}
	}
}

func TestStepRubricAfterPass(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["d1"] = protocol.LabSpec{ID: "d1", Kind: "design", Env: "local", Steps: []protocol.LabStep{
		{Prompt: "Write the answer", Check: "test -f ans.txt", Rubric: []string{"names the bottleneck"}}}}
	dir := t.TempDir()
	var out bytes.Buffer
	// --check never prints the rubric.
	if _, err := (&Runner{C: c, O: Options{LessonID: "d1", Dir: dir, Check: true, Yes: true, Out: &out}}).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "names the bottleneck") {
		t.Fatalf("rubric leaked in --check:\n%s", out.String())
	}
	spec := f.specs["d1"]
	if steps(&spec, false)[0].Rubric[0] != "names the bottleneck" {
		t.Fatal("rubric not carried into steps")
	}
	// Interactive: hidden while failing, shown once the check passes.
	dir2 := t.TempDir()
	out.Reset()
	in, w := io.Pipe()
	go func() {
		w.Write([]byte("\n")) // first check: fails
		time.Sleep(200 * time.Millisecond)
		os.WriteFile(filepath.Join(dir2, "ans.txt"), []byte("x"), 0o644)
		w.Write([]byte("\n")) // second check: passes
		w.Close()
	}()
	if _, err := (&Runner{C: c, O: Options{LessonID: "d1", Dir: dir2, Yes: true, In: in, Out: &out}}).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	pass := strings.Index(s, "PASS")
	rub := strings.Index(s, "names the bottleneck")
	if pass < 0 || rub < pass {
		t.Fatalf("rubric must appear only after PASS:\n%s", s)
	}
}

func TestBuiltEnvRunArgs(t *testing.T) {
	for env, want := range map[string]string{EnvGo: GoImage, EnvGoPG: GoPGImage, EnvCloud: CloudImage} {
		if DockerImage(env) != want {
			t.Errorf("DockerImage(%s) = %q", env, DockerImage(env))
		}
		b, _ := BuiltEnv(env)
		a := strings.Join(builtRunArgs(b, RunSpec{Name: "fs-lab-x", LessonID: "x", WorkDir: "/w"}), " ")
		for _, w := range []string{"--network none", "-v /w:/lab", "-w /lab " + want} {
			if !strings.Contains(a, w) {
				t.Errorf("%s args lack %q: %s", env, w, a)
			}
		}
		if strings.Contains(a, "--privileged") || strings.HasSuffix(a, "sleep infinity") {
			t.Errorf("%s: %s", env, a)
		}
		if got := strings.Contains(a, "--init"); got == b.Postgres {
			t.Errorf("%s: --init must be off exactly when postgres is PID 1: %s", env, a)
		}
	}
	if b, _ := BuiltEnv(EnvCloud); b.CheckTimeout != 90*time.Second || b.Ready == "" {
		t.Error("cloud env: 90 s checks and a moto readiness probe")
	}
}

// The CLI embeds a copy of content/tracks/cloud/.lab-env; fail when they drift.
func TestCloudFilesMatchContent(t *testing.T) {
	src := filepath.Join("..", "..", "..", "content", "tracks", "cloud", ".lab-env")
	ents, err := os.ReadDir(src)
	if err != nil {
		t.Skip("content/tracks/cloud/.lab-env not present")
	}
	for _, e := range ents {
		want, _ := os.ReadFile(filepath.Join(src, e.Name()))
		got, err := imageFiles.ReadFile("images/cloud/" + e.Name())
		if err != nil || string(got) != string(want) {
			t.Errorf("cli/internal/lab/images/cloud/%s differs from content/tracks/cloud/.lab-env/%s: copy it over", e.Name(), e.Name())
		}
	}
}

func TestK3sAndModes(t *testing.T) {
	if !Privileged(EnvK3s) || DockerImage(EnvK3s) != K3sImage {
		t.Fatal("k3s must be privileged and map to K3sImage")
	}
	a := strings.Join(K3sRunArgs(RunSpec{Name: "fs-lab-priv-k1", LessonID: "k1"}), " ")
	for _, w := range []string{"--privileged", "--cgroupns=host", "--network " + LabInternalNet, "--hostname lab", "-v /var/lib/rancher/k3s", "--tmpfs /run"} {
		if !strings.Contains(a, w) {
			t.Errorf("k3s args lack %q: %s", w, a)
		}
	}
	spec := &protocol.LabSpec{Kind: "break-fix", Check: "goal-check", Steps: []protocol.LabStep{{Prompt: "a", Check: "a"}, {Prompt: "b", Check: "b"}}}
	names := func(st []step) string {
		var s []string
		for _, x := range st {
			s = append(s, x.Check)
		}
		return strings.Join(s, ",")
	}
	if got := names(stepsMode(spec, false, "free")); got != "goal-check" {
		t.Errorf("free: %s", got)
	}
	if got := names(stepsMode(spec, false, "guided")); got != "a,b,goal-check" {
		t.Errorf("guided: %s", got)
	}
	if got := names(stepsMode(spec, false, "")); got != "goal-check,a,b" {
		t.Errorf("default: %s", got)
	}
	if got := names(stepsMode(spec, true, "free")); got != "a,b,goal-check" {
		t.Errorf("--check runs everything: %s", got)
	}
}

// The CLI embeds a copy of content/tracks/kubernetes/.lab-env (minus build.sh); fail when they drift.
func TestK3sFilesMatchContent(t *testing.T) {
	src := filepath.Join("..", "..", "..", "content", "tracks", "kubernetes", ".lab-env")
	ents, err := os.ReadDir(src)
	if err != nil {
		t.Skip("content/tracks/kubernetes/.lab-env not present")
	}
	for _, e := range ents {
		if e.Name() == "build.sh" {
			continue // the CLI does build.sh's steps itself (k3s.go)
		}
		want, _ := os.ReadFile(filepath.Join(src, e.Name()))
		got, err := imageFiles.ReadFile("images/k3s/" + e.Name())
		if err != nil || string(got) != string(want) {
			t.Errorf("cli/internal/lab/images/k3s/%s differs from content/tracks/kubernetes/.lab-env/%s: copy it over", e.Name(), e.Name())
		}
	}
}

func TestSelfScoredStepAndGoalAfterSteps(t *testing.T) {
	f, c := newLabServer(t)
	f.specs["ir"] = protocol.LabSpec{ID: "ir", Kind: "terminal", Env: "local", Tools: []string{"roundcheck"}, Steps: []protocol.LabStep{
		{Prompt: "Score your loop", Rubric: []string{"every round >= 2.0"}}}}
	var out bytes.Buffer
	o, err := (&Runner{C: c, O: Options{LessonID: "ir", Dir: t.TempDir(), Yes: true, In: strings.NewReader("\ny\n"), Out: &out}}).Run(context.Background())
	if err != nil || !o.Passed || !strings.Contains(out.String(), "Self-score") || !strings.Contains(out.String(), "Tools in this lab: roundcheck") {
		t.Fatalf("%v %+v\n%s", err, o, out.String())
	}
	out.Reset()
	o, err = (&Runner{C: c, O: Options{LessonID: "ir", Dir: t.TempDir(), Yes: true, In: strings.NewReader("\nn\n"), Out: &out}}).Run(context.Background())
	if err != nil || o.Passed {
		t.Fatalf("self-score no must not pass: %v %+v", err, o)
	}
	spec := &protocol.LabSpec{Kind: "break-fix", Check: "goal", GoalAfterSteps: true, Steps: []protocol.LabStep{{Prompt: "a", Check: "a"}}}
	if got := stepsMode(spec, false, ""); len(got) != 2 || !got[1].Goal {
		t.Fatalf("goal_after_steps: %+v", got)
	}
}
