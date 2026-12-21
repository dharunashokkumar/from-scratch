package lab

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// docker runs the docker CLI (never a shell) and returns combined output.
func (r *Runner) docker(ctx context.Context, stdin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, r.O.Docker, args...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	err := cmd.Run()
	return buf.String(), err
}

// containerState is "running", "exited"/"created"/... or "" if missing.
func (r *Runner) containerState(ctx context.Context, name string) string {
	out, err := r.docker(ctx, "", "inspect", "-f", "{{.State.Status}}", name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// Shell opens a root login shell (umask 022, cwd /lab) in the running lab
// container.
func (r *Runner) Shell(ctx context.Context) error {
	if err := r.defaults(); err != nil {
		return err
	}
	name := ""
	for _, n := range []string{PrivContainerName(r.O.LessonID), ContainerName(r.O.LessonID)} {
		if r.containerState(ctx, n) == "running" {
			name = n
			break
		}
	}
	if name == "" {
		return fmt.Errorf("no running lab container for %s: start the lab first with `fromscratch lab %s`", r.O.LessonID, r.O.LessonID)
	}
	if name == PrivContainerName(r.O.LessonID) {
		fmt.Fprintln(os.Stderr, PrivilegedWarning)
	}
	cmd := exec.CommandContext(ctx, r.O.Docker, ShellArgs(name)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// confirmPrivileged enforces the opt-in for privileged envs.
func (r *Runner) confirmPrivileged(ctx context.Context) error {
	r.printf("%s\n", PrivilegedWarning)
	if r.O.AllowPrivileged {
		return nil
	}
	if r.O.Check {
		return fmt.Errorf("this lab needs a privileged container; pass --allow-privileged to run it (only on a throwaway VM, not your main machine)")
	}
	r.printf("Privileged containers can access the host kernel and devices. Run this on a throwaway VM, not your main machine.\nStart the privileged lab container? [y/N] ")
	line, _ := r.readLine(ctx)
	if l := strings.ToLower(line); l != "y" && l != "yes" {
		return fmt.Errorf("cancelled: privileged lab not started (pass --allow-privileged to skip this question)")
	}
	return nil
}

// ensureSystemdImage builds SystemdImage from the embedded Dockerfile unless
// it already exists.
func (r *Runner) ensureSystemdImage(ctx context.Context) error {
	if _, err := r.docker(ctx, "", "image", "inspect", "--format", "{{.Id}}", SystemdImage); err == nil {
		return nil
	}
	r.printf("Building %s (first use only: downloads Ubuntu packages, takes a minute or two)...\n", SystemdImage)
	out, err := r.docker(ctx, systemdDockerfile, "build", "-t", SystemdImage, "-")
	if err != nil {
		return fmt.Errorf("build %s: %v\n%s", SystemdImage, err, clip(out, 4000))
	}
	return nil
}

// waitSystemd waits until `systemctl is-system-running` says running or
// degraded.
func (r *Runner) waitSystemd(ctx context.Context, name string) error {
	r.printf("Waiting for systemd to boot...\n")
	deadline := time.Now().Add(r.O.BootTimeout)
	state := ""
	for {
		out, _ := r.docker(ctx, "", "exec", name, "systemctl", "is-system-running")
		state = strings.TrimSpace(out)
		switch state {
		case "running":
			return nil
		case "degraded":
			r.printf("systemd is up (degraded: some units failed, which is normal in a container).\n")
			return nil
		}
		if st := r.containerState(ctx, name); st != "running" {
			logs, _ := r.docker(ctx, "", "logs", "--tail", "30", name)
			return fmt.Errorf("lab container %s stopped while systemd was booting (state %q):\n%s", name, st, clip(logs, 3000))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("systemd did not finish booting in %s (state %q)", r.O.BootTimeout, state)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// copyWorkDir copies the work dir's files into /lab (privileged labs never
// mount it).
func (r *Runner) copyWorkDir(ctx context.Context, name string) error {
	ents, err := os.ReadDir(r.O.Dir)
	if err != nil || len(ents) == 0 {
		return err
	}
	if out, err := r.docker(ctx, "", "cp", r.O.Dir+string(os.PathSeparator)+".", name+":/lab"); err != nil {
		return fmt.Errorf("copy %s into the lab: %s", r.O.Dir, strings.TrimSpace(out))
	}
	return nil
}

func (r *Runner) runDocker(ctx context.Context, spec *protocol.LabSpec) (*Outcome, error) {
	priv := Privileged(spec.Env)
	caps, err := CapArgs(spec.Needs, priv)
	if err != nil {
		return nil, err
	}
	if _, err := exec.LookPath(r.O.Docker); err != nil {
		return nil, fmt.Errorf("this lab needs Docker (%s not found)", r.O.Docker)
	}
	if out, err := r.docker(ctx, "", "info", "--format", "{{.ServerVersion}}"); err != nil {
		return nil, fmt.Errorf("docker is not usable (is the daemon running and can you use it without sudo?): %s", strings.TrimSpace(out))
	}
	image := DockerImage(spec.Env)
	name := ContainerName(r.O.LessonID)
	if priv {
		if err := r.confirmPrivileged(ctx); err != nil {
			return nil, err
		}
		name = PrivContainerName(r.O.LessonID)
	}
	state := r.containerState(ctx, name)
	if state != "" && (r.O.Fresh || state != "running") {
		if out, err := r.removeContainer(ctx, name, priv); err != nil {
			return nil, fmt.Errorf("remove old container %s: %s", name, strings.TrimSpace(out))
		}
		state = ""
	}
	created := false
	if state == "running" {
		r.printf("Reusing running lab container %s (pass --fresh to start over).\n", name)
	} else {
		rs := RunSpec{Name: name, LessonID: r.O.LessonID, Image: image, Privileged: priv, Postgres: spec.Env == EnvPostgres, Dind: spec.Env == EnvDind, CapArgs: caps}
		built, isBuilt := BuiltEnv(spec.Env)
		switch {
		case isBuilt:
			if err := r.ensureBuilt(ctx, built); err != nil {
				return nil, err
			}
		case spec.Env == EnvK3s:
			if err := r.ensureK3s(ctx); err != nil {
				return nil, err
			}
			if err := r.ensureInternalNet(ctx); err != nil {
				return nil, err
			}
		case rs.Dind:
			tar, err := r.ensureDind(ctx)
			if err != nil {
				return nil, err
			}
			rs.ImagesTar = tar
			if err := r.ensureInternalNet(ctx); err != nil {
				return nil, err
			}
		case priv:
			if err := r.ensureSystemdImage(ctx); err != nil {
				return nil, err
			}
		}
		if !priv {
			rs.WorkDir = r.O.Dir
		}
		r.printf("Starting %s from %s...\n", name, image)
		args := DockerRunArgs(rs)
		if isBuilt {
			args = builtRunArgs(built, rs)
		}
		if spec.Env == EnvK3s {
			args = K3sRunArgs(rs)
		}
		out, err := r.docker(ctx, "", args...)
		if err != nil {
			return nil, fmt.Errorf("docker run: %s", strings.TrimSpace(out))
		}
		created = true
	}
	defer func() {
		// --check removes only what it created (a learner's kept container
		// survives an agent's check run).
		if r.O.Keep || (r.O.Check && !created) {
			if r.O.Keep {
				r.printf("Container %s kept. Remove it with: docker rm -f %s\n", name, name)
			}
			return
		}
		_, _ = r.removeContainer(context.WithoutCancel(ctx), name, priv)
	}()

	if created {
		if spec.Env == EnvK3s {
			if err := r.waitK3s(ctx, name); err != nil {
				return nil, err
			}
			if err := r.copyWorkDir(ctx, name); err != nil {
				return nil, err
			}
		} else if spec.Env == EnvDind {
			if err := r.waitDind(ctx, name); err != nil {
				return nil, err
			}
			if err := r.copyWorkDir(ctx, name); err != nil {
				return nil, err
			}
		} else if priv {
			if err := r.waitSystemd(ctx, name); err != nil {
				return nil, err
			}
			if err := r.copyWorkDir(ctx, name); err != nil {
				return nil, err
			}
		}
		if spec.Env == EnvPostgres {
			if err := r.waitPostgres(ctx, name); err != nil {
				return nil, err
			}
		}
		if b, ok := BuiltEnv(spec.Env); ok {
			if err := r.waitBuilt(ctx, name, b); err != nil {
				return nil, err
			}
		}
		script, err := r.setupScript(ctx, spec)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(script) != "" {
			r.printf("Running lab setup (with network access)...\n")
			// The script goes in on stdin so no copy is left in /lab.
			sctx, cancel := context.WithTimeout(ctx, 10*time.Minute) // Docker lab 20 builds a 500 MB image
			out, err := r.docker(sctx, script, setupArgs(name)...)
			cancel()
			if err != nil {
				return nil, fmt.Errorf("lab setup failed: %v\n%s", err, clip(out, 4000))
			}
		}
		if b, ok := BuiltEnv(spec.Env); ok {
			if b.ChownWorkDir && os.Getuid() > 0 {
				// Setup ran as root: hand the files back so the learner can edit them on this machine.
				own := fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
				if out, err := r.docker(ctx, "", "exec", name, "chown", "-R", own, "/lab"); err != nil {
					r.printf("warning: could not give %s back to you: %s\n", r.O.Dir, strings.TrimSpace(out))
				}
			}
			r.printf("Setup done; this lab runs offline.\n")
			if b.ChownWorkDir && !r.O.Check {
				r.printf("Edit the lab's files on this machine in %s (for example: code %s); /lab in the container is the same folder.\n", r.O.Dir, r.O.Dir)
			}
		} else if spec.Env == EnvDind || spec.Env == EnvK3s {
			r.printf("Setup done; this lab has no internet (its images are preloaded).\n")
		} else if NeedsNetwork(spec) {
			r.printf("The lab keeps network access (a step needs the internet).\n")
		} else if out, err := r.docker(ctx, "", "network", "disconnect", "bridge", name); err != nil {
			r.printf("warning: could not disconnect the lab from the network, so it still has network access: %s\n", strings.TrimSpace(out))
		} else {
			r.printf("Setup done; the lab is now offline.\n")
		}
	}
	if !r.O.Check {
		where := "Your files are in /lab (on this machine: " + r.O.Dir + ")."
		if priv {
			where = "Your files are in /lab inside the container only (this privileged lab never shares a folder with your machine)."
		}
		r.printf("\nOpen another terminal and get a root shell in the lab:\n    %s\n(or: fromscratch lab %s --shell)\n%s\n\n", ShellHint(name), r.O.LessonID, where)
	}
	run := func(ctx context.Context, check string) (bool, string, error) {
		to := r.O.CheckTimeout
		if spec.Env == EnvDind && to < 90*time.Second {
			to = 90 * time.Second // some checks wait for a container to turn healthy
		}
		if spec.Env == EnvK3s && to < 120*time.Second {
			to = 120 * time.Second // checks wait for rollouts and probes
		}
		if b, ok := BuiltEnv(spec.Env); ok && to < b.CheckTimeout {
			to = b.CheckTimeout
		}
		cctx, cancel := context.WithTimeout(ctx, to)
		defer cancel()
		out, err := r.docker(cctx, "", checkArgs(name, check)...)
		if err == nil {
			return true, out, nil
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			if cctx.Err() != nil {
				return false, out + "\n(check timed out)", nil
			}
			return false, out, nil
		}
		if cctx.Err() != nil && ctx.Err() == nil {
			return false, out + "\n(check timed out)", nil
		}
		return false, out, fmt.Errorf("run check: %w", err)
	}
	return r.walkSteps(ctx, spec, run)
}

// PrivCleanup removes cgroups that labs create in the HOST cgroup tree (the
// privileged env runs with --cgroupns=host, so they outlive the container).
// Only the lab-demo-* names that content uses are touched; v1 and v2 layouts.
const PrivCleanup = `for d in /sys/fs/cgroup/lab-demo-* /sys/fs/cgroup/*/lab-demo-*; do [ -d "$d" ] && rmdir "$d" 2>/dev/null; done; true`

// removeContainer removes a lab container; for the privileged env it first
// cleans up host-tree cgroups the lab may have made.
func (r *Runner) removeContainer(ctx context.Context, name string, priv bool) (string, error) {
	if priv && r.containerState(ctx, name) == "running" {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		_, _ = r.docker(cctx, "", "exec", name, "bash", "-c", PrivCleanup)
		cancel()
	}
	// -v also removes the anonymous /var/lib/docker volume of dind labs.
	return r.docker(ctx, "", "rm", "-f", "-v", name)
}

// waitPostgres waits for the postgres image's first-start init to finish
// ("init process complete" in the logs) and the server to accept
// connections, then makes sure /lab exists. The main postgres is PID 1 and
// is never restarted by the runner.
func (r *Runner) waitPostgres(ctx context.Context, name string) error {
	r.printf("Waiting for PostgreSQL to start...\n")
	deadline := time.Now().Add(r.O.BootTimeout)
	for {
		logs, _ := r.docker(ctx, "", "logs", name)
		if strings.Contains(logs, "init process complete") {
			if _, err := r.docker(ctx, "", "exec", name, "pg_isready", "-q", "-U", "postgres"); err == nil {
				_, err := r.docker(ctx, "", "exec", name, "mkdir", "-p", "/lab")
				return err
			}
		}
		if st := r.containerState(ctx, name); st != "running" {
			return fmt.Errorf("lab container %s stopped while PostgreSQL was starting (state %q):\n%s", name, st, clip(logs, 3000))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("PostgreSQL did not start in %s", r.O.BootTimeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
