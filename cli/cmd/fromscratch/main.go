// Command fromscratch is the learner CLI for the from-scratch platform:
// log in, create a learner workspace, run the local agent that serves
// website jobs with Claude Code, and run lesson labs.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
	"github.com/dharunashokkumar/from-scratch/cli/internal/agent"
	"github.com/dharunashokkumar/from-scratch/cli/internal/client"
	"github.com/dharunashokkumar/from-scratch/cli/internal/config"
	"github.com/dharunashokkumar/from-scratch/cli/internal/kit"
	"github.com/dharunashokkumar/from-scratch/cli/internal/lab"
)

// version is set with -ldflags "-X main.version=...".
var version = "dev"

const usage = `fromscratch: learner CLI for the from-scratch platform

Usage:
  fromscratch [--server URL] <command> [flags] [args]

Commands:
  login      Log in with a code you confirm in the browser
  logout     Forget the saved token
  whoami     Show the logged-in user
  init       Create a learner workspace from the learner kit
  update-kit Refresh a workspace's tutor files from a newer kit
  state      Show your learning state (--json for the workspace hook)
  agent      Run website jobs with your local Claude Code
  lab        Run a lesson's hands-on lab and check your work
  admin      Owner tools: review learner proposals
  version    Print the version

Global flags:
  --server URL   Server to use. Default: $FROMSCRATCH_SERVER, then the server
                 saved by login, then http://localhost:8080

Environment:
  FROMSCRATCH_SERVER   server URL
  FROMSCRATCH_TOKEN    API token (overrides the saved one)
  XDG_CONFIG_HOME      config lives in $XDG_CONFIG_HOME/fromscratch/config.json

Run "fromscratch <command> --help" for a command's flags.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type app struct {
	stdout, stderr io.Writer
	serverFlag     string
	cfgPath        string
	cfg            *config.Config
}

func run(args []string, stdout, stderr io.Writer) int {
	a := &app{stdout: stdout, stderr: stderr}
	g := flag.NewFlagSet("fromscratch", flag.ContinueOnError)
	g.SetOutput(stderr)
	g.StringVar(&a.serverFlag, "server", "", "server URL")
	g.Usage = func() { fmt.Fprint(stderr, usage) }
	if err := g.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	rest := g.Args()
	if len(rest) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	cmd, cargs := rest[0], rest[1:]
	var err error
	a.cfgPath, err = config.Path()
	if err == nil {
		a.cfg, err = config.Load(a.cfgPath)
	}
	if err != nil {
		fmt.Fprintf(stderr, "fromscratch: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var code int
	switch cmd {
	case "login":
		code = a.login(ctx, cargs)
	case "logout":
		code = a.logout(cargs)
	case "whoami":
		code = a.whoami(ctx, cargs)
	case "init":
		code = a.initCmd(cargs)
	case "update-kit":
		code = a.updateKitCmd(cargs)
	case "state":
		code = a.stateCmd(ctx, cargs)
	case "admin":
		code = a.adminCmd(ctx, cargs)
	case "agent":
		code = a.agentCmd(ctx, cargs)
	case "lab":
		code = a.labCmd(ctx, cargs)
	case "version", "--version":
		fmt.Fprintf(stdout, "fromscratch %s (%s %s/%s)\n", version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
	case "help":
		if len(cargs) > 0 {
			return run([]string{cargs[0], "--help"}, stdout, stderr)
		}
		fmt.Fprint(stdout, usage)
	default:
		fmt.Fprintf(stderr, "fromscratch: unknown command %q\n\n%s", cmd, usage)
		return 2
	}
	return code
}

// newFlags makes a subcommand flag set that also accepts --server.
func (a *app) newFlags(name, synopsis, help string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(a.stderr)
	fs.StringVar(&a.serverFlag, "server", a.serverFlag, "server URL (see fromscratch --help)")
	fs.Usage = func() {
		fmt.Fprintf(a.stderr, "Usage: fromscratch %s\n\n%s\nFlags:\n", synopsis, help)
		fs.PrintDefaults()
	}
	return fs
}

// parse parses flags that may come before or after positional args.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		if args[0] == "--" {
			return append(pos, args[1:]...), nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

func (a *app) fail(err error) int {
	fmt.Fprintf(a.stderr, "fromscratch: %v\n", err)
	return 1
}

func flagExit(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

func (a *app) resolve() (*config.Resolved, error) {
	return config.Resolve(a.cfg, a.serverFlag, os.Getenv)
}

// authed returns a client with a token, or an error telling the user to log in.
func (a *app) authed() (*client.Client, *config.Resolved, error) {
	r, err := a.resolve()
	if err != nil {
		return nil, nil, err
	}
	if r.Token == "" {
		return nil, nil, fmt.Errorf("not logged in to %s: run `fromscratch login --server %s`", r.Server, r.Server)
	}
	return client.New(r.Server, r.Token, version), r, nil
}

// ---- login / logout / whoami ----

func (a *app) login(ctx context.Context, args []string) int {
	fs := a.newFlags("login", "login [--server URL] [--name NAME] [--open]",
		"Log in with the device-code flow: the CLI shows a code, you confirm it in\nthe browser, and the token is saved to the config file (mode 0600).\n")
	host, _ := os.Hostname()
	name := fs.String("name", "fromscratch CLI on "+host, "name for this device, shown on the website")
	open := fs.Bool("open", false, "open the verification page in the default browser")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 0 {
		fs.Usage()
		return 2
	}
	r, err := a.resolve()
	if err != nil {
		return a.fail(err)
	}
	c := client.New(r.Server, "", version)
	dl := &client.DeviceLogin{Client: c, ClientName: *name, Show: func(dc *protocol.DeviceCodeResponse) {
		u := dc.VerificationURIComplete
		if u == "" {
			u = dc.VerificationURI
		}
		if strings.HasPrefix(u, "/") {
			u = r.Server + u
		}
		fmt.Fprintf(a.stdout, "To log in, open this page in your browser:\n\n    %s\n\nand check that it shows this code:\n\n    %s\n\nWaiting for approval (Ctrl-C to cancel)...\n", u, dc.UserCode)
		if *open {
			if strings.HasPrefix(u, r.Server+"/") {
				openBrowser(u)
			} else {
				fmt.Fprintf(a.stderr, "not opening %s: it is not on %s\n", u, r.Server)
			}
		}
	}}
	tr, err := dl.Run(ctx)
	if err != nil {
		if ctx.Err() != nil {
			fmt.Fprintln(a.stderr, "\nlogin cancelled")
			return 130
		}
		return a.fail(err)
	}
	a.cfg.Server, a.cfg.Token, a.cfg.Email = r.Server, tr.AccessToken, tr.User.Email
	if err := config.Save(a.cfgPath, a.cfg); err != nil {
		return a.fail(fmt.Errorf("save token: %w", err))
	}
	fmt.Fprintf(a.stdout, "Logged in as %s\n", tr.User.Email)
	if os.Getenv(config.EnvToken) != "" {
		fmt.Fprintf(a.stderr, "note: %s is set and overrides the saved token\n", config.EnvToken)
	}
	return 0
}

func openBrowser(u string) {
	var bin string
	switch runtime.GOOS {
	case "darwin":
		bin = "open"
	case "windows":
		return
	default:
		bin = "xdg-open"
	}
	if p, err := exec.LookPath(bin); err == nil {
		cmd := exec.Command(p, u)
		_ = cmd.Start()
		go cmd.Wait()
	}
}

func (a *app) logout(args []string) int {
	fs := a.newFlags("logout", "logout", "Delete the saved token from the config file. (The token stays valid on the\nserver until you revoke it on the website.)\n")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 0 {
		fs.Usage()
		return 2
	}
	if a.cfg.Token == "" {
		fmt.Fprintln(a.stdout, "Not logged in.")
		return 0
	}
	server := a.cfg.Server
	a.cfg.Token, a.cfg.Email = "", ""
	if err := config.Save(a.cfgPath, a.cfg); err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.stdout, "Logged out of %s. Revoke the token on the website if it may have leaked.\n", server)
	return 0
}

func (a *app) whoami(ctx context.Context, args []string) int {
	fs := a.newFlags("whoami", "whoami", "Show the user the saved token belongs to.\n")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 0 {
		fs.Usage()
		return 2
	}
	c, r, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	me, err := c.Me(ctx)
	if err != nil {
		return a.fail(err)
	}
	name := me.Name
	if name == "" {
		name = "-"
	}
	fmt.Fprintf(a.stdout, "%s (%s, role %s) on %s\n", me.Email, name, me.Role, r.Server)
	return 0
}

// ---- init / update-kit ----

func (a *app) initCmd(args []string) int {
	fs := a.newFlags("init", "init [dir] [--kit DIR] [--force]",
		"Create a learner workspace from the learner kit (default dir: the kit's\ndefault_workspace, e.g. ~/from-scratch-learner). The kit's manifest.yaml\nsays what goes where: TUTOR.md becomes CLAUDE.md, claude/ becomes .claude/,\nmcp.json.tmpl becomes .mcp.json (your token, mode 0600), learner/ files are\nseeded once and never overwritten.\n\nKit lookup: --kit, $FROMSCRATCH_KIT, learner-kit/ in a from-scratch\ncheckout above the current dir, else the built-in minimal kit.\n")
	kitDir := fs.String("kit", "", "learner kit template directory")
	force := fs.Bool("force", false, "overwrite existing kit files (learner/ files are still kept)")
	inside := fs.Bool("inside-repo", false, "allow a workspace inside the platform checkout (not recommended)")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 1 {
		fs.Usage()
		return 2
	}
	dir := ""
	if len(pos) == 1 {
		dir = pos[0]
	}
	_, r, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	res, err := kit.Init(kit.Options{
		Dir: dir, KitDir: *kitDir, Force: *force, InsideRepo: *inside,
		Data: kit.TemplateData{ServerURL: r.Server, Token: r.Token, MCPURL: kit.MCPURL(r.Server, protocol.PathMCP)},
	})
	if err != nil {
		return a.fail(err)
	}
	ver := ""
	if res.KitVersion != "" {
		ver = " " + res.KitVersion
	}
	fmt.Fprintf(a.stdout, "Created learner workspace %s (kit%s: %s)\n", res.Dir, ver, res.KitSource)
	for _, f := range res.Files {
		fmt.Fprintf(a.stdout, "  %s\n", f)
	}
	for _, f := range res.Kept {
		fmt.Fprintf(a.stdout, "  %s (kept, already there)\n", f)
	}
	for _, f := range res.Unlisted {
		fmt.Fprintf(a.stderr, "warning: kit file %s is not in its manifest; not copied\n", f)
	}
	q := shellQuote(res.Dir)
	fmt.Fprintf(a.stdout, `
