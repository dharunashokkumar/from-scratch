package lab

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

var versionSuffix = regexp.MustCompile(`-\d+(\.\d+)*$`)

// Compilers lists compiler candidates for a cpp env, most specific first:
// cpp:g++-14 -> [g++-14 g++].
func Compilers(env string) []string {
	c := strings.TrimSpace(strings.TrimPrefix(env, "cpp:"))
	if c == "" || c == "cpp" || strings.ContainsAny(c, "/ ") {
		return []string{"g++"}
	}
	out := []string{c}
	if base := versionSuffix.ReplaceAllString(c, ""); base != c {
		out = append(out, base)
	}
	if out[len(out)-1] != "g++" {
		out = append(out, "g++")
	}
	return out
}

// NormalizeOutput collapses all whitespace so tests compare tokens.
// NormalizeOutput removes trailing spaces/tabs/CR on each line and trailing
// blank lines. Nothing else is normalised (matches the DSA track's rules).
func NormalizeOutput(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

var compileArgRe = regexp.MustCompile(`^[A-Za-z0-9_=+.,:-]+$`)

// CompileArgs turns a lab's compile command (e.g. "g++ -std=c++20 -O2 -Wall -o
// main main.cpp") into arguments for the compiler and the output binary name.
// It never uses a shell: the first word must be g++ (optionally versioned) and
// every argument must be a plain flag or a file name in the lab dir. An empty
// command gives the default build of src into "sol".
func CompileArgs(command, src string) (args []string, out string, err error) {
	if strings.TrimSpace(command) == "" {
		return []string{"-std=c++20", "-O2", "-Wall", "-o", "sol", src}, "sol", nil
	}
	f := strings.Fields(command)
	if !regexp.MustCompile(`^g\+\+(-\d+(\.\d+)*)?$`).MatchString(f[0]) {
		return nil, "", fmt.Errorf("unsupported compile command %q: must start with g++", command)
	}
	for i, a := range f[1:] {
		if !compileArgRe.MatchString(a) || strings.Contains(a, "..") || strings.HasPrefix(a, "-fplugin") || strings.HasPrefix(a, "-wrapper") {
			return nil, "", fmt.Errorf("unsupported compile argument %q", a)
		}
		if a == "-o" && i+2 < len(f) {
			out = f[i+2]
		}
	}
	if out == "" {
		return nil, "", fmt.Errorf("compile command %q has no -o <name>", command)
	}
	return f[1:], out, nil
}

type limitedBuffer struct {
	bytes.Buffer
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.max - b.Len(); room > 0 {
		if len(p) > room {
			b.Buffer.Write(p[:room])
		} else {
			b.Buffer.Write(p)
		}
	}
	return len(p), nil
}

func (r *Runner) runCpp(ctx context.Context, spec *protocol.LabSpec) (*Outcome, error) {
	src := spec.Starter
	if src == "" {
		src = "main.cpp"
	}
	if filepath.Base(src) != src || strings.HasPrefix(src, ".") {
		return nil, fmt.Errorf("bad starter file name %q", src)
	}
	path := filepath.Join(r.O.Dir, src)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		body := spec.StarterSource
		if body == "" && spec.Starter != "" {
			b, err := r.C.LabFile(ctx, r.O.LessonID, spec.Starter)
			if err != nil {
				return nil, fmt.Errorf("fetch starter %s: %w", spec.Starter, err)
			}
			body = string(b)
		}
		if body == "" {
			return nil, fmt.Errorf("no starter code for this lab; create %s yourself", path)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return nil, err
		}
		r.printf("Wrote starter code to %s\n", path)
	} else {
		r.printf("Using your existing %s\n", path)
	}
	var compiler string
	for _, c := range Compilers(spec.Env) {
		if p, err := exec.LookPath(c); err == nil {
			compiler = p
			break
		}
	}
	if compiler == "" {
		return nil, fmt.Errorf("no C++ compiler found (tried %s); install g++", strings.Join(Compilers(spec.Env), ", "))
	}
	cargs, binName, err := CompileArgs(spec.Compile, src)
	if err != nil {
		return nil, err
	}
	if spec.Title != "" {
		r.printf("\n%s\n", spec.Title)
	}
	if spec.Bugs > 0 {
		r.printf("This program has %d planted bug(s). Find and fix them all.\n", spec.Bugs)
	}
	if spec.IO != "" {
		r.printf("\nInput and output:\n%s\n", indent(strings.TrimRight(spec.IO, "\n")))
	}
	r.printSteps(&protocol.LabSpec{Steps: spec.Steps, Goal: spec.Goal})
	out := &Outcome{StepsTotal: len(spec.Tests)}
	if len(spec.Tests) == 0 {
		r.printf("This lab has no tests to check.\n")
		return out, nil
	}
	for {
		if !r.O.Check {
			r.printf("\nEdit %s, then press [Enter] to compile and test (q to quit) > ", path)
			line, ok := r.readLine(ctx)
			if !ok || strings.EqualFold(line, "q") || strings.EqualFold(line, "quit") {
				return out, nil
			}
		}
		passed, log, err := r.compileAndTest(ctx, compiler, cargs, binName, spec.Tests)
		if err != nil {
			return out, err
		}
		out.Checked = true
		out.StepsPassed = passed
		out.Passed = passed == len(spec.Tests)
		out.Log.Reset()
		out.Log.WriteString(log)
		if r.O.Check || out.Passed {
			return out, nil
		}
	}
}

