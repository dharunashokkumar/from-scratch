---
id: k8s-interview-drill
title: "Kubernetes interview drill: 25 questions, model answers and a timed terminal round"
track: kubernetes
level: 3
minutes: 70
prerequisites: [k8s-incident-drill]
skills: [k8s-interview, k8s-architecture, kubectl-speed, jsonpath, k8s-debugging, explaining-tradeoffs, rollout-rollback]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Kubernetes questions appear in nearly every backend, DevOps, SRE and platform
interview, in three shapes. **Concept questions** ("what happens when you run
`kubectl apply`?", "Deployment vs StatefulSet?") test whether you have a
mental model. **Review questions**, now usually "here is what an AI
suggested, what is wrong?", test judgement. **Hands-on rounds** give you a
terminal and a timer and watch how fast and how calmly you get facts out of a
cluster. This lesson rehearses all three: one picture of the whole cluster
that answers most questions, the 25 most asked questions with short model
answers (the interview part has the long ones), an answer structure that works for
any of them, and a 20-minute rapid-fire terminal round.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A Kubernetes cluster is a **restaurant chain**.
The **head office** (control plane) never cooks. Its **reception desk** (API
server) is the only door: every request, from you or from staff, goes through
it, and it writes everything in the **one ledger** (etcd). Inside the office,
**supervisors** (controllers) each watch one kind of order and fix
differences all day, and the **staffing manager** (scheduler) decides which
branch gets each new cooking station. Each **branch restaurant** (node) has a
**branch manager** (kubelet) who reads the ledger for "stations assigned to my
branch", sets them up with the **kitchen equipment** (container runtime), and
reports back. A **cooking station** (pod) holds one or more **cooks**
(containers) who share the same counter and phone line (network namespace).
Customers never call a station directly: they call the chain's **public phone
number** (Service), and a **switchboard** (kube-proxy / iptables) forwards the
call to a station whose **inspector** (readiness probe) has said "ready". The
**mall directory** (Ingress) maps shop names to phone numbers.

- control plane = head office (API server, etcd, scheduler, controller-manager)
- API server = the reception desk (authenticates, checks RBAC, validates, stores)
- etcd = the ledger (the only place cluster state is stored)
- controller = a supervisor in a loop: read desired, look at actual, fix the difference
- scheduler = staffing manager (picks a node for each pod that has none)
- node = a branch restaurant; kubelet = its branch manager; containerd = kitchen equipment
- pod = a cooking station (one IP, shared network, one or more containers)
- Deployment -> ReplicaSet -> pods = standing order -> shift supervisor -> stations
- StatefulSet = stations with fixed numbered names and their own fridge each (PVC)
- DaemonSet = one station in every branch; Job = a one-off catering order
- Service = the public phone number; Endpoints = the list of stations taking calls now
- kube-proxy = the switchboard; CoreDNS = the phone book (shop.default.svc.cluster.local)
- Ingress + controller = the mall directory and its front desk (host/path -> Service)
- ConfigMap / Secret = the recipe sheet / the locked envelope (Secrets are only base64, not encrypted, unless etcd encryption is on)
- requests / limits = reserved counter space / the hard gas limit (memory over limit = OOMKilled)
- liveness / readiness / startup probe = "is the cook alive?" / "can they take orders?" / "have they finished setting up?"
- namespace + RBAC = floors of the office and the badges that open certain doors
- HPA = hire more cooks when the stations are busy (CPU over the target)

The three round styles and how they are scored:

```
style        what you get                        what scores                          what loses points
-----------  ----------------------------------  -----------------------------------  -------------------------------
no-ai        a question, a whiteboard            structure: define, mechanism,        rambling, buzzwords without the
(concepts)                                       example, "what I would check"        mechanism, guessing commands
ai-pair      an AI's manifest, command or        serious problems first (security,    accepting AI output untested,
(review)     plan, and you may use the AI        outages), the fix, HOW you verify    fixing style while missing a bug
hands-on     a shell on a cluster, a timer       evidence before edits, one change    silent typing, random edits,
(terminal)                                       at a time, saying what you check     no final verification
```

🎬 **What `kubectl apply -f notes.yaml` does, step by step.** The most asked
question of all. Anu's `notes` Deployment (2 replicas, nginx:1.27-alpine) and
Service, on the lab cluster (node `lab`):

```
event                                   state after it
--------------------------------------  ---------------------------------------------------------
kubectl apply -f notes.yaml             kubectl reads the file, sends 2 objects to the API server
API server                              authn (who?) -> authz/RBAC (may you?) -> admission
                                        (defaults, policies) -> validation -> written to etcd:
                                        Deployment notes (replicas 2), Service notes
deployment controller, loop round 1     no ReplicaSet for this template -> creates RS notes-6555957b4
                                        (replicas 2)
replicaset controller, round 1          want 2, have 0 -> creates 2 pods, nodeName empty (Pending)
replicaset controller, round 2          want 2, have 2 -> nothing to do, waits for changes
scheduler, round 1                      pod 1 has no node: filter (enough cpu/memory? taints?)
                                        -> score -> bind pod 1 to node lab
scheduler, round 2                      same for pod 2 -> node lab; no unscheduled pods left
kubelet on lab                          sees 2 pods bound to it -> containerd pulls the image
                                        (already present), creates sandbox + container
                                        -> pods Running; readiness probe passes -> Ready
endpointslice controller                Service notes selector app=notes matches 2 ready pods
                                        -> endpoints 10.42.0.28:80, 10.42.0.29:80
kube-proxy on every node                programs iptables: 10.43.x.x:80 (ClusterIP) -> the 2 pod IPs
CoreDNS                                 notes.default.svc.cluster.local -> ClusterIP
deployment controller, round 2          RS has 2/2 available -> Deployment status Available,
                                        "successfully rolled out"; every loop now has want == have
                                        and sleeps until something changes
```

What if you answer "kubectl creates the pods on the node"? You lose the
interviewer at the first line: kubectl only talks to the API server, nothing
talks to etcd except the API server, and the pods appear only because
controllers, the scheduler and the kubelet each react to what the previous one
wrote.

## Learn

### 1. One answer structure for any concept question

1. **Define it in one sentence.** "A readiness probe tells Kubernetes whether
   a pod may receive traffic."
2. **Give the mechanism.** "The kubelet runs it every periodSeconds; when it
   fails, the endpoint controller marks the pod not ready and the Service
   stops sending to it. The container is not restarted."
3. **One concrete example.** "Ravi's shop: probe `GET /` on port 80; a probe on
   8080 kept the shop at 0 ready endpoints and a 503 in the incident drill."
4. **What you would check or the trade-off.** "I check `describe pod` events
   for 'Readiness probe failed', and I never point readiness at a dependency
   like the database, or one DB blip takes every pod out."

Stop there. Let the interviewer pull more with follow-ups. Two minutes per
answer is plenty.

### 2. The 25 most asked questions, short answers

Architecture and the API:
1. **Control plane components?** API server (only door, validates, stores),
   etcd (state), scheduler (picks nodes), controller-manager (loops); on each
   node kubelet, kube-proxy, a container runtime (containerd).
2. **What happens on `kubectl apply`?** The trace above: API server -> etcd ->
   controllers -> scheduler -> kubelet -> endpoints -> kube-proxy.
3. **Declarative vs imperative?** Apply desired state and let controllers
   converge (`apply -f`), vs telling it each action (`create`, `scale`).
   Declarative files live in Git and can be diffed and reviewed.
4. **What is a controller / reconciliation loop?** Watch desired and actual
   state, act on the difference, repeat forever.

Workloads:
5. **Pod vs container?** A pod is the smallest unit: one or more containers
   sharing an IP, network namespace and volumes, always on one node.
6. **Pod vs Deployment vs ReplicaSet?** Deployment manages ReplicaSets (one per
   template version) for rollouts; ReplicaSet keeps N pods; pods run containers.
7. **Deployment vs StatefulSet vs DaemonSet vs Job?** Stateless replicas;
   stable names + own PVC each + ordered start; one pod per node; run to
   completion.
8. **Rolling update and rollback?** New ReplicaSet scaled up while the old one
   scales down, limited by maxSurge / maxUnavailable, gated by readiness;
   `kubectl rollout undo deploy/x` (or `--to-revision=N`).

Networking:
9. **Service types?** ClusterIP (internal), NodePort (port on every node),
   LoadBalancer (cloud LB), ExternalName (DNS alias). Headless (`clusterIP:
   None`) returns pod IPs directly.
10. **How does a Service find pods?** Label selector + readiness -> Endpoints /
    EndpointSlices -> kube-proxy rules.
11. **Ingress vs Service?** Ingress is an L7 (HTTP host/path) rule set,
    implemented by an ingress controller (Traefik, NGINX), that routes to
    Services. Gateway API is its successor.
12. **How does DNS work in the cluster?** CoreDNS serves
    `svc.ns.svc.cluster.local`; pods get it via `/etc/resolv.conf` with search
    domains, so `notes` works inside the same namespace.
13. **NetworkPolicy?** Allow-list rules for pod traffic by labels/namespaces;
    needs a CNI that enforces it; default is allow-all.

Config, health and resources:
14. **ConfigMap vs Secret?** Same shape; Secrets are base64, can be encrypted at
    rest, and are guarded by RBAC. Env vars do not update live, mounted files do.
15. **Liveness vs readiness vs startup probes?** Restart on liveness failure;
    remove from endpoints on readiness failure; startup delays the other two.
16. **Requests vs limits?** Requests are used for scheduling (reserved);
    limits are enforced at runtime: CPU over limit is throttled, memory over
    limit is OOMKilled (exit code 137).
17. **QoS classes?** Guaranteed (requests == limits), Burstable, BestEffort;
    under node memory pressure BestEffort is evicted first.

Debugging:
18. **CrashLoopBackOff?** The container keeps exiting; read
    `logs --previous`, `describe` (Last State, exit code), check command,
    config, probes, OOM. Back-off grows to 5 minutes.
19. **Pending pod?** Scheduler cannot place it: `describe` Events (Insufficient
    cpu/memory, taints, node selectors, unbound PVC).
20. **ImagePullBackOff?** Wrong name/tag, missing pull secret, no registry
    access. **OOMKilled?** Memory limit too low or a leak.
21. **Node NotReady?** Kubelet stopped reporting: kubelet down, runtime down,
    disk/memory pressure, network. After a timeout its pods are evicted and
    recreated elsewhere (if owned by a controller).

Security and scale:
22. **RBAC?** Role/ClusterRole (verbs on resources) bound to users, groups or
    ServiceAccounts with RoleBinding/ClusterRoleBinding; check with
    `kubectl auth can-i`.
23. **How do you keep Secrets safe?** RBAC on secrets, encryption at rest,
    external secret stores, no secrets in images or Git, least-privilege
    ServiceAccounts.
24. **HPA?** Scales replicas on metrics (CPU vs requests) from metrics-server:
    desired = ceil(current x currentValue / target). Needs requests set.
25. **Helm vs Kustomize, and how do you deploy from CI?** Templates + releases +
    rollback vs patches on plain YAML; `helm upgrade --install --atomic`.

### 3. The hands-on round: tools that save minutes

Real output from the lab cluster:

1. **Generate YAML instead of typing it**:
   `kubectl create deployment notes --image=nginx:1.27-alpine --replicas=2
   --port=80 --dry-run=client -o yaml > notes.yaml`, then add a `---` and the
   Service. One file, one `kubectl apply -f`.
2. **Wait instead of polling by eye**:

   ```
   $ kubectl rollout status deploy/notes --timeout=90s
   Waiting for deployment "notes" rollout to finish: 1 of 2 updated replicas are available...
   deployment "notes" successfully rolled out
   $ kubectl get endpoints notes
   NAME    ENDPOINTS                     AGE
   notes   10.42.0.28:80,10.42.0.29:80   2s
   ```

3. **Top memory user** (needs metrics-server):

   ```
   $ kubectl top pod -l app=orders --sort-by=memory
   NAME       CPU(cores)   MEMORY(bytes)
   orders-b   0m           93Mi
   orders-a   0m           23Mi
   orders-c   0m           0Mi
   ```

4. **jsonpath for one fact**, `[*]` for every item:

   ```
   $ kubectl get pod billing -n legacy -o jsonpath='{.spec.containers[*].image}'
   python:3.12-alpine busybox:1.36
   $ kubectl get pod billing -n legacy -o jsonpath='{range .spec.containers[*]}{.name}={.image}{"\n"}{end}'
   app=python:3.12-alpine
   log-shipper=busybox:1.36
   ```

5. **Why Pending**, straight from the pod's condition:

   ```
   $ kubectl get pod reports -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}'
   0/1 nodes are available: 1 Insufficient cpu. preemption: 0/1 nodes are available:
   1 No preemption victims found for incoming pod.
   ```

   The pod asks for 64 CPUs on a 4-CPU node. Most pod spec fields cannot be
   edited in place; `kubectl apply` answers `The Pod "reports" is invalid:
   spec: Forbidden: pod updates may not change fields other than
   spec.containers[*].image ...`. So: fix the file, then
   `kubectl replace --force -f reports.yaml` (delete + create). In real life
   the pod would belong to a Deployment or CronJob, and you would fix that.
6. **Bad release and rollback**:

   ```
   $ kubectl set image deploy/notes notes=nginx:9.9-missing
   $ kubectl get pods -l app=notes
   notes-6555957b4-dqshj    1/1     Running            0          18s
   notes-6555957b4-txkx8    1/1     Running            0          16s
   notes-6555957b4-w72gm    1/1     Running            0          18s
   notes-6dc5dd695c-6sfjv   0/1     ErrImagePull       0          15s
   notes-6dc5dd695c-w9fkf   0/1     ImagePullBackOff   0          15s
   $ kubectl rollout undo deploy/notes
   deployment.apps/notes rolled back
   $ kubectl rollout status deploy/notes --timeout=90s
   deployment "notes" successfully rolled out
   ```

   Three old pods kept serving the whole time: with 4 replicas, maxUnavailable
   25% allows only one old pod to go, and the new pods never became ready.
   That is the rolling update protecting you. The rollback became revision 3.

### 4. Talking in an AI-pair round

1. Read the AI's output fully before running anything.
2. Rank what you find: outage or security risk first (no probes, `:latest`,
   privileged, secrets in env from plain values, `delete --all -A`), style last.
3. For each problem: what is wrong, the fix, how you verify it (a dry-run,
   `kubectl diff`, a test namespace, a curl).
4. Say what you accept and why. Rejecting everything is as weak as accepting
   everything.

### 5. Practising

Answer each question in the interview part aloud with a 2-minute timer before reading
the model answer. Then run the lab twice: once guided, once against the clock.

## Do it
Open the lab and start a 20-minute timer. Six rapid-fire rounds on a live
cluster: a Deployment and Service in one file, scale to 4, find the pod using
the most memory, print a pod's images with jsonpath, explain and fix a Pending
pod, and survive a bad release with a rollback. Say each step out loud.

## Check yourself
Take the quiz: a mixed round over the whole track (architecture, apply flow,
workloads, Services and DNS, probes, resources, debugging states, RBAC, HPA,
Helm). Then work through the interview part.

## Interview angle
This whole lesson is the interview angle. The habits that score: one-sentence
definition, then the mechanism, an example and what you would check; in
reviews, serious problems first and always how you verify; in hands-on rounds,
evidence before edits, `rollout status` and `wait` instead of guessing, jsonpath
for exact facts, and a final check from the user's side.
