### Q: Walk me through what happens when you run `kubectl apply -f deployment.yaml`.
**Mode:** no-ai

1. **kubectl** reads the kubeconfig (API server URL, credentials, context),
   turns the YAML into JSON and sends it over HTTPS to the API server (a
   server-side or client-side apply PATCH, or a POST if it is new).
2. **kube-apiserver** authenticates me (client certificate or token),
   authorizes the verb with RBAC, runs admission (mutating defaults, then
   validating policies), validates the schema, and writes the Deployment to
   **etcd**. kubectl prints `deployment.apps/notes created`.
3. The **deployment controller** (in kube-controller-manager) gets a watch
   event, sees no ReplicaSet for this pod template, creates one (event
   `ScalingReplicaSet`).
4. The **ReplicaSet controller** sees "want 1, have 0" and creates a Pod
   object with no node (`SuccessfulCreate`).
5. The **scheduler** sees an unscheduled pod, filters nodes (resources,
   taints, affinity), scores the rest, and writes a binding (`Scheduled`).
6. The **kubelet** on that node sees a pod bound to it. It calls the **CNI**
   plugin for networking and the **container runtime** (containerd, over CRI)
   to create the pause sandbox, pull the image and start the containers
   (`Pulled`, `Created`, `Started`).
7. The kubelet runs probes and posts status; the Deployment's status becomes
   available, and `kubectl rollout status` finishes.

Every component talks only to the API server, and each step is a reconcile
loop reacting to the state it watches.

**Follow-ups:**
- Where does RBAC happen? (In the API server, after authentication and before admission.)
- What if the image does not exist? (Steps 1-5 succeed; the kubelet reports ErrImagePull / ImagePullBackOff and the pod stays Pending.)
- Which steps happen when you only change the image tag? (A new ReplicaSet for the new template and a rolling update between the two; lesson 06.)

### Q: What are the control plane components, and what does each one do?
**Mode:** no-ai

- **kube-apiserver**: the only entry point; authn, authz, admission,
  validation, storage, and watches. Stateless and horizontally scalable.
- **etcd**: the consistent key-value store holding all cluster state. Raft
  consensus, so 3 or 5 members; it must be backed up.
- **kube-scheduler**: assigns new pods to nodes (filter, then score, then bind).
- **kube-controller-manager**: runs the built-in reconcile loops (Deployment,
  ReplicaSet, StatefulSet, Job, Node, EndpointSlice, ServiceAccount ...).
- **cloud-controller-manager**: cloud-specific loops: load balancers, node
  addresses and zones, removing nodes whose VMs are gone.

On every node: **kubelet** (runs and reports pods), the **container runtime**
(containerd or CRI-O via CRI), the **CNI plugin** (pod networking), and
**kube-proxy** (Service rules).

**Follow-ups:**
- Why an odd number of etcd members? (Raft needs a majority; 3 members survive 1 failure, 4 also survive only 1, so the 4th adds cost but no tolerance.)
- Can you run two schedulers? (Yes; a pod picks one with spec.schedulerName. Multiple copies of the default scheduler use leader election, so only one is active.)

### Q: The control plane is down. What still works and what does not?
**Mode:** no-ai

Works: the containers already running on the nodes keep running and serving
traffic. The kubelet keeps restarting crashed containers locally according to
`restartPolicy`, and existing kube-proxy rules keep routing Service traffic.

Does not work: `kubectl` (no API), creating, changing or deleting anything,
scheduling new pods, replacing pods lost with a node, scaling, rollouts,
updates to Service endpoints when pods change, and admission of new
workloads.

So a control plane outage is a "you cannot change or repair anything" outage,
not an immediate traffic outage, unless something else fails at the same time.
That is why production control planes run 3 replicas across zones and why
etcd backups matter.

**Follow-ups:**
- Only etcd is down. Symptoms? (API server returns errors or times out on writes and most reads; same impact as above.)
- A single node's kubelet dies. Symptoms? (That node goes NotReady after the grace period; after the eviction timeout, 5 minutes by default, its pods are recreated on other nodes by their controllers.)

### Q: An AI assistant suggests this to "speed up a slow cluster". Review it.
**Mode:** ai-pair

> "Your API server is a bottleneck. Have the kubelets read pod specs directly
> from etcd, and run etcd as 2 members so one can be a backup. Also delete the
> kube-scheduler; the kubelet can just pick pods itself."

Every part is wrong:

1. **Kubelets reading etcd directly** bypasses authentication, RBAC, admission
   and validation, gives every node full read and write access to every
   Secret in the cluster, and breaks the watch-cache design that protects etcd
   from load. Only the API server talks to etcd. If the API server is slow,
   scale it out (it is stateless), check its request metrics and priority and
   fairness settings, and look for clients hammering it with LIST calls.
2. **2 etcd members** is worse than 1 for availability: Raft needs a majority
   (2 of 2), so losing either member stops writes. Use 3 (tolerates 1
   failure) or 5 (tolerates 2), plus regular snapshots (`etcdctl snapshot
   save`) as the real backup.
3. **No scheduler** means nothing writes bindings, so every new pod stays
   Pending. Kubelets only see pods already bound to them; they have no
   cluster-wide view of free resources to decide placement.

How I would verify a real slowness problem: `kubectl get --raw
'/readyz?verbose'`, API server request latency and etcd fsync latency metrics,
`kubectl get --raw /metrics | grep apiserver_request_duration`, and the
audit log for heavy clients.

**Follow-ups:**
- The AI then says "fine, keep the scheduler but run 2 active copies for speed". OK? (Copies of the default scheduler use leader election, so only one schedules at a time; extra copies give failover, not speed.)
- How do you back up a k3s single-node cluster that uses SQLite? (Copy /var/lib/rancher/k3s/server/db with k3s stopped, or use k3s's etcd-snapshot when it runs embedded etcd.)

### Q: What is the container runtime, and what changed with "dockershim removal"?
**Mode:** no-ai

The container runtime is the program that pulls images and runs containers on
a node; the kubelet talks to it through the **Container Runtime Interface
(CRI)**, a gRPC API. Common runtimes are **containerd** (also used inside
Docker) and **CRI-O**. Under them, a low-level runtime such as **runc** creates
the actual Linux namespaces and cgroups.

Docker Engine never implemented CRI, so the kubelet used an adapter called
dockershim. It was removed in Kubernetes 1.24. Nodes now use containerd or
CRI-O directly. Images built with `docker build` still work everywhere: they
are standard OCI images. What changed for operators is the node tooling:
`crictl` instead of `docker ps` on nodes.

**Follow-ups:**
- How do you see containers on a node when kubectl is broken? (`crictl ps`, `crictl pods`, `crictl logs <id>`.)
- Where does the pause container fit? (The runtime creates it first as the pod sandbox holding the network namespace; app containers join it.)
