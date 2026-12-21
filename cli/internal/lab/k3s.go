package lab

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// EnvK3s: a single-node k3s cluster inside a privileged lab container
// (Kubernetes track). Built locally on first use from images/k3s (a copy of
// content/tracks/kubernetes/.lab-env, kept in sync by a test) plus downloads
// cached in the user cache dir. Offline at lab time (internal network only).
const (
	EnvK3s   = "k8s:k3s"
	K3sImage = "fromscratch/lab-k3s:1"

	k3sVersion  = "v1.32.9%2Bk3s1"
	runcVersion = "v1.3.3"
	helmImage   = "alpine/helm:3.19.0"
)

var k3sDownloads = map[string]string{
	"k3s":                             "https://github.com/k3s-io/k3s/releases/download/" + k3sVersion + "/k3s",
	"k3s-airgap-images-amd64.tar.zst": "https://github.com/k3s-io/k3s/releases/download/" + k3sVersion + "/k3s-airgap-images-amd64.tar.zst",
	"runc":                            "https://github.com/opencontainers/runc/releases/download/" + runcVersion + "/runc.amd64",
}

// K3sRunArgs: privileged (k3s runs containerd and the kubelet), host cgroup
// namespace, its own /var/lib/rancher/k3s volume, internal network only.
func K3sRunArgs(s RunSpec) []string {
	a := []string{"run", "-d", "--name", s.Name, "--hostname", "lab",
		"--label", "fromscratch.lab=" + s.LessonID, "--label", "fromscratch.privileged=1",
		"--privileged", "--cgroupns=host", "--network", LabInternalNet,
		"--tmpfs", "/run", "--tmpfs", "/var/run",
		"-v", "/var/lib/rancher/k3s",
		"--cpus", "2", "--memory", "2g"}
	a = append(a, s.CapArgs...)
	return append(a, "-w", "/lab", K3sImage)
}

// k3sCacheDir holds the downloads and the build context (~1 GB).
func k3sCacheDir() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "fromscratch", "lab-k3s"), nil
}

func download(ctx context.Context, url, dst string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// ensureK3s builds K3sImage the way content/tracks/kubernetes/.lab-env/build.sh does.
func (r *Runner) ensureK3s(ctx context.Context) error {
	if _, err := r.docker(ctx, "", "image", "inspect", "--format", "{{.Id}}", K3sImage); err == nil {
		return nil
	}
	dir, err := k3sCacheDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	r.printf("Building %s (first use only: downloads about 1 GB into %s)...\n", K3sImage, dir)
	ents, _ := imageFiles.ReadDir("images/k3s")
	for _, e := range ents {
		b, _ := imageFiles.ReadFile(path.Join("images/k3s", e.Name()))
		if err := os.WriteFile(filepath.Join(dir, e.Name()), b, 0o755); err != nil {
			return err
		}
	}
	for name, url := range k3sDownloads {
		dst := filepath.Join(dir, name)
		if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
			continue
		}
		r.printf("  downloading %s\n", name)
		if err := download(ctx, url, dst); err != nil {
			return fmt.Errorf("download %s: %w", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "helm")); err != nil {
		if out, err := r.docker(ctx, "", "pull", "-q", helmImage); err != nil {
			return fmt.Errorf("pull %s: %s", helmImage, strings.TrimSpace(out))
		}
		out, err := r.docker(ctx, "", "create", helmImage)
		if err != nil {
			return fmt.Errorf("docker create %s: %s", helmImage, strings.TrimSpace(out))
		}
		// stdout and stderr are combined: the container id is the last line.
		lines := strings.Split(strings.TrimSpace(out), "\n")
		id := strings.TrimSpace(lines[len(lines)-1])
		cpOut, cpErr := r.docker(ctx, "", "cp", id+":/usr/bin/helm", filepath.Join(dir, "helm"))
		_, _ = r.docker(ctx, "", "rm", id)
		if cpErr != nil {
			return fmt.Errorf("copy helm: %s", strings.TrimSpace(cpOut))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "lab-images.tar")); err != nil {
		b, _ := imageFiles.ReadFile("images/k3s/images.txt")
		var imgs []string
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
				imgs = append(imgs, l)
			}
		}
		for _, img := range imgs {
			if out, err := r.docker(ctx, "", "pull", "-q", "--platform", "linux/amd64", img); err != nil {
				return fmt.Errorf("pull %s: %s", img, strings.TrimSpace(out))
			}
		}
		args := append([]string{"save", "--platform", "linux/amd64", "-o", filepath.Join(dir, "lab-images.tar")}, imgs...)
		if out, err := r.docker(ctx, "", args...); err != nil {
			return fmt.Errorf("docker save: %s", strings.TrimSpace(out))
		}
	}
	bctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	if out, err := r.docker(bctx, "", "build", "-t", K3sImage, dir); err != nil {
		return fmt.Errorf("build %s: %v\n%s", K3sImage, err, clip(out, 4000))
	}
	return nil
}

// waitK3s runs the image's lab-wait until the cluster is usable (up to 300 s:
// first boots on a busy machine can take longer than lab-wait's own 180 s).
func (r *Runner) waitK3s(ctx context.Context, name string) error {
	r.printf("Waiting for the lab's Kubernetes cluster to start (20-60 s on first boot)...\n")
	warnInotify(r)
	deadline := time.Now().Add(300 * time.Second)
	for {
		if _, err := r.docker(ctx, "", "exec", name, "lab-wait"); err == nil {
			return nil
		}
		if st := r.containerState(ctx, name); st != "running" {
			logs, _ := r.docker(ctx, "", "logs", "--tail", "30", name)
			return fmt.Errorf("lab container %s stopped while k3s was starting (state %q):\n%s", name, st, clip(logs, 3000))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the lab cluster was not ready after 300 s (see: docker logs %s)", name)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// warnInotify: containerd inside k3s needs many inotify instances; with
// several labs at once the Linux default (128) runs out.
func warnInotify(r *Runner) {
	b, err := os.ReadFile("/proc/sys/fs/inotify/max_user_instances")
	if err != nil {
		return
	}
	if n, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && n < 1024 {
		r.printf("Note: fs.inotify.max_user_instances is %d on this machine. If the cluster never becomes ready (\"too many open files\"), raise it:\n    sudo sysctl -w fs.inotify.max_user_instances=8192\n", n)
	}
}