func (r *Runner) compileAndTest(ctx context.Context, compiler string, cargs []string, binName string, tests []protocol.LabTest) (int, string, error) {
	var log strings.Builder
	r.printf("Compiling with %s...\n", filepath.Base(compiler))
	cmd := exec.CommandContext(ctx, compiler, cargs...)
	cmd.Dir = r.O.Dir
	cout, err := cmd.CombinedOutput()
	if len(cout) > 0 {
		r.printf("%s", cout)
	}
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return 0, "", fmt.Errorf("run compiler: %w", err)
		}
		r.printf("Compile FAILED\n")
		fmt.Fprintf(&log, "compile failed\n%s\n", clip(string(cout), 4000))
		return 0, log.String(), nil
	}
	bin := filepath.Join(r.O.Dir, binName)
	passed := 0
	for i, t := range tests {
		label := fmt.Sprintf("Test %d", i+1)
		if t.Name != "" {
			label += " (" + t.Name + ")"
		}
		tctx, cancel := context.WithTimeout(ctx, r.O.TestTimeout)
		run := exec.CommandContext(tctx, bin)
		run.Dir = r.O.Dir
		run.Stdin = strings.NewReader(t.Input)
		stdout := &limitedBuffer{max: 1 << 20}
		stderr := &limitedBuffer{max: 8 << 10}
		run.Stdout, run.Stderr = stdout, stderr
		err := run.Run()
		timedOut := tctx.Err() != nil
		cancel()
		got := NormalizeOutput(stdout.String())
		want := NormalizeOutput(t.Expected)
		switch {
		case timedOut:
			r.printf("%s: FAIL (timed out after %s)\n", label, r.O.TestTimeout)
			fmt.Fprintf(&log, "test %d: TIMEOUT\n", i+1)
		case err != nil:
			r.printf("%s: FAIL (%v)\n%s", label, err, indent(clip(stderr.String(), 1000))+"\n")
			fmt.Fprintf(&log, "test %d: CRASH %v\n", i+1, err)
		case got == want:
			passed++
			r.printf("%s: PASS\n", label)
			fmt.Fprintf(&log, "test %d: PASS\n", i+1)
		default:
			r.printf("%s: FAIL\n  input:    %s\n  expected: %s\n  got:      %s\n", label, clip(NormalizeOutput(t.Input), 200), clip(want, 200), clip(got, 200))
			fmt.Fprintf(&log, "test %d: FAIL expected %q got %q\n", i+1, clip(want, 200), clip(got, 200))
		}
	}
	r.printf("%d/%d tests passed\n", passed, len(tests))
	return passed, log.String(), nil
}
