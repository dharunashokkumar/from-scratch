package lab

import (
	"fmt"
	"sort"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Lab envs with special handling. Every other docker:<image> env uses the
// generic DockerImage mapping and the unprivileged run args.
const (
	EnvUbuntu        = "docker:ubuntu-24.04"
	EnvUbuntuSystemd = "docker:ubuntu-24.04-systemd"
	// EnvPostgres: the official postgres:17 image with postgres as PID 1
	// (DBMS track). Learner shell, setup and checks run as root in /lab with
	// PGUSER=postgres PGDATABASE=lab (set on the container, so docker exec
	// inherits them).
	EnvPostgres = "docker:postgres-17"
	// EnvDind: Ubuntu 24.04 with its own Docker daemon (Docker track).
	// Privileged like the systemd env; no network; base images come from a
	// local `docker save` tar mounted read-only. Built from dind/ (a copy of
	// content/tracks/docker/.lab-env, kept in sync by TestDindFilesMatchContent).
	EnvDind   = "docker:dind"
	DindImage = "fromscratch/lab-dind:1"
	// LabInternalNet is a Docker network created with --internal: lab
	// containers get a real interface and address (labs use hostname -i) but
	// no route to the internet.
	LabInternalNet = "fromscratch-lab-internal"
	PostgresImage  = "postgres:17"

	// SystemdImage is built locally on first use from systemdDockerfile.
	// Bump the tag when the Dockerfile changes.
	SystemdImage = "fromscratch/ubuntu-24.04-systemd:1"
)

// systemdDockerfile: Ubuntu 24.04 with systemd as PID 1. Units that make no
// sense in a container (consoles, udev, kernel mounts) are masked.
const systemdDockerfile = `FROM ubuntu:24.04
ENV container=docker DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
 && apt-get install -y --no-install-recommends systemd systemd-sysv procps \
 && apt-get clean && rm -rf /var/lib/apt/lists/* \
 && systemctl mask getty.target console-getty.service getty@tty1.service \
      systemd-udevd.service systemd-udev-trigger.service systemd-udevd-control.socket systemd-udevd-kernel.socket \
      systemd-modules-load.service systemd-remount-fs.service systemd-firstboot.service \
      sys-kernel-debug.mount sys-kernel-tracing.mount sys-kernel-config.mount sys-fs-fuse-connections.mount \
      systemd-hwdb-update.service systemd-random-seed.service \
 && mkdir -p /lab
WORKDIR /lab
STOPSIGNAL SIGRTMIN+3
CMD ["/sbin/init"]
`

// PrivilegedWarning is printed on every run of a privileged lab.
const PrivilegedWarning = "WARNING: this lab runs a PRIVILEGED container (systemd or a Docker daemon inside needs it): it can access this machine's kernel and devices. Use a throwaway VM, not your main machine."

// Privileged reports whether a lab env needs a privileged container.
func Privileged(env string) bool { return env == EnvUbuntuSystemd || env == EnvDind || env == EnvK3s }

// PrivContainerName is the container name for a privileged lab; the distinct
// prefix keeps them easy to find (docker ps --filter name=fs-lab-priv-).
func PrivContainerName(id string) string { return "fs-lab-priv-" + id }

// allowedCaps are the capabilities a lab may ask for in `needs`; the value
// says whether the cap is only allowed in the privileged env.
// SYS_ADMIN is allowed in the plain env too: the networking track's
// `ip netns` labs need it (remounting /proc/sys inside a namespace). It is far
// narrower than --privileged (no devices, default seccomp/AppArmor stay on).
var allowedCaps = map[string]bool{"NET_ADMIN": false, "NET_RAW": false, "SYS_PTRACE": false, "SYS_ADMIN": false}

// CapArgs turns a lab's `needs` into --cap-add flags. Unknown caps, and
// SYS_ADMIN outside the privileged env, are refused.
func CapArgs(needs []string, privileged bool) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, n := range needs {
		c := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(n)), "CAP_")
		if c == "INTERNET" { // network access, not a capability (see NeedsNetwork)
			continue
		}
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		privOnly, ok := allowedCaps[c]
		if !ok {
			names := make([]string, 0, len(allowedCaps))
			for k := range allowedCaps {
				names = append(names, k)
			}
			sort.Strings(names)
			return nil, fmt.Errorf("this lab asks for capability %q, which the CLI does not grant (allowed: %s)", n, strings.Join(names, ", "))
		}
		if privOnly && !privileged {
			return nil, fmt.Errorf("this lab asks for capability %s, which is only granted in the %s env", c, EnvUbuntuSystemd)
		}
		out = append(out, "--cap-add", c)
	}
	return out, nil
}

