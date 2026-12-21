// Package lab runs a lesson's lab on the learner's machine
// (`fromscratch lab <lesson-id>`):
//
//   - terminal / break-fix with env docker:<image>: a throwaway container
//     (512 MB, 256 pids, 1 CPU, --init) with the work dir at /lab. It starts on
//     the default bridge network; setup runs once as root (bash -e, umask 022)
//     and then the container is disconnected unless a step needs the internet.
//     Checks run as root with `bash -c` in /lab (60 s timeout).
//   - env docker:ubuntu-24.04-systemd: systemd as PID 1 in a PRIVILEGED
//     container, built locally on first use. Opt-in only (--allow-privileged or
//     an explicit y/N), separate name prefix, work dir copied in, never mounted.
//   - env local: checks run with `bash -lc` in the work dir (after a warning).
//   - cpp: compile main.cpp with g++ and compare each test's output.
//
// Other kinds print the steps only.
package lab

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
	"github.com/dharunashokkumar/from-scratch/cli/internal/client"
)

// Options for a lab run.
type Options struct {
	LessonID        string
	Dir             string // work dir; default ~/.local/share/fromscratch/labs/<id>
	Keep            bool   // keep the container at exit
	Check           bool   // non-interactive: run all checks once
	Yes             bool   // skip the local-env confirmation
	Mode            string // break-fix with steps: "free" (goal only), "guided" (steps, then goal), "" (goal first, then steps)
	Fresh           bool   // recreate the container even if one is running
	AllowPrivileged bool   // allow privileged envs (systemd); else ask, or refuse with --check
	NoSubmit        bool   // do not POST the result
	In              io.Reader
	Out             io.Writer
	Docker          string        // docker binary (default "docker")
	CheckTimeout    time.Duration // per check (default 60s)
	TestTimeout     time.Duration // per cpp test (default 5s)
	BootTimeout     time.Duration // systemd env: wait for boot (default 60s)
}

// Outcome of a run.
type Outcome struct {
	Passed      bool
	StepsPassed int
	StepsTotal  int
	Checked     bool // at least one check ran
	Log         strings.Builder
}

// Runner runs one lab.
type Runner struct {
	C     *client.Client
	O     Options
	lines chan string
	now   func() time.Time // clock for time limits (tests)
}

var idRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// ValidID checks a lesson id is safe to use in paths and container names.
func ValidID(id string) error {
	if !idRe.MatchString(id) || strings.Contains(id, "..") {
		return fmt.Errorf("invalid lesson id %q", id)
	}
	return nil
}

// DefaultWorkDir is $XDG_DATA_HOME/fromscratch/labs/<id> (default
// ~/.local/share/...).
func DefaultWorkDir(id string) (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "fromscratch", "labs", id), nil
}

// ContainerName for a lesson.
func ContainerName(id string) string { return "fs-lab-" + id }

var distros = map[string]bool{"ubuntu": true, "debian": true, "alpine": true, "fedora": true, "rockylinux": true, "almalinux": true, "archlinux": true, "centos": true, "amazonlinux": true, "opensuse": true}

// DockerImage maps a lab env (docker:ubuntu-24.04) to an image (ubuntu:24.04).
// It returns "" when env is not a docker env.
func DockerImage(env string) string {
	if b, ok := BuiltEnv(env); ok {
		return b.Image
	}
	if env == EnvK3s {
		return K3sImage
	}
	if !strings.HasPrefix(env, "docker:") {
		return ""
	}
	if env == EnvUbuntuSystemd {
		return SystemdImage
	}
	if env == EnvPostgres {
		return PostgresImage
	}
	if env == EnvDind {
		return DindImage
	}
	if env == EnvK3s {
		return K3sImage
	}
	if b, ok := BuiltEnv(env); ok {
		return b.Image
	}
	s := strings.TrimPrefix(env, "docker:")
	if s == "" || strings.ContainsAny(s, ":/@") {
		return s
	}
	if i := strings.Index(s, "-"); i > 0 && distros[s[:i]] {
		return s[:i] + ":" + s[i+1:]
	}
	if i := strings.LastIndex(s, "-"); i > 0 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
		return s[:i] + ":" + s[i+1:]
	}
	return s
}

func (r *Runner) printf(format string, a ...any) { fmt.Fprintf(r.O.Out, format, a...) }

