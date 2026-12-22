// Command fromscratch-server runs the from-scratch platform.
//
//	fromscratch-server [serve]                  run the HTTP server (default)
//	fromscratch-server migrate                  apply database migrations
//	fromscratch-server validate-content [dir]   check the lesson library
//	fromscratch-server create-token --email E --name N
//	fromscratch-server create-user --email E --name N [--owner]
//	fromscratch-server version
//
// Configuration comes from FS_* environment variables (see internal/config).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/api"
	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/coach"
	"github.com/dharunashokkumar/from-scratch/backend/internal/config"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/jobs"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/mcpserver"
	"github.com/dharunashokkumar/from-scratch/backend/internal/oauth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg"
	"github.com/dharunashokkumar/from-scratch/backend/internal/web"
	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// version is set with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func usage(w io.Writer) {
	fmt.Fprint(w, `usage: fromscratch-server <command>

commands:
  serve                          run the HTTP server (default)
  migrate                        apply database migrations
  validate-content [dir]         check the lesson library (default $FS_CONTENT_DIR)
  create-token --email E --name N
                                 print a new API token for an existing user
  create-user --email E --name N [--owner]
                                 make an account and print its password once
  version                        print the version
`)
}

func run(args []string, stdout, stderr io.Writer) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, version)
		return 0
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(stderr, "config:", err)
		return 2
	}
	log := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)

	switch cmd {
	case "serve":
		if err := serve(cfg, log); err != nil {
			log.Error("server stopped", "err", err)
			return 1
		}
		return 0
	case "migrate":
		if err := migrate(cfg); err != nil {
			fmt.Fprintln(stderr, "migrate:", err)
			return 1
		}
		fmt.Fprintln(stdout, "migrations applied")
		return 0
	case "validate-content":
		dir := cfg.ContentDir
		if len(args) > 0 {
			dir = args[0]
		}
		return content.RunValidate(dir, content.Options{D2Path: cfg.D2Path, CacheDir: cfg.CacheDir}, stdout)
	case "create-token":
		return createToken(cfg, args, stdout, stderr)
	case "create-user":
		return createUser(cfg, args, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", cmd)
		usage(stderr)
		return 2
	}
}

