# Requests from the Kubernetes content workstream (2026-12-21)

Owner of these items: Platform core (lab runner, deploy) unless noted.

## 1. New lab env `k8s:k3s` (needed by all 20 Kubernetes labs)
- Image `fromscratch/lab-k3s:dev`, built by `content/tracks/kubernetes/.lab-env/build.sh`
  (needs internet once: GitHub releases for k3s v1.32.9+k3s1, its airgap images,
  runc v1.3.3; Docker Hub for helm 3.19 and the 4 lab images). Big downloads go to
  `$CACHE` (default /var/cache/fromscratch/lab-k3s), never into the repo.
- Run per learner: `docker run -d --privileged --cgroupns=host --network <internal net>
  -v /var/lib/rancher/k3s fromscratch/lab-k3s:dev`, then `docker exec <c> lab-wait`.
  Learner shell: `docker exec -it -w /lab <c> bash` (root, KUBECONFIG preset, `k` alias).
- Offline is fine: the entrypoint adds a dummy default route when the network has none
  (k3s refuses to start without one). Use an `--internal` docker network, not `--network none`.
- Resources seen here: ~500-800 MB RAM per idle lab, first boot 20-40 s on a quiet host.
- Do NOT stop/start a lab container: k3s's API server did not come back after
  `docker stop` + `docker start`. Recreate instead.

## 2. Host settings for many labs at once
- `fs.inotify.max_user_instances` must be raised (we used 8192; default 128). With ~10
  k3s labs running, containerd failed with "failed to create fsnotify watcher: too many
  open files" and labs never became ready. Set it on the lab host (sysctl.d).
- Lab readiness timeout: `lab-wait` gives up after 180 s. On a loaded host several
  first boots took longer. Give the platform's own readiness wait ~300 s.

## 3. Lab runner behaviour
- `check` timeout 120 s (some checks wait for rollouts/probes). `setup` and `solution`
  up to 600 s (lesson 09 waits up to 300 s for a mounted ConfigMap to refresh,
  lesson 16 waits for metrics-server).
- Final-state recheck (all step checks once more after the last step) is assumed, as in
  the Linux track. Reference runner: /mnt/project-files/k8s-verify/run_lab.py.
- Lab fields used beyond the contract (same as Linux/Docker requests): per-step
  `solution`, `may_pass_early`; break-fix `goal`, `hints`, `time_limit_minutes`,
  `rubric`, top-level `check`/`solution`. Lesson 19 (break-fix) also has guided
  `steps`: show the top-level goal in "free" mode and the steps in "guided" mode.
  Lesson 20 (terminal) carries `time_limit_minutes: 20`.

## 4. Known limits of this env (lessons say so honestly)
- Single node only. A 3-node option (k3s server + 2 agents, or kind where nested runc
  works) would make lessons 14 (scheduling) and 15 (DaemonSets) richer. Nice to have.
- CPU limits are not enforced in the nested k3s on a cgroup v1 host
  (`cpu.cfs_quota_us` stays -1), so CPU throttling cannot be shown; memory limits and
  OOMKilled work. Lesson 12 explains throttling without grading it. On a cgroup v2 host
  this probably works; worth checking on the homelab.
- The sandbox refused negative `oom_score_adj`; the image sets containerd
  `restrict_oom_score_adj = true` and kubelet `--oom-score-adj=0` to cope. Harmless elsewhere.

## 5. Diagrams (coordinator / builder)
- d2 0.7.1 was not available in the authoring sandbox, so the 20 `diagram.d2` files in
  content/tracks/kubernetes/ have NOT been compiled yet. Please run
  `d2 <file> /tmp/x.svg` on each before or at commit and send failures back.