// readLine returns the next input line; false on EOF or when ctx is done
// (Ctrl-C), which callers treat as quit so cleanup still runs.
func (r *Runner) readLine(ctx context.Context) (string, bool) {
	if r.lines == nil {
		r.lines = make(chan string)
		go func(in io.Reader, ch chan<- string) {
			br := bufio.NewReader(in)
			for {
				line, err := br.ReadString('\n')
				if line != "" || err == nil {
					ch <- strings.TrimSpace(line)
				}
				if err != nil {
					close(ch)
					return
				}
			}
		}(r.O.In, r.lines)
	}
	select {
	case <-ctx.Done():
		r.printf("\n")
		return "", false
	case line, ok := <-r.lines:
		return line, ok
	}
}

func (r *Runner) defaults() error {
	if err := ValidID(r.O.LessonID); err != nil {
		return err
	}
	if r.O.Out == nil {
		r.O.Out = os.Stdout
	}
	if r.O.In == nil {
		r.O.In = os.Stdin
	}
	if r.O.Docker == "" {
		r.O.Docker = "docker"
	}
	if r.O.CheckTimeout <= 0 {
		r.O.CheckTimeout = 60 * time.Second
	}
	if r.O.TestTimeout <= 0 {
		r.O.TestTimeout = 5 * time.Second
	}
	if r.O.BootTimeout <= 0 {
		r.O.BootTimeout = 60 * time.Second
	}
	if r.now == nil {
		r.now = time.Now
	}
	if r.O.Dir == "" {
		d, err := DefaultWorkDir(r.O.LessonID)
		if err != nil {
			return err
		}
		r.O.Dir = d
	}
	abs, err := filepath.Abs(r.O.Dir)
	if err != nil {
		return err
	}
	r.O.Dir = abs
	return os.MkdirAll(abs, 0o755)
}

// step is one checkable step of a lab.
type step struct {
	Prompt   string
	Check    string
	Hints    []string // revealed one at a time
	Solution string   // offered after failed checks, never in --check mode
	Rubric   []string // self-review list shown after the step passes
	Goal     bool     // the break-fix goal
}

