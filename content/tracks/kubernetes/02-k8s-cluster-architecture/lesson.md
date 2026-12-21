---
id: k8s-cluster-architecture
title: "Cluster architecture: control plane and nodes"
track: kubernetes
level: 0
minutes: 40
prerequisites: [k8s-why-orchestration]
skills: [k8s-control-plane, kube-apiserver, etcd, kube-scheduler, kube-controller-manager, kubelet, container-runtime]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"What happens when you run `kubectl apply`?" is one of the most asked
Kubernetes interview questions, and "the pod is Pending / the node is
NotReady / kubectl hangs" are the most common on-call pages. You can only
answer or fix them if you know **which part of the cluster does which job**:
the API server that every request goes through, etcd that remembers
everything, the scheduler that places pods, the controllers that keep
counts right, and the kubelet and container runtime that actually start
processes on a machine. This lesson maps every part, traces one `kubectl
apply` through all of them, and in the lab you find each part in a real
cluster.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A cluster is a **shipping port**. The **head
office** (control plane) decides everything; the **docks** (nodes) do the
lifting. At the head office there is **one reception desk** (API server):
every request, from you or from any worker, goes through it, and it is the
only one allowed to touch the **ledger** (etcd), the big book with every
order and every container's position. Around the reception sit **planners**:
the **berth planner** (scheduler) decides which dock gets each new container,
and **supervisors** (controllers) each watch one kind of order and keep it
true ("3 containers of `shop` must always be on the docks"). Each dock has a
**dock foreman** (kubelet) who reads the ledger through reception, sees "these
containers are for my dock", and tells the **crane** (containerd) to lift
them into place. A **signpost crew** (kube-proxy) on every dock keeps the
signs right, so a truck asking for "`shop`" reaches a container that has it.

- cluster = the whole port
- control plane = the head office (makes decisions, runs no app containers itself)
- node = one dock (a machine, VM or, in our lab, a container) that runs pods
- kube-apiserver = the reception desk: checks who you are, validates, stores, answers
- etcd = the ledger: a key-value database with every object (only the API server writes to it)
- kube-scheduler = the berth planner: picks a node for each new pod
- kube-controller-manager = the room of supervisors: one loop per kind (Deployment, ReplicaSet, Node, Job ...)
- cloud-controller-manager = the office clerk who phones the cloud (load balancers, disks, node info)
- kubelet = the dock foreman: runs the pods bound to its node and reports their status
- container runtime (containerd) = the crane: pulls images, starts and stops containers
- CNI plugin (flannel in k3s) = the plumber: gives every pod an IP and connects pods across nodes
- kube-proxy = the signpost crew: turns Service addresses into pod addresses (lesson 07)
- watch = a supervisor saying "phone me whenever this page of the ledger changes"

Who talks to whom (the one rule to remember: **everyone talks only to the API
server**):

```
part                       talks to             what it does there
-------------------------  -------------------  -------------------------------------------
kubectl (you)              API server           create / read / update / delete objects
API server                 etcd                 the ONLY part that reads/writes etcd
controllers                API server           watch objects, create/update other objects
scheduler                  API server           watch unscheduled pods, write a "binding"
kubelet (every node)       API server           watch pods for its node, post pod status
kubelet                    containerd (CRI)     create sandbox, pull image, start container
kubelet                    CNI plugin           give the new pod a network and IP
kube-proxy (every node)    API server           watch Services/EndpointSlices, write rules
```

🎬 **What `kubectl apply -f notes-deploy.yaml` does, step by step.** Anu
applies a Deployment `notes` with 1 replica (python on port 5000). Names are
from a real run in the lab.