// RunSpec describes one lab container.
type RunSpec struct {
	Name       string
	LessonID   string
	WorkDir    string // mounted at /lab, unprivileged envs only
	Image      string
	Privileged bool   // systemd env
	Postgres   bool   // postgres-17 env: image entrypoint is the server (PID 1)
	Dind       bool   // docker:dind env (also Privileged)
	ImagesTar  string // dind: host path of the base-images tar
	CapArgs    []string
}

// DockerRunArgs builds the `docker run` arguments for a lab container. The
// container starts on the default bridge network so setup can install
// packages; the runner disconnects it after setup unless a step needs the
// internet.
func DockerRunArgs(s RunSpec) []string {
	a := []string{"run", "-d",
		"--name", s.Name,
		"--hostname", "lab",
		"--label", "fromscratch.lab=" + s.LessonID,
		"--cpus", "2", // OS track: races and CPU affinity need real parallelism
	}
	if !s.Dind {
		a = append(a, "--network", "bridge")
	}
	if s.Dind {
		// A Docker daemon inside: privileged, its own /var/lib/docker volume
		// (overlay on overlay breaks builds), no network (base images are
		// preloaded from the tar), work dir copied in, never mounted.
		a = append(a,
			"--label", "fromscratch.privileged=1",
			"--privileged",
			"--network", LabInternalNet,
			"-v", "/var/lib/docker",
			"--memory", "2g",
			"--pids-limit", "2048",
		)
		if s.ImagesTar != "" {
			a = append(a, "-v", s.ImagesTar+":/lab-images/images.tar:ro")
		}
		a = append(a, s.CapArgs...)
		return append(a, "-w", "/lab", s.Image)
	}
	if s.Privileged {
		// systemd as PID 1: no --init, cgroups from the host.
		// The work dir is never mounted (files go in with docker cp).
		a = append(a,
			"--label", "fromscratch.privileged=1",
			"--privileged",
			"--cgroupns=host",
			"-v", "/sys/fs/cgroup:/sys/fs/cgroup:rw",
			"-e", "container=docker",
			"--memory", "1g",
			"--pids-limit", "1024",
		)
		a = append(a, s.CapArgs...)
		return append(a, "-w", "/lab", s.Image)
	}
	if s.Postgres {
		a = append(a, "--memory", "1g", "--pids-limit", "512",
			"-e", "POSTGRES_HOST_AUTH_METHOD=trust", "-e", "POSTGRES_DB=lab",
			"-e", "PGUSER=postgres", "-e", "PGDATABASE=lab")
		a = append(a, s.CapArgs...)
		if s.WorkDir != "" {
			a = append(a, "-v", s.WorkDir+":/lab")
		}
		return append(a, "-w", "/lab", s.Image,
			"-c", "shared_preload_libraries=pg_stat_statements", "-c", "logging_collector=on", "-c", "log_lock_waits=on")
	}
	a = append(a, "--init", "--memory", "1g", "--pids-limit", "512") // OS lab 15 needs ~520 MiB
	a = append(a, s.CapArgs...)
	if s.WorkDir != "" {
		a = append(a, "-v", s.WorkDir+":/lab")
	}
	return append(a, "-w", "/lab", s.Image, "sleep", "infinity")
}

// shellScript starts the learner's root login shell with umask 022 (docker
// exec starts processes with umask 0000).
const shellScript = "umask 022; exec bash -l"

// ShellArgs is the `docker exec` argument list for the learner's shell.
func ShellArgs(name string) []string {
	return []string{"exec", "-it", "-w", "/lab", name, "bash", "-c", shellScript}
}

// ShellHint is the command printed for the learner to copy.
func ShellHint(name string) string {
	return "docker exec -it " + name + " bash -c '" + shellScript + "'"
}

// checkArgs runs a check (or any script) as root in /lab with umask 022.
func checkArgs(name, check string) []string {
	return []string{"exec", "-w", "/lab", name, "bash", "-c", "umask 022\n" + check}
}

// setupArgs runs the setup script (on stdin) once as root with bash -e.
func setupArgs(name string) []string {
	return []string{"exec", "-i", "-w", "/lab", "-e", "DEBIAN_FRONTEND=noninteractive", name,
		"bash", "-c", "umask 022; exec bash -e -s"}
}

// NeedsNetwork reports whether any step of the lab needs the internet after
// setup; if none does, the runner disconnects the container.
func NeedsNetwork(spec *protocol.LabSpec) bool {
	for _, s := range spec.Steps {
		if s.Internet {
			return true
		}
	}
	for _, n := range spec.Needs {
		if strings.EqualFold(strings.TrimSpace(n), "internet") {
			return true
		}
	}
	return false
}