// steps returns the checkable steps. A break-fix lab's goal/check (with the
// lab's hints and solution) comes first when the learner works through the lab,
// because its other steps build on the fixed system. In --check mode it is
// checked last: goal checks often restart services (lesson 13), which would
// spoil step checks that look at the state the learner left.
func steps(s *protocol.LabSpec, checkMode bool) []step {
	var out []step
	for _, st := range s.Steps {
		var h []string
		if strings.TrimSpace(st.Hint) != "" {
			h = []string{st.Hint}
		}
		out = append(out, step{Prompt: st.Prompt, Check: st.Check, Hints: h, Solution: st.Solution, Rubric: st.Rubric})
	}
	if s.Check != "" {
		p := s.Goal
		if p == "" {
			p = "Fix what is broken."
		}
		g := step{Prompt: p, Check: s.Check, Hints: nonEmpty(s.Hints), Solution: s.Solution, Goal: true, Rubric: s.Rubric}
		if checkMode {
			out = append(out, g)
		} else {
			out = append([]step{g}, out...)
		}
	}
	return out
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

// Run fetches the lab and runs it.
func (r *Runner) Run(ctx context.Context) (*Outcome, error) {
	if err := r.defaults(); err != nil {
		return nil, err
	}
	spec, err := r.C.LabSpec(ctx, r.O.LessonID)
	if err != nil {
		return nil, fmt.Errorf("fetch lab: %w", err)
	}
	r.printf("Lab %s (%s, env %s)\nWork dir: %s\n\n", spec.ID, spec.Kind, orDash(spec.Env), r.O.Dir)
	var out *Outcome
	switch spec.Kind {
	case "terminal", "break-fix", "sql", "design", "go":
		if spec.Kind == "design" && spec.Env == "" {
			// A design lab without a container is pen-and-paper work.
			r.printSteps(spec)
			r.printf("\nThis design lab has no automated checks here. Work through the steps above.\n")
			return &Outcome{}, nil
		}
		switch {
		case DockerImage(spec.Env) != "":
			out, err = r.runDocker(ctx, spec)
		case spec.Env == "local" || spec.Env == "":
			out, err = r.runLocal(ctx, spec)
		default:
			return nil, fmt.Errorf("lab env %q is not supported by this CLI yet", spec.Env)
		}
	case "cpp":
		out, err = r.runCpp(ctx, spec)
	default:
		r.printSteps(spec)
		r.printf("\nAutomated checking for %q labs is not available yet. Work through the steps above.\n", spec.Kind)
		return &Outcome{}, nil
	}
	if err != nil {
		return out, err
	}
	r.submit(ctx, spec, out)
	return out, nil
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (r *Runner) printSteps(spec *protocol.LabSpec) {
	if spec.Goal != "" {
		r.printf("Goal: %s\n", strings.TrimSpace(spec.Goal))
	}
	for i, s := range spec.Steps {
		r.printf("%d. %s\n", i+1, s.Prompt)
		if s.Hint != "" {
			r.printf("   hint: %s\n", s.Hint)
		}
	}
}

func (r *Runner) submit(ctx context.Context, spec *protocol.LabSpec, out *Outcome) {
	if out == nil || !out.Checked {
		return
	}
	if ctx.Err() != nil {
		r.printf("\nInterrupted; result not sent.\n")
		return
	}
	status := "NOT PASSED"
	if out.Passed {
		status = "PASSED"
	}
	r.printf("\nResult: %s (%d/%d)\n", status, out.StepsPassed, out.StepsTotal)
	if r.O.NoSubmit {
		return
	}
	req := protocol.LabResultRequest{LabID: spec.ID, Passed: out.Passed, StepsPassed: out.StepsPassed, StepsTotal: out.StepsTotal, Output: out.Log.String()}
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	if err := r.C.PostLabResult(sctx, r.O.LessonID, req); err != nil {
		r.printf("warning: could not send the result to the server: %v\n", err)
		return
	}
	r.printf("Result sent to %s.\n", r.C.BaseURL)
}

// checkFunc runs one check; ok is exit status 0.
type checkFunc func(ctx context.Context, check string) (ok bool, output string, err error)

// solutionAfter is how many failed checks of a step unlock its solution.
const solutionAfter = 2

// walkSteps is the shared interactive/--check loop.
func (r *Runner) walkSteps(ctx context.Context, spec *protocol.LabSpec, run checkFunc) (*Outcome, error) {
	switch r.O.Mode {
	case "", "free", "guided":
	default:
		return nil, fmt.Errorf("--mode must be free or guided, not %q", r.O.Mode)
	}
	st := stepsMode(spec, r.O.Check, r.O.Mode)
	out := &Outcome{StepsTotal: len(st)}
	if len(st) == 0 {
		r.printf("This lab has no checkable steps.\n")
		return out, nil
	}
	if len(spec.Tools) > 0 && !r.O.Check {
		r.printf("Tools in this lab: %s\n\n", strings.Join(spec.Tools, ", "))
	}
	if len(spec.Rubric) > 0 && spec.Check == "" && !r.O.Check {
		// A lab-level rubric without a goal check: show it up front. With a goal
		// check it is shown after the goal passes (it would give the fix away).
		r.printf("A strong answer has:\n")
		for _, x := range spec.Rubric {
			r.printf("  - %s\n", strings.TrimSpace(x))
		}
		r.printf("\n")
	}
	var deadline time.Time
	warned := false
	if spec.TimeLimitMinutes > 0 && !r.O.Check {
		deadline = r.now().Add(time.Duration(spec.TimeLimitMinutes) * time.Minute)
		r.printf("Time limit: %d min, until %s. Nothing stops when it runs out; it is your interview clock.\n\n", spec.TimeLimitMinutes, deadline.Format("15:04"))
	}
	timeCheck := func() {
		if deadline.IsZero() || warned || r.now().Before(deadline) {
			return
		}
		warned = true
		r.printf("  Time is up: the %d min limit passed at %s. Keep going, and note how long it took.\n", spec.TimeLimitMinutes, deadline.Format("15:04"))
	}
stepLoop:
	for i, s := range st {
		r.printf("Step %d/%d: %s\n", i+1, len(st), strings.TrimSpace(s.Prompt))
		if r.O.Check && !s.Goal && len(s.Hints) == 1 {
			r.printf("  hint: %s\n", s.Hints[0])
		}
		fails, nextHint, solShown := 0, 0, false
		showSolution := func() {
			r.printf("  solution:\n%s\n", indent(strings.TrimRight(s.Solution, "\n")))
			fmt.Fprintf(&out.Log, "step %d: solution shown\n", i+1)
			solShown = true
		}
		for {
			if !r.O.Check {
				timeCheck()
				menu := "  [Enter] check   h hint   s skip   q quit"
				if s.Solution != "" && fails >= solutionAfter && !solShown {
					menu += "   v solution"
				}
				r.printf("%s > ", menu)
				line, ok := r.readLine(ctx)
				if !ok {
					line = "q"
				}
				switch strings.ToLower(line) {
				case "h", "hint":
					switch {
					case len(s.Hints) == 0:
						r.printf("  No hint for this step.\n")
					case nextHint >= len(s.Hints):
						r.printf("  No more hints (you have seen all %d).\n", len(s.Hints))
					case len(s.Hints) == 1:
						r.printf("  hint: %s\n", s.Hints[0])
						nextHint++
					default:
						r.printf("  hint %d/%d: %s\n", nextHint+1, len(s.Hints), s.Hints[nextHint])
						nextHint++
					}
					continue
				case "v", "solution":
					switch {
					case s.Solution == "":
						r.printf("  No solution for this step.\n")
					case fails < solutionAfter:
						r.printf("  The solution unlocks after %d failed checks (%d so far). Try a hint first.\n", solutionAfter, fails)
					default:
						showSolution()
					}
					continue
				case "s", "skip":
					fmt.Fprintf(&out.Log, "step %d: SKIP\n", i+1)
					r.printf("  skipped\n\n")
					continue stepLoop
				case "q", "quit":
					fmt.Fprintf(&out.Log, "quit at step %d\n", i+1)
					return out, nil
				}
			}
			if s.Check == "" && len(s.Rubric) > 0 {
				// Self-scored step: show the rubric and let the learner tick it.
				if r.O.Check {
					r.printf("  (self-scored step: skipped in --check)\n\n")
					out.StepsPassed++
					fmt.Fprintf(&out.Log, "step %d: SELF-SCORED (skipped in --check)\n", i+1)
					break
				}
				r.printf("  Self-score: does your answer have each of these?\n")
				for _, x := range s.Rubric {
					r.printf("    [ ] %s\n", strings.TrimSpace(x))
				}
				r.printf("  All of them? [y/N] ")
				line, _ := r.readLine(ctx)
				if l := strings.ToLower(strings.TrimSpace(line)); l == "y" || l == "yes" {
					out.StepsPassed++
					fmt.Fprintf(&out.Log, "step %d: SELF-SCORED yes\n", i+1)
				} else {
					fmt.Fprintf(&out.Log, "step %d: SELF-SCORED no\n", i+1)
				}
				r.printf("\n")
				break
			}
			if s.Check == "" {
				r.printf("  (no check for this step)\n\n")
				out.StepsPassed++
				break
			}
			ok, output, err := run(ctx, s.Check)
			out.Checked = true
			if err != nil {
				return out, err
			}
			if ok {
				out.StepsPassed++
				fmt.Fprintf(&out.Log, "step %d: PASS\n", i+1)
				r.printf("  PASS\n")
				if len(s.Rubric) > 0 && !r.O.Check {
					// Shown only after the pass: before, it would give the answer away.
					r.printf("  Self-review: a strong answer has\n")
					for _, x := range s.Rubric {
						r.printf("    [ ] %s\n", strings.TrimSpace(x))
					}
				}
				r.printf("\n")
				break
			}
			fails++
			fmt.Fprintf(&out.Log, "step %d: FAIL\n%s\n", i+1, clip(output, 2000))
			r.printf("  FAIL\n")
			if o := strings.TrimSpace(output); o != "" {
				r.printf("%s\n", indent(clip(o, 2000)))
			}
			if r.O.Check {
				r.printf("\n")
				break
			}
			if s.Solution != "" && fails >= solutionAfter && !solShown {
				r.printf("  show solution? [y/N] ")
				line, _ := r.readLine(ctx)
				if l := strings.ToLower(line); l == "y" || l == "yes" {
					showSolution()
				}
			}
		}
	}
	out.Passed = out.StepsPassed == out.StepsTotal
	return out, nil
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...(cut)"
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(s, "\n", "\n    ")
}

// setupScript returns the setup script: a lesson file if Setup names one,
// otherwise Setup itself as an inline script.
func (r *Runner) setupScript(ctx context.Context, spec *protocol.LabSpec) (string, error) {
	s := strings.TrimSpace(spec.Setup)
	if s == "" {
		return "", nil
	}
	if fileNameRe.MatchString(s) {
		b, err := r.C.LabFile(ctx, r.O.LessonID, s)
		if err == nil {
			return string(b), nil
		}
		if !client.IsStatus(err, 404) {
			return "", fmt.Errorf("fetch setup %s: %w", s, err)
		}
	}
	return spec.Setup, nil
}

var fileNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.(sh|bash)$`)

// stepsMode applies --mode to a break-fix lab that has both a goal check and
// guided steps (Kubernetes lesson 19). --check always runs everything.
func stepsMode(s *protocol.LabSpec, checkMode bool, mode string) []step {
	st := steps(s, checkMode)
	if mode == "" && s.GoalAfterSteps {
		mode = "guided"
	}
	if checkMode || s.Check == "" || len(s.Steps) == 0 || mode == "" {
		return st
	}
	var goal []step
	var rest []step
	for _, x := range st {
		if x.Goal {
			goal = append(goal, x)
		} else {
			rest = append(rest, x)
		}
	}
	if mode == "free" {
		return goal
	}
	return append(rest, goal...) // guided
}