```
event                                     state after it
----------------------------------------  ---------------------------------------------------
kubectl reads ~/.kube/config / KUBECONFIG knows the API server URL + client certificate
kubectl sends HTTPS PATCH/POST            API server: who are you? (authn) allowed? (RBAC)
                                          valid? (schema, admission) -> yes
API server writes to etcd                 etcd: /deployments/default/notes, generation 1
                                          kubectl prints "deployment.apps/notes created"
deployment controller, round 1            watch fires: new Deployment, no ReplicaSet yet
                                          -> creates ReplicaSet notes-656487c64c (want 1)
                                          event ScalingReplicaSet "from 0 to 1"
deployment controller, round 2            RS exists, matches the template -> nothing to do
replicaset controller, round 1            RS wants 1, owns 0 pods -> creates pod
                                          notes-656487c64c-gch25 (nodeName empty, Pending)
                                          event SuccessfulCreate
replicaset controller, round 2            wants 1, owns 1 -> nothing to do
scheduler, round 1                        sees a pod with no node: filter nodes (fits CPU,
                                          memory, taints?) -> lab; score -> lab wins
                                          writes binding: gch25 -> lab. event Scheduled
scheduler, round 2                        no unscheduled pods -> waits
kubelet on lab                            watch fires: a pod for me!
                                          CNI: pod IP 10.42.0.x; containerd: pause sandbox
                                          image python:3.12-alpine present -> event Pulled
                                          create + start container api -> Created, Started
kubelet posts status                      etcd: pod phase Running, ready true,
                                          containerID containerd://10415ec57725...
deployment controller, round 3            sees 1/1 available -> Deployment status updated
kubectl rollout status                    "deployment "notes" successfully rolled out"
every loop, next round                    desired = actual everywhere -> all idle
```

What if the scheduler were down? The Deployment and the pod would still be
created (controllers and API server work), but the pod would sit in `Pending`
forever with no `Scheduled` event, because nobody writes its node.

## Learn

### 1. Two halves: the control plane and the nodes

A Kubernetes cluster has two kinds of machines:

1. **Control plane** machines run the "brain": the API server, etcd, the
   scheduler and the controller manager. In production there are usually 3
   of them for high availability, and in managed Kubernetes (EKS, GKE, AKS)
   the cloud runs them and you never log in to them.
2. **Worker nodes** run your pods. Each node runs a kubelet, a container
   runtime, a CNI plugin and kube-proxy.

Nothing in the control plane starts containers directly, and nothing on a node
decides what should run. They meet only through the API server.

### 2. The control plane, part by part

1. **kube-apiserver**: the front door and the only component that talks to
   etcd. For each request it does **authentication** (who are you? a client
   certificate or token from your kubeconfig), **authorization** (RBAC: may
   you do this?), **admission** (defaults and policies), **validation**
   (schema), then stores the object. It also serves **watches**: long-lived
   connections that push changes to controllers and kubelets. It is
   stateless, so you can run several behind a load balancer.
2. **etcd**: a consistent, distributed key-value store. It is the cluster's
   only memory: every Deployment, Pod, Secret and node record. Lose etcd
   without a backup and you lose the cluster's state. It uses the Raft
   consensus protocol, so you run an odd number of members (3 or 5).
3. **kube-scheduler**: watches for pods with no `nodeName`. For each one it
   **filters** nodes (enough CPU and memory for the pod's requests? taints the
   pod tolerates? node selectors and affinity?) and **scores** the rest, then
   writes a **binding**. It never starts the pod.
4. **kube-controller-manager**: one process holding many controllers:
   Deployment, ReplicaSet, StatefulSet, Job, CronJob, Node (notices dead
   nodes), EndpointSlice, ServiceAccount and more. Each is a reconcile loop.
5. **cloud-controller-manager**: the cloud-specific loops: create a cloud load
   balancer for a `type: LoadBalancer` Service, attach node addresses and
   zones, clean up deleted VMs.

### 3. A node, part by part

1. **kubelet**: the agent on every node. It watches the API server for pods
   bound to its node, asks the runtime to start them, runs their probes,
   restarts containers according to `restartPolicy`, mounts volumes, and posts
   status and **node conditions** (`Ready`, `MemoryPressure`, `DiskPressure`,
   `PIDPressure`). If it stops posting, the node turns `NotReady`.
2. **Container runtime**: the program that really runs containers. The
   kubelet speaks the **CRI** (Container Runtime Interface) to it. Today that
   is **containerd** (also the engine under Docker) or CRI-O. Docker Engine
   itself is no longer spoken to directly (dockershim was removed in 1.24),
   but images built with Docker run fine: they are standard OCI images.
3. **CNI plugin**: gives each pod an IP and wires pods together across nodes
   (flannel in k3s; Calico, Cilium elsewhere).
