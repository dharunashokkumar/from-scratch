---
id: k8s-volumes-pvcs
title: "Volumes, PersistentVolumes and PVCs: data that survives"
track: kubernetes
level: 1
minutes: 50
prerequisites: [k8s-pods]
skills: [k8s-volumes, emptydir, hostpath, persistent-volume, persistent-volume-claim, storageclass, dynamic-provisioning, access-modes, reclaim-policy]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A container's filesystem is thrown away when the container restarts, and a
pod's volumes go away when the pod is deleted. That is fine for Ravi's `shop`
web server, which keeps nothing. It is a disaster for Anu's `notes` database,
the uploads folder or a queue's journal. Kubernetes separates **"I need 1 GiB
of disk"** (a PersistentVolumeClaim, written by the app team) from **"here is a
real disk"** (a PersistentVolume, made by an admin or by a provisioner).
Interviews ask: what is the difference between a PV and a PVC, what is a
StorageClass, what do RWO and RWX mean, why is my PVC Pending, and what happens
to the data when I delete things.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **hotel with a storage-locker service**.
A guest (a pod) gets a room. Anything left **in the room** is cleaned out when
the guest checks out. If two friends share one room, they can both use the
**shared drawer** in that room, but it is emptied at checkout too.

For things that must last, the guest fills in a **locker request form**: "I
need a medium locker, only I will open it". The **storage desk** reads the
form, picks the right **locker type** from its price list, and, the first time
the guest actually comes to use it, builds a locker in the basement and puts the
guest's name tag on it. The guest can check out and check in again next week:
the locker and everything in it are still there. When the form is cancelled,
the locker is either **destroyed** or **kept with its contents** for someone to
look at, depending on the rule printed on the locker type.

- container filesystem = the room itself (cleaned on every restart)
- emptyDir = the shared drawer in the room (shared by the containers of one pod; emptied when the pod is deleted)
- hostPath = a door from the room straight into the hotel's basement (a folder of the node itself; dangerous)
- PersistentVolume (PV) = one real locker in the basement (a piece of real storage, cluster-wide object)
- PersistentVolumeClaim (PVC) = the guest's request form ("1Gi, ReadWriteOnce"), lives in a namespace
- StorageClass = the locker type on the price list (who builds it, the rules, the reclaim policy)
- provisioner = the worker who builds lockers on demand (here `rancher.io/local-path`)
- binding = the name tag that ties exactly one form to exactly one locker
- WaitForFirstConsumer = "we build your locker only when you first show up" (so it ends up on the right floor/node)
- reclaimPolicy = what happens to the locker after the form is cancelled (Delete or Retain)

The options you choose:

```
access mode           short  meaning                                    typical storage
--------------------  -----  -----------------------------------------  --------------------------
ReadWriteOnce         RWO    read-write, mounted by ONE NODE at a time  cloud disks, local-path
                             (several pods on that node can share it)
ReadOnlyMany          ROX    read-only, many nodes                      NFS, CephFS
ReadWriteMany         RWX    read-write, many nodes                     NFS, CephFS, EFS, Azure Files
ReadWriteOncePod      RWOP   read-write, ONE POD only (k8s 1.29+ GA)    CSI drivers that support it

reclaimPolicy  after the PVC is deleted
Delete         the PV and the real storage are deleted       (default for dynamic StorageClasses)
Retain         the PV stays, phase Released, data kept        (an admin cleans up or reuses it)

volumeBindingMode     when the PV is created/bound
Immediate             as soon as the PVC exists
WaitForFirstConsumer  when the first pod using the PVC is scheduled (local-path uses this)
```

🎬 **What Kubernetes does, step by step.** A real run in the lab (node `lab`,
StorageClass `local-path`).

