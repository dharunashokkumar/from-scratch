// Package pgtest gives tests a fresh, throwaway Postgres database.
//
//	url := pgtest.URL(t)     // empty database, dropped after the test
//	st  := pgtest.Store(t)   // migrated *pg.Store on a fresh database, closed after the test
//
// Where the server comes from:
//  1. FS_TEST_DATABASE_URL, if set (CI service container). Each call creates a
//     new database t_<random> on that server and drops it in t.Cleanup.
//  2. Otherwise, if PostgreSQL binaries exist (FS_PG_BIN, or
//     /usr/lib/postgresql/<ver>/bin, newest first), one private cluster per
//     test process is created with initdb in a temp dir and started with
//     `postgres` listening only on a unix socket in that dir (no TCP). When the
//     process runs as root, initdb/postgres run as the "postgres" system user
//     (or "nobody"). The postmaster gets SIGINT when the test process exits
//     (Pdeathsig); call pgtest.Main from TestMain to also remove the temp dir.
//  3. Otherwise the test is skipped.
package pgtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg"
)

// EnvURL names the variable holding an admin URL of an existing server.
const EnvURL = "FS_TEST_DATABASE_URL"

// EnvBin names an optional directory holding initdb and postgres.
const EnvBin = "FS_PG_BIN"

var (
	once      sync.Once
	adminURL  string // URL of the maintenance database on the server
	setupErr  error
	skipMsg   string
	cluster   *exec.Cmd
	clusterMu sync.Mutex
	tempRoot  string
)

// URL returns the URL of a new, empty database that is dropped when t ends.
// It skips t when no Postgres is available.
func URL(t testing.TB) string {
	t.Helper()
	once.Do(setup)
	if skipMsg != "" {
		t.Skip(skipMsg)
	}
	if setupErr != nil {
		t.Fatalf("pgtest: %v", setupErr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	name := "t_" + randHex(8)
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("pgtest: connect admin: %v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("pgtest: create database: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c, err := pgx.Connect(ctx, adminURL)
		if err != nil {
			t.Logf("pgtest: drop %s: %v", name, err)
			return
		}
		defer c.Close(ctx)
		if _, err := c.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Logf("pgtest: drop %s: %v", name, err)
		}
	})
	u, err := withDatabase(adminURL, name)
	if err != nil {
		t.Fatalf("pgtest: %v", err)
	}
	return u
}

// Store returns a migrated *pg.Store on a fresh database, closed when t ends.
func Store(t testing.TB) *pg.Store {
	t.Helper()
	u := URL(t)
	ctx := context.Background()
	s, err := pg.Open(ctx, u)
	if err != nil {
		t.Fatalf("pgtest: open: %v", err)
	}
	t.Cleanup(s.Close)
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("pgtest: migrate: %v", err)
	}
	return s
}

// Main runs the tests, then stops the private cluster (if one was started) and
// removes its temp dir. Use it from TestMain: func TestMain(m *testing.M) { pgtest.Main(m) }
func Main(m *testing.M) {
	code := m.Run()
	Stop()
	os.Exit(code)
}

// Stop shuts down the private cluster started by this process, if any.
func Stop() {
	clusterMu.Lock()
	defer clusterMu.Unlock()
	if cluster != nil && cluster.Process != nil {
		_ = cluster.Process.Signal(syscall.SIGINT)
		done := make(chan struct{})
		go func() { _ = cluster.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			_ = cluster.Process.Kill()
		}
		cluster = nil
	}
	if tempRoot != "" {
		_ = os.RemoveAll(tempRoot)
		tempRoot = ""
	}
}

func setup() {
	if u := os.Getenv(EnvURL); u != "" {
		adminURL = u
		return
	}
	bin := findBin()
	if bin == "" {
		skipMsg = "pgtest: no Postgres: set " + EnvURL + " or install PostgreSQL server binaries"
		return
	}
	adminURL, setupErr = startCluster(bin)
}