4. **kube-proxy**: programs iptables or IPVS rules so that a Service's virtual
   IP reaches the right pods (lesson 07).

### 4. Honest about the lab: k3s packs it into one process

The lab is a single-node **k3s** cluster. k3s is real, certified Kubernetes,
but it bundles all the parts into **one binary and one process**,
`k3s server`. Its log shows it starting each component inside itself:

```
$ grep -oE 'msg="Running [a-z-]+' /var/log/k3s.log | sort -u
msg="Running cloud-controller-manager
msg="Running containerd
msg="Running flannel
msg="Running kube-apiserver
msg="Running kube-controller-manager
msg="Running kube-proxy
msg="Running kube-scheduler
msg="Running kubelet
$ ps -eo pid,comm,args | grep -E 'k3s|containerd' | head -2
     28 k3s-server      k3s server
     78 containerd      containerd
```

The single process also runs containerd (as a child process) and flannel,
the CNI. Three more differences from a textbook cluster:

1. The same machine is control plane **and** worker (the node shows roles
   `control-plane,master` and still runs your pods).
2. A single-server k3s does not run etcd. It stores the cluster in **SQLite**
   through a shim called **kine** that speaks the etcd API:

   ```
   $ ls /var/lib/rancher/k3s/server/db/
   etcd  state.db  state.db-shm  state.db-wal
   ```

   That is why the API server's health list still says `etcd ok`.
3. In a kubeadm cluster you would find `kube-apiserver-<node>`,
   `etcd-<node>`, `kube-scheduler-<node>` and `kube-controller-manager-<node>`
   as **static pods** in `kube-system`. In k3s you will not, because they are
   not pods. What you do find in `kube-system` are the add-ons:

   ```
   $ kubectl get pods -n kube-system
   NAME                                      READY   STATUS      RESTARTS   AGE
   coredns-64fd4b4794-h26tp                  1/1     Running     0          23m
   helm-install-traefik-75vjp                0/1     Completed   2          23m
   helm-install-traefik-crd-mprqz            0/1     Completed   0          23m
   local-path-provisioner-774c6665dc-dt9pz   1/1     Running     0          23m
   metrics-server-7bfffcd44-49dzq            1/1     Running     0          23m
   svclb-traefik-5ba25b2f-svlbs              2/2     Running     0          23m
   traefik-c98fdf6fb-m84wx                   1/1     Running     0          23m
   ```

   CoreDNS (cluster DNS), metrics-server (`kubectl top`), local-path
   (storage), Traefik (ingress) and its helpers.

### 5. Looking at the control plane from kubectl

1. **Health of the API server**:

   ```
   $ kubectl get --raw /readyz
   ok
   $ kubectl get --raw '/readyz?verbose' | head -4
   [+]ping ok
   [+]log ok
   [+]etcd ok
   [+]etcd-readiness ok
   ```

   `get --raw` sends a plain HTTP GET to any API path, through your
   kubeconfig's credentials. `/livez` answers "is the process alive?",
   `/readyz` "can it serve traffic?".
2. **What the API knows**: every kind of object is an API resource.

   ```
   $ kubectl api-resources | head -4
   NAME                                SHORTNAMES   APIVERSION                          NAMESPACED   KIND
   bindings                                         v1                                  true         Binding
   componentstatuses                   cs           v1                                  false        ComponentStatus
   configmaps                          cm           v1                                  true         ConfigMap
   $ kubectl api-resources | wc -l
   91
   ```

   `NAMESPACED false` means cluster-wide (nodes, namespaces,
   persistentvolumes). `SHORTNAMES` are aliases: `kubectl get cm` = `kubectl
   get configmaps`. The 91 lines are 90 resource types plus the header.
3. **Node health** as the kubelet reports it:

   ```
   $ kubectl get node lab -o jsonpath='{range .status.conditions[*]}{.type}={.status} {.reason}{"\n"}{end}'
   MemoryPressure=False KubeletHasSufficientMemory
   DiskPressure=False KubeletHasNoDiskPressure
   PIDPressure=False KubeletHasSufficientPID
   Ready=True KubeletReady
   ```

### 6. Worked example: one apply, every footprint

