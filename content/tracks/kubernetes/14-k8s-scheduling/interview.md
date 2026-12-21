### Q: A pod has been Pending for 10 minutes. How do you debug it?
**Mode:** no-ai

1. `kubectl describe pod <name>` and read the `FailedScheduling` event, or
   `kubectl get pod <name> -o jsonpath='{.status.conditions[?(@.type=="PodScheduled")].message}'`.
2. Read the message as a count per reason, for example
   `0/3 nodes are available: 1 Insufficient cpu, 2 node(s) had untolerated taint {dedicated: payments}`.
   Every node is listed under one reason.
3. Map the reason to the fix:
   - `Insufficient cpu/memory`: requests too big or the cluster is full; lower
     requests, add nodes (or let the cluster autoscaler), free capacity.
   - `didn't match Pod's node affinity/selector`: a label is missing or
     misspelled; `kubectl get nodes --show-labels`.
   - `had untolerated taint`: add a toleration if the pod belongs there, or
     remove the taint.
   - `didn't match pod anti-affinity rules` / `didn't satisfy existing pods
     anti-affinity rules`: more replicas than places; use preferred or spread.
   - `node(s) were unschedulable`: someone cordoned nodes and forgot to uncordon.
   - `didn't match pod topology spread constraints (missing required label)`:
     nodes lack the topologyKey label.
   - PVC not bound: a storage problem, not the scheduler.
4. If there is no event at all, check the scheduler is running and the pod is
   not waiting on something else (for example `schedulerName` typo).

**Follow-ups:**
- What does the preemption part of the message mean? (Whether evicting lower-priority pods would help; "not helpful" means no.)
- Pending vs ContainerCreating? (Pending with no node = scheduling; ContainerCreating = already bound, the kubelet is pulling images or mounting volumes.)

### Q: How do you make sure the 3 replicas of a web app do not all run on the same node or zone?
**Mode:** no-ai

Two tools:
1. **Pod anti-affinity** on `kubernetes.io/hostname` (nodes) or
   `topology.kubernetes.io/zone` (zones) with `labelSelector: app=shop`.
   Required = strict (extra replicas stay Pending if there are fewer places);
   preferred with `weight: 100` = best effort.
2. **topologySpreadConstraints** with `maxSkew: 1`: keeps counts per zone
   (and per node with a second constraint) within 1 of each other, also
   while scaling. `whenUnsatisfiable: DoNotSchedule` is hard,
   `ScheduleAnyway` is soft.

I usually use topology spread across zones (soft or hard depending on the
SLO) plus a PodDisruptionBudget so drains do not take too many down at once.
On a single-node cluster, required anti-affinity leaves the second replica
Pending; that is the rule working, not a bug.

**Follow-ups:**
- What does topologyKey mean? (The node label whose value defines "the same place".)
- Why is required anti-affinity tricky with rolling updates? (Old and new pods share the label, and surge pods need room; it can hang a rollout.)

### Q: Taints and tolerations vs node affinity. How do you dedicate GPU nodes to ML jobs?
**Mode:** no-ai

- A **taint** on the node repels every pod that does not tolerate it. A
  **toleration** only says "I may go there"; it does not pull the pod there.
- **Node affinity / nodeSelector** on the pod pulls it to matching labels, but
  does not keep other pods off those nodes.

So for dedicated GPU nodes use both:
1. `kubectl taint nodes gpu-1 nvidia.com/gpu=present:NoSchedule` and label
   `accelerator=nvidia`.
2. ML pods: a toleration for that taint **and** a required node affinity on
   `accelerator=nvidia` (plus a GPU resource request).

Taint alone: ML pods might still land on normal nodes. Affinity alone: web
pods would fill the GPU nodes.

**Follow-ups:**
- What does NoExecute add? (Evicts running pods without a toleration; used for not-ready/unreachable nodes with a default 300 s toleration.)
- Why do DaemonSet pods often run on tainted nodes? (They carry broad tolerations, for example operator Exists.)

### Q: Walk me through patching a node's kernel with zero downtime.
**Mode:** no-ai

1. Make sure apps can lose one node: replicas spread across nodes,
   PodDisruptionBudgets (for example `minAvailable: 2` for shop), spare
   capacity.
2. `kubectl cordon node-2`: no new pods.
3. `kubectl drain node-2 --ignore-daemonsets --delete-emptydir-data`: evicts
   pods one by one through the eviction API, which respects PDBs; their
   controllers recreate them on other nodes.
4. Patch and reboot; wait until the node is `Ready`.
5. `kubectl uncordon node-2`. Then the next node.

On a one-node cluster drain is an outage: in the lab it evicted CoreDNS,
Traefik and every app pod, and they all stayed Pending until uncordon.

**Follow-ups:**
- Why --ignore-daemonsets? (DaemonSet pods would be recreated on the same node anyway, so drain skips them.)
- What blocks a drain forever? (A PDB that allows 0 disruptions, or bare pods with no controller unless --force.)

### Q: An AI assistant suggests this to keep the orders worker on the payments node. Review it.
**Mode:** ai-pair

```yaml
spec:
  tolerations:
  - key: dedicated
    operator: Equal
    value: payment
    effect: NoExecute
```

"With this toleration, orders always runs on the payments node, and the node
was tainted with `kubectl taint nodes lab dedicated=payments:NoSchedule`."

Problems:
1. **Value typo**: `payment` vs the taint's `payments`. With operator Equal
   the toleration does not match, so the pod stays Pending with
   `had untolerated taint {dedicated: payments}`.
2. **Wrong effect**: the taint is `NoSchedule`; a toleration for `NoExecute`
   does not tolerate it. Effects must match (or leave effect empty to
   tolerate all effects of that key).
3. **Wrong claim**: a toleration never attracts a pod. On a cluster with other
   nodes, orders may land anywhere. To pin it, add node affinity to a label
   the payments node carries (for example `dedicated=payments`).

Fix:

```yaml
spec:
  tolerations:
  - key: dedicated
    operator: Equal
    value: payments
    effect: NoSchedule
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
        - matchExpressions:
          - key: dedicated
            operator: In
            values: ["payments"]
```

plus `kubectl label node <payments-node> dedicated=payments`.

Verify: `kubectl rollout status deploy/orders`, `kubectl get pod -l app=orders -o wide`
shows the payments node, and a pod without the toleration stays Pending with
the untolerated-taint message.

**Follow-ups:**
- How would you tolerate any value of the key? (`operator: Exists` without value.)
- How do you check a node's taints? (`kubectl describe node <n> | grep Taints` or `-o jsonpath='{.spec.taints}'`.)