func findBin() string {
	if b := os.Getenv(EnvBin); b != "" {
		if isExec(filepath.Join(b, "initdb")) && isExec(filepath.Join(b, "postgres")) {
			return b
		}
		return ""
	}
	if isExec("/usr/lib/postgresql/16/bin/initdb") {
		return "/usr/lib/postgresql/16/bin"
	}
	dirs, _ := filepath.Glob("/usr/lib/postgresql/*/bin")
	sort.Slice(dirs, func(i, j int) bool { return verOf(dirs[i]) > verOf(dirs[j]) })
	for _, d := range dirs {
		if isExec(filepath.Join(d, "initdb")) && isExec(filepath.Join(d, "postgres")) {
			return d
		}
	}
	return ""
}

func verOf(binDir string) int {
	v, _ := strconv.Atoi(filepath.Base(filepath.Dir(binDir)))
	return v
}

func isExec(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0
}

// runAs returns credentials for a non-root user when running as root
// (initdb and postgres refuse to run as root).
func runAs() (*syscall.Credential, error) {
	if os.Geteuid() != 0 {
		return nil, nil
	}
	for _, name := range []string{"postgres", "nobody"} {
		u, err := user.Lookup(name)
		if err != nil {
			continue
		}
		uid, err1 := strconv.Atoi(u.Uid)
		gid, err2 := strconv.Atoi(u.Gid)
		if err1 != nil || err2 != nil {
			continue
		}
		return &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), NoSetGroups: true}, nil
	}
	return nil, errors.New("running as root and no postgres/nobody user to run initdb as")
}

func startCluster(bin string) (string, error) {
	cred, err := runAs()
	if err != nil {
		return "", err
	}
	root, err := os.MkdirTemp("", "fs-pgtest-")
	if err != nil {
		return "", err
	}
	tempRoot = root
	data := filepath.Join(root, "data")
	sock := filepath.Join(root, "sock")
	for _, d := range []string{sock} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return "", err
		}
	}
	if cred != nil {
		for _, d := range []string{root, sock} {
			if err := os.Chown(d, int(cred.Uid), int(cred.Gid)); err != nil {
				return "", err
			}
		}
	}

	initdb := exec.Command(filepath.Join(bin, "initdb"),
		"-D", data, "-U", "postgres", "-A", "trust", "-E", "UTF8", "--locale=C", "--no-sync")
	initdb.Dir = root
	initdb.SysProcAttr = &syscall.SysProcAttr{Credential: cred}
	if out, err := initdb.CombinedOutput(); err != nil {
		return "", fmt.Errorf("initdb: %v\n%s", err, out)
	}

	const port = "5432" // only names the socket file; TCP is off
	logf, err := os.Create(filepath.Join(root, "postgres.log"))
	if err != nil {
		return "", err
	}
	cmd := exec.Command(filepath.Join(bin, "postgres"),
		"-D", data, "-k", sock, "-p", port,
		"-c", "listen_addresses=",
		"-c", "fsync=off",
		"-c", "synchronous_commit=off",
		"-c", "full_page_writes=off",
		"-c", "max_connections=200",
		"-c", "shared_buffers=32MB",
	)
	cmd.Dir = root
	cmd.Stdout = logf
	cmd.Stderr = logf
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: cred, Pdeathsig: syscall.SIGINT, Setpgid: true}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start postgres: %w", err)
	}
	clusterMu.Lock()
	cluster = cmd
	clusterMu.Unlock()

	u := (&url.URL{
		Scheme:   "postgres",
		User:     url.User("postgres"),
		Path:     "/postgres",
		RawQuery: url.Values{"host": {sock}, "port": {port}, "sslmode": {"disable"}}.Encode(),
	}).String()

	deadline := time.Now().Add(30 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		c, err := pgx.Connect(ctx, u)
		if err == nil {
			_ = c.Close(ctx)
			cancel()
			return u, nil
		}
		cancel()
		if time.Now().After(deadline) {
			log, _ := os.ReadFile(filepath.Join(root, "postgres.log"))
			return "", fmt.Errorf("postgres did not start: %v\n%s", err, log)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func withDatabase(raw, db string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse %s: %w", EnvURL, err)
	}
	u.Path = "/" + db
	return u.String(), nil
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