Next:
  1. cd %s && claude
     Run claude once in the workspace and accept the trust dialog
     ("Do you trust the files in this folder?"). Until you do, the
     workspace's permissions, hooks and the fromscratch MCP server
     are not active.
  2. Learn with your tutor in that session.
  3. fromscratch agent --dir %s
     Lets the website's "Explain deeper", "I'm stuck" and "Make me a
     lab" buttons run on your Claude Code.
`, q, q)
	return 0
}

// shellQuote quotes a path for a copy-paste shell line.
func shellQuote(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/._-~+", r))
	}) < 0 {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (a *app) updateKitCmd(args []string) int {
	fs := a.newFlags("update-kit", "update-kit [dir] [--kit DIR] [--prune] [--dry-run]",
		"Refresh a learner workspace (default: current dir) from the kit: files the\nmanifest marks `mode: copy` (CLAUDE.md, .claude/, .gitignore) are\noverwritten; learner/, .mcp.json and .claude/settings.local.json are kept.\nNew learner/ seed files are added. Needs no login.\n")
	kitDir := fs.String("kit", "", "learner kit template directory")
	prune := fs.Bool("prune", false, "delete files under .claude/ that the kit no longer has")
	dry := fs.Bool("dry-run", false, "only report what would change")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 1 {
		fs.Usage()
		return 2
	}
	dir := "."
	if len(pos) == 1 {
		dir = pos[0]
	}
	res, err := kit.Update(kit.UpdateOptions{Dir: dir, KitDir: *kitDir, Prune: *prune, DryRun: *dry})
	if err != nil {
		return a.fail(err)
	}
	would := ""
	if *dry {
		would = " (dry run: nothing written)"
	}
	fmt.Fprintf(a.stdout, "Kit %s (%s) -> %s%s\n", orDash(res.KitVersion), res.KitSource, res.Dir, would)
	list := func(label string, xs []string) {
		for _, x := range xs {
			fmt.Fprintf(a.stdout, "  %-9s %s\n", label, x)
		}
	}
	list("added", res.Added)
	list("updated", res.Updated)
	if *prune {
		list("removed", res.Removed)
	}
	list("kept", res.Kept)
	list("extra", res.Extra)
	if len(res.Extra) > 0 {
		fmt.Fprintln(a.stdout, "  (extra: not in the kit any more; --prune deletes them)")
	}
	for _, f := range res.Unlisted {
		fmt.Fprintf(a.stderr, "warning: kit file %s is not in its manifest; not copied\n", f)
	}
	if res.Changed() {
		fmt.Fprintf(a.stdout, "%d unchanged. Restart claude in the workspace to load the new files.\n", res.Unchanged)
	} else {
		fmt.Fprintf(a.stdout, "Already up to date (%d files).\n", res.Unchanged)
	}
	return 0
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// ---- state ----

// StateTimeout bounds `fromscratch state` (the SessionStart hook waits on it).
var StateTimeout = 2 * time.Second

func (a *app) stateCmd(ctx context.Context, args []string) int {
	fs := a.newFlags("state", "state [--json]",
		"Show your learning state from the server: current lesson, skill levels,\nopen proposals. --json prints the raw snapshot (the workspace's\nSessionStart hook caches it to learner/state/my_state.json). Gives up after\n2 seconds and exits non-zero on any failure.\n")
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 0 {
		fs.Usage()
		return 2
	}
	c, _, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	ctx, cancel := context.WithTimeout(ctx, StateTimeout)
	defer cancel()
	fail := func(err error) int {
		if ctx.Err() != nil {
			err = fmt.Errorf("server did not answer within %s", StateTimeout)
		}
		return a.fail(err)
	}
	if *asJSON {
		b, err := c.StateJSON(ctx)
		if err != nil {
			return fail(err)
		}
		fmt.Fprintf(a.stdout, "%s\n", b)
		return 0
	}
	s, err := c.State(ctx)
	if err != nil {
		return fail(err)
	}
	now := "no lesson in progress"
	if s.Now.Lesson != "" {
		now = clean(s.Now.Lesson)
		if s.Now.Track != "" {
			now = clean(s.Now.Track) + " / " + now
		}
	}
	fmt.Fprintf(a.stdout, "Now: %s\n", now)
	if s.Now.Goal != "" {
		fmt.Fprintf(a.stdout, "Goal: %s\n", clean(s.Now.Goal))
	}
	if s.Now.Deadline != "" {
		fmt.Fprintf(a.stdout, "Deadline: %s\n", clean(s.Now.Deadline))
	}
	ids := make([]string, 0, len(s.Skills))
	for id := range s.Skills {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	byLevel := make([][]string, 5)
	for _, id := range ids {
		l := s.Skills[id].Level
		if l < 0 {
			l = 0
		}
		if l > 4 {
			l = 4
		}
		byLevel[l] = append(byLevel[l], clean(id))
	}
	fmt.Fprintf(a.stdout, "Skills: %d\n", len(ids))
	names := []string{"unseen", "seen", "can explain", "can implement", "interview-ready"}
	for l := 4; l >= 0; l-- {
		if len(byLevel[l]) > 0 {
			fmt.Fprintf(a.stdout, "  %d %-15s %s\n", l, names[l], strings.Join(byLevel[l], ", "))
		}
	}
	fmt.Fprintf(a.stdout, "Open proposals: %d\n", s.PendingProposals)
	return 0
}

// clean makes server-supplied text safe to print on a terminal: ANSI escape
// sequences and other control characters are removed (newline and tab are
// kept), as are invalid UTF-8 bytes, so untrusted text cannot move the
// cursor, recolour or retitle the terminal.
func clean(s string) string {
	s = ansiRe.ReplaceAllString(strings.ToValidUTF8(s, ""), "")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r < 0x20 || r == 0x7f || r >= 0x80 && r < 0xa0:
			return -1
		case r == 0x200e || r == 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069:
			return -1 // bidi overrides
		}
		return r
	}, s)
}

// ansiRe: CSI, OSC (BEL or ST terminated) and other two-byte ESC sequences.
var ansiRe = regexp.MustCompile(`\x1b(\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(\x07|\x1b\\)?|[@-Z\\-_])|\x9b[0-?]*[ -/]*[@-~]`)

// oneLine is clean plus newlines/tabs folded to spaces, cut to n runes.
func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(clean(s)), " ")
	if r := []rune(s); len(r) > n {
		s = string(r[:n-1]) + "…"
	}
	return s
}

// ---- agent ----

// agentDir is the current directory when it is a workspace, else the one that
// `fromscratch init` makes by default.
func agentDir() string {
	if _, err := agent.CheckWorkspace("."); err == nil {
		return "."
	}
	if home, err := os.UserHomeDir(); err == nil {
		d := filepath.Join(home, "from-scratch-learner")
		if _, err := agent.CheckWorkspace(d); err == nil {
			return d
		}
	}
	return "."
}

func (a *app) agentCmd(ctx context.Context, args []string) int {
	fs := a.newFlags("agent", "agent [--dir DIR] [--claude PATH] [--max-turns N] [--plain]",
		"Connect to the server and run website jobs with your own Claude Code:\n  claude -p <prompt> --output-format stream-json --verbose\nin the learner workspace (made by `fromscratch init`). Only the claude\nbinary is ever run. One job at a time; reconnects automatically.\nCtrl-C stops the agent (and any running job).\n")
	dir := fs.String("dir", "", "learner workspace directory (default: this directory, else ~/from-scratch-learner)")
	claude := fs.String("claude", "claude", "path to the claude binary")
	maxTurns := fs.Int("max-turns", 0, "pass --max-turns N to claude (0 = claude's default)")
	plain := fs.Bool("plain", false, "use plain `claude -p` text output instead of stream-json")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) > 0 {
		fs.Usage()
		return 2
	}
	_, r, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	if *dir == "" {
		*dir = agentDir()
	}
	err = agent.Run(ctx, agent.Config{
		ServerURL: r.Server, Token: r.Token, Workspace: *dir,
		ClaudePath: *claude, MaxTurns: *maxTurns, Plain: *plain, Version: version,
	})
	if err != nil {
		return a.fail(err)
	}
	fmt.Fprintln(a.stderr, "fromscratch agent: stopped")
	return 0
}

// ---- lab ----

func (a *app) labCmd(ctx context.Context, args []string) int {
	fs := a.newFlags("lab", "lab <lesson-id> [--dir DIR] [--keep] [--check] [--shell] [--allow-privileged]",
		"Run a lesson's lab. Terminal and break-fix labs run in a throwaway Docker\ncontainer as root in /lab (your work dir is mounted there). Setup runs with\nnetwork access, then the lab goes offline unless a step needs the internet.\nsystemd, Docker-in-Docker and Kubernetes labs need a PRIVILEGED container: only with --allow-privileged (or a\ny/N question), and only on a throwaway VM. C++ labs compile main.cpp with\ng++ and run the tests. The result is sent to the server.\n")
	dir := fs.String("dir", "", "work dir (default ~/.local/share/fromscratch/labs/<lesson-id>)")
	keep := fs.Bool("keep", false, "keep the lab container when the CLI exits")
	check := fs.Bool("check", false, "non-interactive: run all checks once, report, exit 1 unless all pass")
	shell := fs.Bool("shell", false, "open a bash shell in the running lab container")
	yes := fs.Bool("yes", false, "do not ask before running checks of a local-env lab on this machine")
	fresh := fs.Bool("fresh", false, "start a new container even if one is running")
	noSubmit := fs.Bool("no-submit", false, "do not send the result to the server")
	allowPriv := fs.Bool("allow-privileged", false, "allow labs that need a privileged container (systemd, Docker-in-Docker, k3s); use a throwaway VM")
	mode := fs.String("mode", "", "break-fix labs with steps: free (only the goal) or guided (the steps, then the goal); default: goal first, then the steps")
	pos, err := parse(fs, args)
	if err != nil {
		return flagExit(err)
	}
	if len(pos) != 1 {
		fs.Usage()
		return 2
	}
	opts := lab.Options{LessonID: pos[0], Dir: *dir, Keep: *keep, Check: *check, Yes: *yes, Fresh: *fresh, NoSubmit: *noSubmit, AllowPrivileged: *allowPriv, Mode: *mode, Out: a.stdout}
	if *shell {
		r := &lab.Runner{O: opts}
		if err := r.Shell(ctx); err != nil {
			return a.fail(err)
		}
		return 0
	}
	c, _, err := a.authed()
	if err != nil {
		return a.fail(err)
	}
	if opts.Dir != "" {
		opts.Dir, _ = filepath.Abs(opts.Dir)
	}
	r := &lab.Runner{C: c, O: opts}
	out, err := r.Run(ctx)
	if err != nil {
		return a.fail(err)
	}
	if ctx.Err() != nil {
		return 130
	}
	if *check && out.Checked && !out.Passed {
		return 1
	}
	return 0
}