1. Apply Anu's Deployment:

   ```yaml
   apiVersion: apps/v1
   kind: Deployment
   metadata:
     name: notes
   spec:
     replicas: 1
     selector:
       matchLabels:
         app: notes
     template:
       metadata:
         labels:
           app: notes
       spec:
         containers:
         - name: api
           image: python:3.12-alpine
           command: ["python", "-m", "http.server", "5000"]
           ports:
           - containerPort: 5000
   ```

2. Read the events. Each component signs its work:

   ```
   $ kubectl get events --sort-by=.metadata.creationTimestamp -o custom-columns=KIND:.involvedObject.kind,NAME:.involvedObject.name,REASON:.reason,FROM:.source.component,MESSAGE:.message
   KIND         NAME                     REASON              FROM                    MESSAGE
   Pod          notes-656487c64c-gch25   Scheduled           <none>                  Successfully assigned default/notes-656487c64c-gch25 to lab
   ReplicaSet   notes-656487c64c         SuccessfulCreate    replicaset-controller   Created pod: notes-656487c64c-gch25
   Deployment   notes                    ScalingReplicaSet   deployment-controller   Scaled up replica set notes-656487c64c from 0 to 1
   Pod          notes-656487c64c-gch25   Pulled              kubelet                 Container image "python:3.12-alpine" already present on machine
   Pod          notes-656487c64c-gch25   Created             kubelet                 Created container: api
   Pod          notes-656487c64c-gch25   Started             kubelet                 Started container api
   ```

   All three first events happened in the same second, so the sort cannot
   order them exactly; the real order is ScalingReplicaSet, SuccessfulCreate,
   Scheduled. The scheduler's events use the newer events API, so this column
   shows `<none>` for it; `kubectl describe pod` shows it as
   `default-scheduler`.
3. Follow the pod down to containerd. Kubernetes records the runtime's ID:

   ```
   $ kubectl get pod notes-656487c64c-gch25 -o jsonpath='{.spec.nodeName} {.status.containerStatuses[0].containerID}'
   lab containerd://10415ec5772558da38a0c454c99bfc6adb34330b6fd0af99725d21470e93b2b0
   $ crictl ps --name api
   CONTAINER           IMAGE               CREATED                  STATE               NAME                ATTEMPT             POD ID              POD
   10415ec577255       89566be196018       Less than a second ago   Running             api                 0                   e2dded3237cb7       notes-656487c64c-gch25
   ```

   `crictl` talks to containerd over the CRI socket, without the API server.
   It is your tool when the kubelet or API server is broken and you still need
   to see what runs on a node.

### 7. What breaks when a part is down

| Part down | What you see |
|---|---|
| API server | `kubectl` fails (connection refused / timeout). Running pods keep running. |
| etcd | API server errors on every write; reads may fail. Running pods keep running. |
| scheduler | New pods stay `Pending`, no `Scheduled` event. |
| controller manager | Deleted pods are not replaced, scaling does nothing, dead nodes not handled. |
| kubelet on a node | Node `NotReady` after the grace period (40-50 s by default); after 5 more minutes its pods are evicted and their controllers recreate them elsewhere. |
| containerd on a node | Kubelet cannot start or inspect containers; node goes `NotReady`. |

The big lesson: the control plane can be down and your app still serves
traffic, because the containers run on the nodes. What you lose is the
ability to change or repair anything.

## Do it
Open the lab. You will list the system pods, query the API server's health
endpoints, list every API resource, follow one Deployment's events from
controller to kubelet, read the node's conditions, and match the container ID
Kubernetes reports with what containerd shows.

## Check yourself
Take the quiz: which component does what, who talks to etcd, the order of
events after `kubectl apply`, and what fails when each part is down.

## Interview angle
"Walk me through what happens when you apply a Deployment" is a favourite.
Answer in order: kubectl -> API server (authn, authz, admission, validation)
-> etcd -> deployment controller creates a ReplicaSet -> ReplicaSet
controller creates pods -> scheduler binds each pod to a node -> kubelet on
that node asks containerd to pull and start containers, CNI gives the IP ->
kubelet reports status -> rollout complete. Add that every component talks
only to the API server, that only the API server touches etcd, and that a
dead control plane does not stop running pods.
