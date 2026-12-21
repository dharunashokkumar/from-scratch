package lab

import (
	"bufio"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// dindFiles is the build context of DindImage: a copy of
// content/tracks/docker/.lab-env (Dockerfile, lab-entrypoint, images.txt).
//
//go:embed dind/Dockerfile dind/lab-entrypoint dind/images.txt
var dindFiles embed.FS

// DindBaseImages lists the base images preloaded into every docker:dind lab.
func DindBaseImages() []string {
	b, _ := dindFiles.ReadFile("dind/images.txt")
	var out []string
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

// dindCacheDir holds the base-images tar (~150 MB), built once per image list.
func dindCacheDir() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "fromscratch"), nil
}

// ensureDind builds DindImage (if missing) and the base-images tar (if
// missing), and returns the tar's path. Both need the internet once; the lab
// itself then runs offline.
func (r *Runner) ensureDind(ctx context.Context) (string, error) {
	if _, err := r.docker(ctx, "", "image", "inspect", "--format", "{{.Id}}", DindImage); err != nil {
		dir, err := os.MkdirTemp("", "fromscratch-dind-*")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		for _, f := range []string{"Dockerfile", "lab-entrypoint", "images.txt"} {
			b, _ := dindFiles.ReadFile("dind/" + f)
			mode := os.FileMode(0o644)
			if f == "lab-entrypoint" {
				mode = 0o755
			}
			if err := os.WriteFile(filepath.Join(dir, f), b, mode); err != nil {
				return "", err
			}
		}
		r.printf("Building %s (first use only: downloads Ubuntu and Docker packages)...\n", DindImage)
		if out, err := r.docker(ctx, "", "build", "-t", DindImage, dir); err != nil {
			return "", fmt.Errorf("build %s: %v\n%s", DindImage, err, clip(out, 4000))
		}
	}
	imgs := DindBaseImages()
	sum := sha256.Sum256([]byte(strings.Join(imgs, "\n")))
	cache, err := dindCacheDir()
	if err != nil {
		return "", err
	}
	tar := filepath.Join(cache, "lab-images-"+hex.EncodeToString(sum[:6])+".tar")
	if st, err := os.Stat(tar); err == nil && st.Size() > 0 {
		return tar, nil
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return "", err
	}
	r.printf("Saving the %d base images for Docker labs into %s (first use only)...\n", len(imgs), tar)
	var digests []string
	for _, img := range imgs {
		if out, err := r.docker(ctx, "", "pull", "-q", img); err != nil {
			return "", fmt.Errorf("pull %s: %s", img, strings.TrimSpace(out))
		}
		out, _ := r.docker(ctx, "", "image", "inspect", "--format", "{{index .RepoDigests 0}}", img)
		digests = append(digests, img+" "+strings.TrimSpace(out))
	}
	tmp := tar + ".part"
	if out, err := r.docker(ctx, "", append([]string{"save", "-o", tmp}, imgs...)...); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("docker save: %s", strings.TrimSpace(out))
	}
	if err := os.Rename(tmp, tar); err != nil {
		return "", err
	}
	// Record what was saved (tag -> digest) so a stale tar is easy to spot.
	_ = os.WriteFile(tar+".lock", []byte(strings.Join(digests, "\n")+"\n"), 0o644)
	return tar, nil
}

// ensureInternalNet creates LabInternalNet (internal: no internet) once.
func (r *Runner) ensureInternalNet(ctx context.Context) error {
	if _, err := r.docker(ctx, "", "network", "inspect", LabInternalNet); err == nil {
		return nil
	}
	if out, err := r.docker(ctx, "", "network", "create", "--internal", "--label", "fromscratch=1", LabInternalNet); err != nil {
		if _, err2 := r.docker(ctx, "", "network", "inspect", LabInternalNet); err2 == nil {
			return nil // created concurrently
		}
		return fmt.Errorf("create network %s: %s", LabInternalNet, strings.TrimSpace(out))
	}
	return nil
}

// waitDind waits until the inner daemon has loaded the base images
// (`docker image inspect registry:2` succeeds), then makes sure /lab exists.
func (r *Runner) waitDind(ctx context.Context, name string) error {
	r.printf("Waiting for the Docker daemon inside the lab to start and load base images...\n")
	timeout := r.O.BootTimeout
	if timeout < 120*time.Second {
		timeout = 120 * time.Second
	}
	deadline := time.Now().Add(timeout)
	last := "registry:2"
	if imgs := DindBaseImages(); len(imgs) > 0 {
		last = imgs[len(imgs)-1]
	}
	for {
		if _, err := r.docker(ctx, "", "exec", name, "docker", "image", "inspect", last); err == nil {
			_, err := r.docker(ctx, "", "exec", name, "mkdir", "-p", "/lab")
			return err
		}
		if st := r.containerState(ctx, name); st != "running" {
			logs, _ := r.docker(ctx, "", "logs", "--tail", "30", name)
			return fmt.Errorf("lab container %s stopped while starting (state %q):\n%s", name, st, clip(logs, 3000))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the Docker daemon in the lab did not become ready in %s", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