```
event                                       state after it
------------------------------------------  ----------------------------------------------------
kubectl apply -f notes-pvc.yaml             etcd: PVC notes-data, 1Gi RWO, class local-path
                                            phase Pending. PVs in the cluster: none
PV controller loop, round 1                 class says WaitForFirstConsumer -> do nothing yet
                                            event: "waiting for first consumer to be created"
PV controller loop, round 2..n              still no pod uses notes-data -> still Pending
kubectl apply -f notes-db.yaml (the pod)    pod notes-db Pending (its volume is not bound yet)
scheduler                                   picks node lab, marks the PVC "selected-node: lab"
local-path provisioner                      mkdir /var/lib/rancher/k3s/storage/pvc-2e6e..._default_notes-data
                                            creates PV pvc-2e6e..., 1Gi RWO, reclaim Delete,
                                            nodeAffinity: hostname In [lab]
PV controller loop, next round              binds PV <-> PVC: PVC Bound, PV Bound
                                            (no more work: loop idles for this claim)
kubelet on lab                              mounts the folder at /data in the container, pod Running
echo "Anu: buy milk" >> /data/notes.txt     folder on the node: notes.txt (1 line)
kubectl delete pod notes-db                 pod gone. PVC still Bound, PV still Bound, file kept
kubectl apply -f notes-db.yaml              new pod (new UID), same PVC -> same folder mounted
cat /data/notes.txt                         "Anu: buy milk"   (survived the pod)
kubectl patch pv ... Retain                 PV reclaim policy Retain
kubectl delete pod + kubectl delete pvc     PVC gone. PV phase Released, folder + notes.txt kept
(with Delete instead of Retain)             PV deleted AND the folder deleted: notes are gone
```

What if Anu writes the notes into the container filesystem (or an emptyDir)
instead of a PVC? Everything is lost on the next pod deletion, which happens on
every rollout, every node drain and every eviction, so "it worked yesterday"
becomes "all notes vanished after the deploy".

## Learn

### 1. The container filesystem does not last

Each container gets a fresh writable layer from its image. In the lab a pod
wrote `Ravi 85` into `/tmp/marks.txt`, then its process exited (the container
was restarted by the kubelet, `RESTARTS 1`):

```
$ kubectl exec scratchpad -- cat /tmp/marks.txt
cat: can't open '/tmp/marks.txt': No such file or directory
command terminated with exit code 1
```

Same pod, same name, but a new container: the file is gone.

### 2. emptyDir: scratch space shared inside one pod

An `emptyDir` is created empty when the pod lands on a node and deleted when
the pod is removed. It **survives container restarts** inside the pod, and every
container of the pod can mount it. Classic uses: a cache, a sidecar reading
logs another container writes, unpacking files before the app starts.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: orders-shared
spec:
  containers:
  - name: writer
    image: busybox:1.36
    command: ["sh", "-c", "i=1; while true; do echo \"order $i packed\" >> /work/log.txt; i=$((i+1)); sleep 5; done"]
    volumeMounts:
    - name: work
      mountPath: /work
  - name: reader
    image: busybox:1.36
    command: ["sh", "-c", "sleep 3600"]
    volumeMounts:
    - name: work
      mountPath: /input
      readOnly: true
  volumes:
  - name: work
    emptyDir:
      sizeLimit: 64Mi
```

```
$ kubectl exec orders-shared -c reader -- cat /input/log.txt
order 1 packed
order 2 packed
order 3 packed
order 4 packed
$ kubectl exec orders-shared -c reader -- sh -c "echo hi > /input/x"
sh: can't create /input/x: Read-only file system
command terminated with exit code 1
```

Two mount paths, one folder. `readOnly: true` is per mount. `sizeLimit`
evicts the pod if it writes more; `emptyDir: {medium: Memory}` uses RAM (tmpfs)
and counts against the memory limit.

### 3. hostPath: why it is dangerous

`hostPath` mounts a folder **of the node** into the pod. We mounted the node's
`/` at `/host`:

```
$ kubectl exec hostpath-danger -- ls /host/etc/rancher/k3s/
k3s.yaml
$ kubectl exec hostpath-danger -- grep -E "server:|client-key-data" /host/etc/rancher/k3s/k3s.yaml
    server: https://127.0.0.1:6443
    client-key-data: LS0tLS1CRUdJTiBFQyBQUklWQVRFI...
