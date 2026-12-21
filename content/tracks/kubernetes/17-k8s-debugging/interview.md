### Q: A pod is in CrashLoopBackOff. Walk me through how you debug it.
**Mode:** no-ai

1. `kubectl get pods -o wide`: confirm the status, the RESTARTS count and the node.
2. `kubectl describe pod x`: **Last State** gives the reason and exit code
   (`Error` exit 1, `OOMKilled` 137, `Completed` 0); Events show
   `Back-off restarting failed container` and any probe failures.
3. `kubectl logs x --previous` (and `-c` for the right container): the
   crashed container's output. Usually the answer: a missing env var, a bad
   config file, a database it cannot reach.
4. Interpret the exit code: 127 command not found (typo in `command`), 126
   not executable, 137 SIGKILL (OOM or liveness probe killing it), 143 SIGTERM,
   0 means it finished but a Deployment expects it to run forever (should be a Job).
5. If the logs are empty: run the image with another command (`kubectl debug
   x --copy-to=x-debug --container=app -- sh`) and start the app by hand.
6. Fix the source (Deployment env, ConfigMap, Secret, command), then
   `kubectl rollout status` and check the new pod's RESTARTS stays 0.

CrashLoopBackOff itself is not the error: it is the kubelet waiting 10 s, 20 s,
40 s ... up to 5 minutes between restarts of a container that keeps exiting.

**Follow-ups:**
- Why is a liveness probe a common cause? (A probe with too short initialDelaySeconds kills a slow-starting app every time; use a startupProbe.)
- How do you see logs of a container that ran two restarts ago? (You cannot with kubectl; only the previous one is kept. That is why central logging matters.)

### Q: A pod has been Pending for ten minutes. What are the possible causes and how do you tell them apart?
**Mode:** no-ai

Pending means the scheduler has not bound it to a node. `kubectl describe
pod` shows a `FailedScheduling` event that says why, per node:

- `Insufficient cpu` / `Insufficient memory`: requests bigger than free
  allocatable on every node. Lower requests, free room, or add nodes (cluster autoscaler).
- `didn't match Pod's node affinity/selector`: a `nodeSelector` or affinity
  label no node has. Label the node or fix the selector.
- `had untolerated taint {key: value}`: add a toleration or remove the taint.
- `pod has unbound immediate PersistentVolumeClaims`: the PVC is Pending (wrong
  StorageClass, no capacity, zone mismatch). `kubectl describe pvc`.
- `didn't match pod anti-affinity rules`: required anti-affinity with fewer nodes than replicas.

If there is no event at all, check that a scheduler is running and the pod's
`schedulerName` is right.

**Follow-ups:**
- What is the difference between capacity and allocatable? (Allocatable is capacity minus what is reserved for the system and kubelet; the scheduler uses allocatable and sums of requests, not real usage.)
- Can you edit a pod's nodeSelector? (No, it is immutable on a pod; change the Deployment or recreate the pod.)

### Q: The Deployment shows 3/3 Ready, but users get errors or nothing through the Service. How do you narrow it down?
**Mode:** no-ai

1. `kubectl get endpoints svc` (or endpointslices): empty means the selector
   matches no Ready pod. Compare `spec.selector` with `kubectl get pods --show-labels`.
2. Check `targetPort` matches the port the app listens on (`kubectl exec` into a
   pod and `wget -qO- localhost:8080`).
3. From another pod: `wget -qO- http://svc.namespace` to test DNS plus the
   Service; `getent hosts svc` for DNS alone.
4. If the Service works inside but not outside: the Ingress (rules, host,
   ingress class, controller logs) or a NetworkPolicy.
5. Check readiness probes: a probe that passes while the app is broken (for
   example it checks `/` on a static page) hides real failures.

**Follow-ups:**
- What does "connection refused" vs "timeout" tell you? (Refused: something answered but nothing listens on that port. Timeout: packets are dropped, for example a NetworkPolicy or no endpoints behind a NodePort.)

### Q: Your teammate pasted an AI assistant's advice for a pod stuck in ImagePullBackOff. Review it.
**Mode:** ai-pair

The AI said:

```
1. kubectl delete pod shop-77b8bc98f4-5jxzw   # restart fixes most pull errors
2. If it still fails, set imagePullPolicy: Never
3. Or switch the image to nginx:latest so it always exists
```

Review:
1. Deleting the pod does nothing for a wrong tag: the Deployment creates an
   identical pod with the same bad image. It only helps for a short registry
   outage, which the kubelet's back-off retries handle anyway.
2. `imagePullPolicy: Never` only works if the image is already on that node.
   On a fresh node the pod fails with `ErrImageNeverPull`. It hides the
   problem; it does not fix it.
3. `:latest` makes deployments unrepeatable (two nodes can run different
   code) and forces `imagePullPolicy: Always`. Pin a real tag.
4. It skipped the diagnosis. The right first step is `kubectl describe pod`
   and reading the end of `Failed to pull image`: `not found` -> typo in the
   name or tag (`nginx:1.27-alpne`); `unauthorized` / `pull access denied` ->
   private registry, add an `imagePullSecret`; `i/o timeout` / DNS lookup ->
   the node cannot reach the registry (proxy, firewall, air-gapped cluster).

Fix for the typo case: `kubectl set image deploy/shop nginx=nginx:1.27-alpine`.
Verify: `kubectl rollout status deploy/shop`, `kubectl get pods` shows
Running 1/1, and `kubectl describe` shows `Successfully pulled` or
`already present on machine`.

**Follow-ups:**
- How do you check a tag exists without deploying? (`crane ls`, `skopeo list-tags`, `docker manifest inspect`, or the registry's UI.)
- How do you give a pod registry credentials? (A docker-registry Secret referenced in `imagePullSecrets`, or attached to the ServiceAccount.)

### Q: An AI assistant says "the image has no shell, so we cannot debug it; rebuild it with bash". Is it right?
**Mode:** ai-pair

No. Rebuilding the image changes what you are debugging and takes time
during an incident. Use an **ephemeral container**:

```
kubectl debug -it notes-cdff78bc9-zd7bk --image=busybox:1.36 --target=api -- sh
```

`--target=api` shares the api container's process namespace, so `ps` shows the
app's processes and `/proc/1/root/` is its filesystem. For a container that
crashes too fast to attach to, `kubectl debug pod --copy-to=notes-debug
--container=api -- sh` makes a copy with a different command. For node-level
problems, `kubectl debug node/<node> -it --image=busybox:1.36` gives a shell
with the node's filesystem at `/host`.

How I verify it worked: `kubectl get pod x -o jsonpath='{.spec.ephemeralContainers[*].name}'`
lists the debug container, and `ps` in it shows the app's PID 1.

**Follow-ups:**
- Can you remove an ephemeral container? (No; it stays in the pod spec until the pod is replaced.)
- What permission does kubectl debug need? (RBAC on `pods/ephemeralcontainers`; many clusters restrict it in production.)
