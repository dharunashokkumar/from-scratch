package lab

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Lab envs whose image the CLI builds locally on first use from an embedded
// build context (images/<dir>). Building needs the internet once; the labs
// themselves run with --network none (loopback only).
const (
	EnvGo      = "go:1.26"             // Go track
	EnvGoPG    = "go:1.26-postgres-17" // Go track lesson 16: Go + PostgreSQL as PID 1
	EnvCloud   = "docker:cloud-sim"    // Cloud track: moto fake AWS + AWS CLI + Terraform
	GoImage    = "fromscratch/lab-go:1.26-1"
	GoPGImage  = "fromscratch/lab-go-pg:1.26-17-1"
	CloudImage = "fromscratch/lab-cloud:1"
)

//go:embed images
var imageFiles embed.FS

// builtEnv describes one locally built lab env.
type builtEnv struct {
	Image        string
	Dir          string        // under images/
	Postgres     bool          // postgres is PID 1 (wait for init, no --init, no command)
	Ready        string        // shell probe that exits 0 once the env is usable ("" = none)
	CheckTimeout time.Duration // minimum per-check timeout
	ChownWorkDir bool          // give /lab back to the host user after setup (learner edits code there)
	Memory       string
}

var builtEnvs = map[string]builtEnv{
	EnvGo:    {Image: GoImage, Dir: "go", CheckTimeout: 60 * time.Second, ChownWorkDir: true, Memory: "2g"},
	EnvGoPG:  {Image: GoPGImage, Dir: "go-pg", Postgres: true, CheckTimeout: 60 * time.Second, ChownWorkDir: true, Memory: "1g"},
	EnvCloud: {Image: CloudImage, Dir: "cloud", Ready: "curl -sf -o /dev/null http://127.0.0.1:4566/moto-api/", CheckTimeout: 90 * time.Second, Memory: "2g"},
}

// BuiltEnv reports the locally built env for a lab env name, if any.
func BuiltEnv(env string) (builtEnv, bool) { b, ok := builtEnvs[env]; return b, ok }

// builtRunArgs: unprivileged, offline (loopback works), work dir mounted at /lab.
func builtRunArgs(b builtEnv, s RunSpec) []string {
	a := []string{"run", "-d", "--name", s.Name, "--hostname", "lab",
		"--label", "fromscratch.lab=" + s.LessonID,
		"--network", "none", "--cpus", "2", "--memory", b.Memory, "--pids-limit", "1024"}
	if !b.Postgres {
		a = append(a, "--init")
	}
	a = append(a, s.CapArgs...)
	if s.WorkDir != "" {
		a = append(a, "-v", s.WorkDir+":/lab")
	}
	return append(a, "-w", "/lab", b.Image) // the image's own ENTRYPOINT/CMD
}

// ensureBuilt builds b.Image from its embedded context unless it exists.
func (r *Runner) ensureBuilt(ctx context.Context, b builtEnv) error {
	if _, err := r.docker(ctx, "", "image", "inspect", "--format", "{{.Id}}", b.Image); err == nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "fromscratch-image-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	root := path.Join("images", b.Dir)
	err = fs.WalkDir(imageFiles, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, root)))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := imageFiles.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o755)
	})
	if err != nil {
		return err
	}
	r.printf("Building %s (first use only: needs the internet and can take a few minutes)...\n", b.Image)
	bctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	if out, err := r.docker(bctx, "", "build", "-t", b.Image, dir); err != nil {
		return fmt.Errorf("build %s: %v\n%s", b.Image, err, clip(out, 4000))
	}
	return nil
}

// waitBuilt waits until the env is ready, then makes sure /lab exists.
func (r *Runner) waitBuilt(ctx context.Context, name string, b builtEnv) error {
	if b.Postgres {
		return r.waitPostgres(ctx, name)
	}
	if b.Ready == "" {
		return nil
	}
	r.printf("Waiting for the lab services to start...\n")
	timeout := r.O.BootTimeout
	if timeout < 90*time.Second {
		timeout = 90 * time.Second
	}
	deadline := time.Now().Add(timeout)
	for {
		if _, err := r.docker(ctx, "", "exec", name, "bash", "-c", b.Ready); err == nil {
			_, err := r.docker(ctx, "", "exec", name, "mkdir", "-p", "/lab")
			return err
		}
		if st := r.containerState(ctx, name); st != "running" {
			logs, _ := r.docker(ctx, "", "logs", "--tail", "30", name)
			return fmt.Errorf("lab container %s stopped while starting (state %q):\n%s", name, st, clip(logs, 3000))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the lab services did not start in %s", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
