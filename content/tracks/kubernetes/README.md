# Kubernetes track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the Kubernetes-track rules. Builder
Claude Code: follow these when you add or edit a Kubernetes lesson.

## Who it is for
A learner who finished the Linux, Networking and Docker tracks (shell,
processes, signals, ports, DNS, images, containers, volumes, Compose) and knows
nothing about Kubernetes. Goal: backend / DevOps / SRE interviews.

## Lessons
- Folder `NN-<id>`, id starts with `k8s-`, order in `track.yaml`.
- Levels: 0 = lessons 01-03, 1 = 04-11, 2 = 12-18, 3 = 19-20.
- Plain English, short sentences, picture first. Explain every new word the
  first time. No videos. The owner wants a massive, detailed library: no short notes.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`
  (docs/STYLE-EXPLAIN.md): `🏠 **Real-life picture.**` with a term-to-picture
  list (`term = thing in the picture (what it does)`), an options table in a
  code block, `🎬 **What ... does, step by step.**` with a full command -> state
  trace in a code block (every round of every loop, including the round that
  stops), and a closing "What if ..." line. 04-k8s-pods is the reference.
- `## Learn` is detailed and step by step (roughly 900-1500 words): numbered
  `###` subsections, numbered walkthroughs, full YAML manifests, worked examples
  with real output copied from a run in the lab env (never invented).
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`.
- Use the same story names as the Docker track: Ravi's `shop` web app (nginx),
  Anu's `notes` API, the `orders` worker. Concrete numbers: 3 replicas, port 80
  -> 8080, 128Mi, 250m.
- Commands are for Kubernetes 1.32 and kubectl 1.32. Use `kubectl apply -f`
  with YAML as the main way; imperative commands only as shortcuts.

## Lab env

| env | What it is |
|---|---|
| `k8s:k3s` | Ubuntu 24.04 container running a **single-node k3s v1.32.9 cluster inside it** (node name `lab`), with kubectl (`k` alias), helm 3.19, curl, jq. Traefik is the ingress controller on port 80 of the lab container, metrics-server is on, local-path is the default StorageClass. Build files: `.lab-env/` (`build.sh`). |

Run it: `docker run -d --privileged --cgroupns=host --network <internal-net>
-v /var/lib/rancher/k3s fromscratch/lab-k3s:dev`, then `docker exec <c> lab-wait`
(returns when the node is Ready, the default service account exists and CoreDNS
is up; `lab-wait traefik` / `lab-wait metrics` also wait for those). First boot
takes about 20-40 s.

Rules:
- No internet inside the lab. Only the images in `.lab-env/images.txt` exist
  (nginx:1.27-alpine, nginx:1.28-alpine, busybox:1.36, python:3.12-alpine) plus
  k3s's own system images. Always pin a tag; never `:latest` (it forces a pull,
  which fails offline). A deliberately bad tag (e.g. `nginx:9.9-missing`) gives a
  real ImagePullBackOff.
- The learner's shell runs as **root** in the lab container, cwd `/lab`,
  `KUBECONFIG=/etc/rancher/k3s/k3s.yaml` already set.
- `setup:` (optional for terminal labs, required for break-fix) runs once as
  root with `bash -e` in `/lab`. It may write YAML files into /lab and apply
  them. Start it with `lab-wait` (plus `traefik` / `metrics` when needed).
- `check:` runs as root with `bash -c` in `/lab`, 120 s timeout. Exit 0 = pass.
  Checks read cluster state (`kubectl get -o jsonpath`, `kubectl wait`,
  `kubectl rollout status --timeout`, `kubectl auth can-i`, `curl` through the
  ingress) and files. Never shell history. Checks do not change the cluster.
- Steps are cumulative: the cluster keeps its state between steps.
- **Every check must still pass in the FINAL state** (`fromscratch lab --check`
  runs all checks once after the last step). If a later step changes what an
  earlier check looks at (a new image, a scaled count), accept both states or
  check a fact that later steps do not touch.
- Every step has `solution:` (reference fix, shown after failed attempts and
  used by the test runner). Break-fix labs also have `goal`, `hints` (list,
  revealed one at a time), `time_limit_minutes`, `rubric`, `check`, `solution`.
- `may_pass_early: true` marks a step whose check can pass before the learner acts.
- quiz `order` questions: `answer` is the list of option indices in the right order.

## Traefik quirks (the lab's ingress controller)
Found while writing lesson 08, and taught there:
- A Prefix path `/api` also matches `/apiary` in Traefik (the Ingress spec says it should not).
- Traefik ranks routes by the length of the rule text, so a short Exact path (7
  characters or fewer, like `/ping` or `/status`) can lose to Prefix `/`. Use longer
  Exact paths (`/healthz`) in checks.
- A `defaultBackend` next to rules in one Ingress is ignored; put it in its own Ingress.

## Other env facts
- CPU limits are not enforced in this nested setup (cgroup v1 host); memory limits
  and OOMKilled work. Do not grade CPU throttling.
- `kubectl --token` is ignored with the default kubeconfig (client cert wins): act
  as a ServiceAccount with `--as=system:serviceaccount:<ns>:<name>`.
- `kubectl auth can-i patch deployments/scale` checks a deployment named `scale`;
  use `--subresource=scale`.
- Never `docker stop`/`start` a lab container (k3s does not come back); recreate it.

## Single node, honestly
The lab cluster has one node. Lessons that talk about many nodes (scheduling,
DaemonSets, anti-affinity) say so and use it as a teaching point: a second
replica with required anti-affinity stays Pending, a taint with no toleration
leaves pods Pending. A 3-node env is requested in docs/requests/content-kubernetes.md.

## Test
Every lab passes this loop in the lab env: setup -> check fails -> solution ->
check passes (break-fix: top-level check fails after setup, passes after the
solution), and then every check passes again in the final state. The reference
runner lives outside the repo (/mnt/project-files/k8s-verify/run_lab.py).