```

That is the cluster-admin kubeconfig. Any pod with hostPath can read node
secrets, other pods' data, the container runtime socket, and as root it can
write there too. Its data is also tied to one node: reschedule the pod and it
sees a different (empty) folder. Use hostPath only for node agents
(log collectors, CNI, CSI drivers) and block it for apps with Pod Security
Admission (`baseline` forbids it).

### 4. PV, PVC and StorageClass

1. A **PersistentVolume** is a cluster-wide object describing real storage:
   size, access modes, reclaim policy, and where it is (a cloud disk ID, an NFS
   path, a local folder).
2. A **PersistentVolumeClaim** is a namespaced request: "1Gi, RWO, class
   local-path". Pods never name a PV; they name a PVC.
3. A **StorageClass** says how to make PVs on demand: which provisioner (CSI
   driver), its parameters, the `reclaimPolicy` and the `volumeBindingMode`.
   A PVC with no `storageClassName` gets the default class.

```
$ kubectl get storageclass
NAME                   PROVISIONER             RECLAIMPOLICY   VOLUMEBINDINGMODE      ALLOWVOLUMEEXPANSION   AGE
local-path (default)   rancher.io/local-path   Delete          WaitForFirstConsumer   false                  4m46s
```

**Static provisioning:** an admin creates PVs by hand and PVCs bind to a
matching one. **Dynamic provisioning:** the StorageClass's provisioner creates
a PV for each PVC. Almost every cluster today is dynamic (EBS, Persistent
Disk, Azure Disk, Ceph RBD, Longhorn, local-path in k3s).

### 5. Walkthrough: a PVC for Anu's notes

1. The claim:

   ```yaml
   apiVersion: v1
   kind: PersistentVolumeClaim
   metadata:
     name: notes-data
   spec:
     accessModes:
     - ReadWriteOnce
     storageClassName: local-path
     resources:
       requests:
         storage: 1Gi
   ```

2. Apply it. It stays **Pending**, and that is correct:

   ```
   $ kubectl get pvc notes-data
   NAME         STATUS    VOLUME   CAPACITY   ACCESS MODES   STORAGECLASS   VOLUMEATTRIBUTESCLASS   AGE
   notes-data   Pending                                      local-path     <unset>                 3s
   $ kubectl describe pvc notes-data
     Normal  WaitForFirstConsumer  3s    persistentvolume-controller  waiting for first consumer to be created before binding
   ```

3. A pod that uses it:

   ```yaml
   apiVersion: v1
   kind: Pod
   metadata:
     name: notes-db
   spec:
     containers:
     - name: db
       image: busybox:1.36
       command: ["sh", "-c", "sleep 3600"]
       volumeMounts:
       - name: data
         mountPath: /data
     volumes:
     - name: data
       persistentVolumeClaim:
         claimName: notes-data
   ```

4. Now it binds:

   ```
   $ kubectl get pvc notes-data
   NAME         STATUS   VOLUME                                     CAPACITY   ACCESS MODES   STORAGECLASS   VOLUMEATTRIBUTESCLASS   AGE
   notes-data   Bound    pvc-2e6e25de-643e-44a1-8a31-20651932dab8   1Gi        RWO            local-path     <unset>                 9s
   $ kubectl get pv
   NAME                                       CAPACITY   ACCESS MODES   RECLAIM POLICY   STATUS   CLAIM                STORAGECLASS   VOLUMEATTRIBUTESCLASS   REASON   AGE
   pvc-2e6e25de-643e-44a1-8a31-20651932dab8   1Gi        RWO            Delete           Bound    default/notes-data   local-path     <unset>                          2s
   ```

5. The PV points at a folder on node `lab` and is pinned to that node:

   ```
   $ kubectl get pv pvc-2e6e25de-643e-44a1-8a31-20651932dab8 -o yaml
     local:
       path: /var/lib/rancher/k3s/storage/pvc-2e6e25de-643e-44a1-8a31-20651932dab8_default_notes-data
     nodeAffinity:
       required:
         nodeSelectorTerms:
         - matchExpressions:
           - key: kubernetes.io/hostname
             operator: In
             values:
             - lab
     persistentVolumeReclaimPolicy: Delete
     volumeMode: Filesystem
   ```

   `volumeMode: Filesystem` means the pod gets a mounted folder; `Block`
   would give a raw device (databases that manage their own disk format).

6. Write, delete the pod, create it again, read:

   ```
   $ kubectl exec notes-db -- cat /data/notes.txt
   Anu: buy milk
   Ravi: restock 3 items
   $ kubectl delete pod notes-db
   $ kubectl get pvc notes-data
   NAME         STATUS   VOLUME                                     CAPACITY   ...
   notes-data   Bound    pvc-2e6e25de-643e-44a1-8a31-20651932dab8   1Gi        ...
   $ kubectl apply -f notes-db.yaml && kubectl wait --for=condition=Ready pod/notes-db
   $ kubectl exec notes-db -- cat /data/notes.txt
   Anu: buy milk
   Ravi: restock 3 items
   ```

Note one honest detail: `df -h /data` inside the pod showed the node's whole
disk (`252.0G`), not 1Gi. local-path does not enforce the size; real cloud
disks do.

### 6. Access modes in practice

RWO is per **node**, not per pod. A second replica on another node cannot
mount an RWO volume, so a Deployment with 3 replicas and one RWO PVC works only
while all pods happen to share a node. For one-writer databases use a
StatefulSet (lesson 15), which gives each replica its own PVC. Asking for a
mode the provisioner cannot make leaves the PVC Pending. Real output when we
asked local-path for RWX:

```
Warning  ProvisioningFailed  failed to provision volume with StorageClass "local-path": NodePath only supports ReadWriteOnce and ReadWriteOncePod (1.22+) access modes
```

### 7. Reclaim policy: what deleting does

With `Delete`, deleting the PVC deletes the PV **and the data**. To protect a
volume, patch the PV to `Retain`:

```
$ kubectl patch pv pvc-2e6e25de-... -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
$ kubectl delete pod notes-db; kubectl delete pvc notes-data
$ kubectl get pv
NAME                                       CAPACITY   ACCESS MODES   RECLAIM POLICY   STATUS     CLAIM                ...
pvc-2e6e25de-643e-44a1-8a31-20651932dab8   1Gi        RWO            Retain           Released   default/notes-data   ...
$ ls /var/lib/rancher/k3s/storage/*/
notes.txt
```

A `Released` PV is not reused automatically (it still has the old claimRef);
an admin copies the data out or clears `spec.claimRef` to let a new PVC bind.
Also: a PVC in use by a pod is protected by a finalizer
(`kubernetes.io/pvc-protection`), so `kubectl delete pvc` waits until the pod is gone.

### 8. Debugging a Pending PVC

1. `kubectl describe pvc`: read the events.
2. `WaitForFirstConsumer`: normal until a pod uses it.
3. `ProvisioningFailed`: wrong access mode, unknown class, quota, cloud error.
4. No `storageClassName` and no default class: nothing will ever provision it.
5. A pod stuck Pending with `volume node affinity conflict`: its PV lives on a
   node (or zone) the pod cannot go to.

## Do it
Open the lab: you will share an emptyDir between two containers, create a PVC
and watch it wait for its first consumer, bind it with a pod, delete and
recreate the pod to prove the data survives, and protect the volume with the
Retain reclaim policy.

## Check yourself
Take the quiz: emptyDir vs PVC lifetime, PV vs PVC vs StorageClass, RWO vs RWX
vs RWOP, WaitForFirstConsumer, Delete vs Retain, and why hostPath is risky.

## Interview angle
Expect "PV vs PVC vs StorageClass", "my PVC is Pending, why?", "can three
replicas share one RWO volume?" and "what happens to the data when I delete the
PVC?". Strong answers mention dynamic provisioning through a CSI driver, that
RWO is per node, WaitForFirstConsumer for topology, reclaim policies, and
StatefulSets with volumeClaimTemplates for per-replica storage.
