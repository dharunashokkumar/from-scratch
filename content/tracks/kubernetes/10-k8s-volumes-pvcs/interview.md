### Q: Explain PV, PVC and StorageClass, and how dynamic provisioning works.
**Mode:** no-ai

- **PersistentVolume (PV):** a cluster-wide object representing real storage
  (a cloud disk, an NFS export, a local folder) with a size, access modes, a
  reclaim policy and sometimes node affinity.
- **PersistentVolumeClaim (PVC):** a namespaced request from an app: "1Gi,
  ReadWriteOnce, class fast-ssd". Pods mount PVCs, never PVs directly. A PVC
  binds to exactly one PV.
- **StorageClass:** a recipe for making PVs: provisioner (a CSI driver like
  `ebs.csi.aws.com`, or `rancher.io/local-path` in k3s), parameters (disk
  type, IOPS), `reclaimPolicy` and `volumeBindingMode`.

Dynamic provisioning: the PVC names a class (or gets the default). With
`WaitForFirstConsumer` nothing happens until a pod using the PVC is scheduled;
then the provisioner creates the disk in that node's zone, creates a PV, and
the PV controller binds them. The kubelet (through the CSI driver) attaches
and mounts it. In our lab: PVC Pending with event "waiting for first consumer",
pod created, PV `pvc-2e6e25de...` appeared, PVC Bound.

**Follow-ups:**
- Why WaitForFirstConsumer instead of Immediate? (Topology: a zonal disk created before scheduling may land in a zone where the pod cannot run.)
- What is static provisioning? (An admin pre-creates PVs; PVCs bind to a matching one.)

### Q: A PVC is stuck in Pending. How do you debug it?
**Mode:** no-ai

1. `kubectl describe pvc <name>` and read events.
2. `WaitForFirstConsumer`: normal until a pod uses it. If a pod uses it and is
   also Pending, debug the pod's scheduling.
3. `ProvisioningFailed`: the class cannot satisfy the request. We saw
   local-path refuse RWX: "NodePath only supports ReadWriteOnce and
   ReadWriteOncePod". Also quotas, cloud API errors, wrong parameters.
4. No class and no default class, or a class name typo: nothing will provision.
   `kubectl get storageclass`.
5. Static PVs: no PV matches size, access mode, class or selector.
6. Check the provisioner/CSI controller pods and their logs.

**Follow-ups:**
- The pod is Pending with "volume node affinity conflict". Meaning? (Its PV is pinned to a node or zone the pod cannot be scheduled to: taints, node selectors, or the node is gone.)
- Can you grow a PVC? (Yes if the class has allowVolumeExpansion: true; edit spec.resources.requests.storage. local-path in k3s says false.)

### Q: Three replicas of a web app need to share uploaded files. One teammate mounts one RWO PVC in the Deployment. What goes wrong and what are the options?
**Mode:** no-ai

RWO means one **node** at a time. While all three pods are on the same node it
"works", which makes it a time bomb: after a reschedule or scale-up to another
node, the new pod is stuck (Multi-Attach error or volume node affinity
conflict). Options:
1. RWX storage (NFS, CephFS, EFS, Azure Files) if files really must be shared.
2. Better for web apps: store uploads in object storage (S3/GCS/MinIO) and keep
   pods stateless.
3. If each replica needs its own disk (databases, Kafka), use a StatefulSet
   with `volumeClaimTemplates`, which creates one PVC per replica.

**Follow-ups:**
- What does RWOP add? (Only one pod cluster-wide may mount it: a single-writer guarantee.)

### Q: An AI assistant suggests this to give the orders worker persistent storage. Review it.
**Mode:** ai-pair

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: orders
spec:
  replicas: 2
  selector:
    matchLabels: {app: orders}
  template:
    metadata:
      labels: {app: orders}
    spec:
      containers:
      - name: worker
        image: busybox:1.36
        command: ["sh", "-c", "sleep 3600"]
        volumeMounts:
        - name: journal
          mountPath: /var/lib/orders
      volumes:
      - name: journal
        hostPath:
          path: /var/lib/orders
```

Problems:
1. **hostPath** ties the data to whichever node each pod lands on: after a
   reschedule the pod sees a different, empty folder, so it is not persistent
   in any useful sense.
2. It breaks isolation: the pod writes into the node's filesystem, often as
   root; Pod Security `baseline` forbids it, so it may be rejected anyway.
3. Two replicas would write the same node folder if they share a node, or
   different folders if not: inconsistent behaviour.

Fix: a PVC per replica. For a queue journal, a StatefulSet with
`volumeClaimTemplates` (`storage: 1Gi`, `ReadWriteOnce`, a real StorageClass).
If it really is one shared journal, run one replica with one PVC, or use RWX
storage that supports concurrent writers.

How I verify: `kubectl get pvc` shows one Bound claim per replica; write a
file, `kubectl delete pod orders-0`, and the new `orders-0` still has it;
`kubectl get pv` shows the reclaim policy I expect.

**Follow-ups:**
- The AI says "use emptyDir instead, it is simpler". OK? (Only for scratch data: it is deleted with the pod.)
- How do you make sure deleting the PVC by mistake does not lose the journal? (Retain reclaim policy, backups or volume snapshots, RBAC on delete.)

### Q: What happens to data when you delete a pod, a PVC, or a PV?
**Mode:** no-ai

- **Delete the pod:** container filesystem and emptyDir are gone. PVC and PV
  stay Bound; a new pod with the same claim sees the same data (we deleted
  `notes-db` and the notes were still there).
- **Delete the PVC:** blocked while a pod uses it (finalizer
  `kubernetes.io/pvc-protection`). Afterwards the PV's reclaim policy decides:
  `Delete` removes the PV and the real storage; `Retain` leaves the PV
  `Released` with the data for manual recovery.
- **Delete the PV:** blocked while bound (`kubernetes.io/pv-protection`);
  whether the backing storage is removed again depends on the reclaim policy
  and driver.

**Follow-ups:**
- How do you reuse a Released PV? (Copy the data out, or remove spec.claimRef so a new PVC can bind it.)
- How do you back up PVs? (VolumeSnapshots through the CSI driver, or tools like Velero.)