func openStore(ctx context.Context, cfg config.Config) (*pg.Store, error) {
	if err := cfg.RequireDatabase(); err != nil {
		return nil, err
	}
	octx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	st, err := pg.Open(octx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := st.Migrate(octx); err != nil {
		st.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return st, nil
}

func migrate(cfg config.Config) error {
	st, err := openStore(context.Background(), cfg)
	if err != nil {
		return err
	}
	st.Close()
	return nil
}

func createToken(cfg config.Config, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("create-token", flag.ContinueOnError)
	fs.SetOutput(stderr)
	email := fs.String("email", "", "email of an existing user")
	name := fs.String("name", "", "token name, e.g. \"laptop\"")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *email == "" || *name == "" {
		fmt.Fprintln(stderr, "create-token: --email and --name are required")
		return 2
	}
	ctx := context.Background()
	st, err := openStore(ctx, cfg)
	if err != nil {
		fmt.Fprintln(stderr, "create-token:", err)
		return 1
	}
	defer st.Close()
	u, err := st.UserByEmail(ctx, auth.NormalizeEmail(*email))
	if err != nil {
		fmt.Fprintf(stderr, "create-token: user %q: %v\n", *email, err)
		return 1
	}
	raw, _, err := auth.NewService(st, auth.Options{}).CreateAPIToken(ctx, u, *name)
	if err != nil {
		fmt.Fprintln(stderr, "create-token:", err)
		return 1
	}
	fmt.Fprintln(stdout, raw)
	return 0
}

// createUser makes an account from the shell. Only the password goes to
// stdout, so it can be piped into a password manager; it is never stored.
func createUser(cfg config.Config, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("create-user", flag.ContinueOnError)
	fs.SetOutput(stderr)
	email := fs.String("email", "", "email of the new user")
	name := fs.String("name", "", "display name")
	owner := fs.Bool("owner", false, "make this user the owner (refused when there is one)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *email == "" || *name == "" || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "create-user: --email and --name are required, and nothing else but --owner")
		return 2
	}
	ctx := context.Background()
	st, err := openStore(ctx, cfg)
	if err != nil {
		fmt.Fprintln(stderr, "create-user:", err)
		return 1
	}
	defer st.Close()
	password, u, err := auth.NewService(st, auth.Options{}).CreateUser(ctx, *email, *name, *owner)
	if err != nil {
		fmt.Fprintln(stderr, "create-user:", err)
		return 1
	}
	fmt.Fprintf(stderr, "created %s (%s). The password is printed once; change it at %s/settings/password\n", u.Email, u.Role, cfg.BaseURL)
	fmt.Fprintln(stdout, password)
	return 0
}

// hourly runs fn now and then every hour until ctx ends.
func hourly(ctx context.Context, log *slog.Logger, what string, fn func(context.Context) error) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if err := fn(ctx); err != nil && ctx.Err() == nil {
			log.Warn(what+" failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// app is the assembled server.
type app struct {
	handler http.Handler
	store   *pg.Store
	holder  *content.Holder
	hub     *jobs.MemHub
}

// newApp opens the database (migrating it), loads content and wires every
// package onto one mux. ctx bounds background work (content watch, job sweep).
func newApp(ctx context.Context, cfg config.Config, log *slog.Logger) (*app, error) {
	st, err := openStore(ctx, cfg)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*app, error) { st.Close(); return nil, err }

	holder, problems, err := content.NewHolder(cfg.ContentDir, content.Options{D2Path: cfg.D2Path, CacheDir: cfg.CacheDir})
	if err != nil {
		return fail(fmt.Errorf("load content from %s: %w", cfg.ContentDir, err))
	}
	if errs, warns := content.CountProblems(problems); errs+warns > 0 {
		log.Warn("content has problems (run validate-content)", "errors", errs, "warnings", warns)
	}
	log.Info("content loaded", "dir", cfg.ContentDir, "lessons", len(holder.Get().Lessons))
	if cfg.Dev {
		go holder.Watch(ctx, 5*time.Second, log)
	}

	if cfg.Secret == nil {
		log.Warn("FS_SECRET not set: CSRF tokens change on every restart")
	}
	authSvc := auth.NewService(st, auth.Options{
		CookieSecure: cfg.CookieSecure,
		Registration: cfg.Registration,
		Secret:       cfg.Secret,
		TrustProxy:   cfg.TrustProxy,

		AllowOwnerSignup: cfg.OwnerSignup,
		MCPChallenge:     oauth.Challenge(cfg.BaseURL),
	})
	oauthSvc := oauth.New(st, oauth.Options{BaseURL: cfg.BaseURL, ClientIP: authSvc.ClientIP, Log: log})
	if hasOwner, err := st.HasOwner(ctx); err != nil {
		return fail(err)
	} else if !hasOwner && cfg.Registration == config.RegistrationOpen {
		if cfg.OwnerSignup {
			log.Warn("no owner yet and FS_ALLOW_OWNER_SIGNUP is set: the first person to sign up becomes the owner")
		} else {
			log.Warn("no owner yet: run create-user --owner")
		}
	}
	go hourly(ctx, log, "purge expired logins", authSvc.PurgeExpired)
	go hourly(ctx, log, "purge expired OAuth rows", oauthSvc.Purge)
	learnSvc := learn.New(st)
	gameSvc := game.New(st, learnSvc, holder.Get)
	hub := jobs.NewHub(st, log)
	coachSvc := coach.New(st, hub, gameSvc, holder.Get, log)
	hub.OnDone, hub.OnAgent = coachSvc.JobDone, coachSvc.AgentOnline
	if err := hub.Start(ctx); err != nil {
		return fail(err)
	}

	go coachSvc.Run(ctx, 30*time.Minute, hub.Online)

	mux := http.NewServeMux()
	api.New(api.Deps{
		Store: st, Lib: holder.Get, Auth: authSvc, Jobs: hub, Learn: learnSvc, Game: gameSvc,
		BaseURL: cfg.BaseURL, Version: version,
	}).Routes(mux)
	ws, err := web.New(web.Deps{
		Store: st, Lib: holder.Get, Auth: authSvc, Jobs: hub, Learn: learnSvc, Game: gameSvc, Coach: coachSvc, OAuth: oauthSvc,
		BaseURL: cfg.BaseURL, DevMode: cfg.Dev, UIDir: cfg.UIDir, DownloadDir: cfg.DownloadDir,
	})
	if err != nil {
		return fail(fmt.Errorf("web: %w", err))
	}
	ws.Routes(mux)
	oauthSvc.Routes(mux)
	tools := mcpserver.Handler(mcpserver.Deps{Store: st, Lib: holder.Get, Learn: learnSvc, Game: gameSvc, Challenge: oauth.Challenge(cfg.BaseURL)})
	mcp := oauthSvc.Protect(tools, authSvc.LoadUser(authSvc.RequireUser(tools)))
	mux.Handle(protocol.PathMCP, mcp)
	mux.Handle(protocol.PathMCP+"/", mcp)

	return &app{handler: middleware(authSvc.LimitDeviceCodes(mux), log), store: st, holder: holder, hub: hub}, nil
}

func serve(cfg config.Config, log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	a, err := newApp(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer a.store.Close()

	// Request contexts outlive the signal briefly so in-flight requests can
	// finish; long-lived SSE/WebSocket handlers end when baseCtx is cancelled.
	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           a.handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       0, // request bodies are bounded per handler; WS/SSE are long-lived
		WriteTimeout:      0, // SSE + agent WebSocket stream for minutes
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "base_url", cfg.BaseURL, "version", version, "dev", cfg.Dev)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	log.Info("shutting down")
	sctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	go func() {
		select {
		case <-time.After(3 * time.Second):
		case <-sctx.Done():
		}
		cancelBase() // end SSE streams and agent WebSockets (hijacked: not tracked by Shutdown)
	}()
	if err := srv.Shutdown(sctx); err != nil {
		_ = srv.Close()
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
