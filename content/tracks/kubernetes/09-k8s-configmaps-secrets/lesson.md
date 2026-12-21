---
id: k8s-configmaps-secrets
title: "ConfigMaps and Secrets: settings outside the image"
track: kubernetes
level: 1
minutes: 45
prerequisites: [k8s-pods]
skills: [k8s-configmap, k8s-secret, env-from-configmap, config-volume-mount, rollout-restart, secret-management]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the Docker track you learned to keep settings out of the image (`ENV`
defaults plus `docker run -e`). In Kubernetes the same image `shop:1.0` runs in
dev, staging and production, with a different theme, database address and
password in each. Those values live in two objects: **ConfigMaps** for plain
settings and **Secrets** for passwords, tokens and keys. Interviewers love the
follow-up questions here: "is a Secret encrypted?" (by default, no), "I changed
the ConfigMap, why does my app still use the old value?" (env vars are frozen at
start), and "how do you keep secrets out of Git?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop is a **restaurant chain**. Every branch
uses the same **kitchen** (the image). What differs per branch is written on
paper: the **menu board** on the wall (theme, currency, welcome text) and the
**safe code** for the cash box (the database password). The head office keeps
the master copies. The menu board copy is pinned on the wall, where anyone can
read it. The safe code goes in a **sealed envelope**... but the envelope is
made of tracing paper: anyone who holds it up to the light can read the code.

Every morning when a **cook starts a shift** (a container starts), the manager
hands the cook a **sticky note** with some values copied from the master copy (env
vars). The cook keeps that note all day. If head office changes the menu at
11:00, the cook's sticky note still says the old menu until their **next shift**
(restart). But the **menu board pinned on the wall** (a mounted file) is swapped
for the new one by a runner who walks around every minute or so, so the board
updates during the day.

- ConfigMap = the master menu board at head office (key/value settings, plain text, max 1 MiB)
- Secret = the safe code in a tracing-paper envelope (same shape as a ConfigMap, values base64-encoded, handled a bit more carefully)
- base64 = writing the code in a different alphabet (anyone can turn it back; it is NOT a lock)
- env var from a ConfigMap/Secret = the sticky note (copied once at container start, never updated)
- `envFrom` = photocopying the whole board onto sticky notes (every key becomes an env var)
- volume mount = the board pinned on the kitchen wall (every key becomes a file; refreshed by the kubelet)
- kubelet = the runner who brings notes at shift start and swaps the wall boards later
- `kubectl rollout restart` = ending everyone's shift and starting a new one (new pods read new values)
- `immutable: true` = a board laminated and screwed to the wall (cannot be edited; delete and make a new one)

The ways to hand settings to a container:

```
way                         what the container sees         picks up a change?
--------------------------  ------------------------------  -------------------------------------
env + configMapKeyRef       one env var, one key            NO, only after a pod restart
env + secretKeyRef          one env var, one secret key     NO, only after a pod restart
envFrom configMapRef        every key as an env var         NO, only after a pod restart
volume configMap            every key as a file in a dir    YES, files change after ~1 minute
volume secret               every key as a file (tmpfs)     YES, files change after ~1 minute
volume + subPath            one file at an exact path       NO, subPath mounts never refresh

immutable: false (default)  you may edit the object         kubelet keeps watching it
immutable: true             edits are rejected              kubelet stops watching (less API load)
```

🎬 **What happens, step by step.** Real run from the lab, times in UTC.

```
event                                          state after it
---------------------------------------------  ---------------------------------------------------
kubectl create configmap shop-config ...       etcd: ConfigMap shop-config
                                                 THEME=light, CURRENCY=INR, welcome.txt=(2 lines)
kubectl create secret generic shop-db ...      etcd: Secret shop-db, type Opaque
                                                 DB_USER=cmF2aQ==  DB_PASSWORD=czNjcmV0LXJhdmk=
kubectl apply -f shop.yaml (Deployment)        pod shop-xxx scheduled to node lab
kubelet starts the container (15:20:02)        copies env: THEME=light, DB_PASSWORD=s3cret-ravi
                                               writes files: /etc/shop/THEME = light
                                                 /etc/shop/CURRENCY = INR, /etc/shop/welcome.txt
printenv THEME                                 light
cat /etc/shop/THEME                            light
kubectl patch ... THEME=dark (15:20:04)        etcd: THEME=dark. Pod: nothing changed yet
kubelet sync loop, round 1 (~15:20:10)         cached copy still fresh -> files unchanged (light)
kubelet sync loop, round 2..n                  still waiting for its cache to expire
kubelet sync loop, round k (15:21:14)          new data seen -> writes new folder ..2026_12_21_15_21_14,
                                               flips symlink ..data to it in one step
cat /etc/shop/THEME (about 66 s after patch)   dark
printenv THEME                                 light   (sticky note from 15:20:02 is unchanged)
kubectl rollout restart deploy/shop            new pod created, reads THEME=dark at start,
                                               old pod terminated
printenv THEME                                 dark
later kubelet sync rounds                      data equal to what is on disk -> nothing to write
```

What if you change the ConfigMap and only check the env var? You will think the
change "did not work", restart random things, or worse, believe production now
uses the new database URL while every pod still uses the old one until its next
restart.

## Learn

### 1. ConfigMap: plain settings

A ConfigMap is a map of string keys to string values. Three ways to create it:

1. From literals: `--from-literal=THEME=light`.
2. From a file: `--from-file=welcome.txt` (the key is the file name, the value
   is the whole file).
3. From YAML, the way you keep it in Git:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: shop-config
data:
  THEME: light
  CURRENCY: INR
  welcome.txt: |
    Welcome to Ravi's shop!
    Free delivery above 500 rupees.
```

Real output after one `kubectl create configmap shop-config
--from-literal=THEME=light --from-literal=CURRENCY=INR --from-file=welcome.txt`:

```
$ kubectl get configmap shop-config -o yaml
apiVersion: v1
data:
  CURRENCY: INR
  THEME: light
  welcome.txt: |
    Welcome to Ravi's shop!
    Free delivery above 500 rupees.
kind: ConfigMap
metadata:
  name: shop-config
  namespace: default
```

Values are always strings. In YAML, quote values like `"off"`, `"true"` or
`"8080"`, or YAML turns them into a boolean or a number and the API rejects
the object.

### 2. Secret: sensitive settings

A Secret looks the same, but values under `data:` are **base64-encoded**, and
it has a `type`. Create one:

```
$ kubectl create secret generic shop-db --from-literal=DB_USER=ravi --from-literal=DB_PASSWORD=s3cret-ravi
$ kubectl get secret shop-db -o yaml
apiVersion: v1
data:
  DB_PASSWORD: czNjcmV0LXJhdmk=
  DB_USER: cmF2aQ==
kind: Secret
type: Opaque
$ kubectl get secret shop-db -o jsonpath='{.data.DB_PASSWORD}' | base64 -d
s3cret-ravi
```

That last line is the whole point: **base64 is encoding, not encryption**.
Anyone who can `get` the Secret can read it. `kubectl describe secret` only
hides values on screen (`DB_PASSWORD: 11 bytes`); it is not protection.

In YAML you can skip the encoding by writing `stringData:`; the API server
encodes it for you (`stringData: {DB_PASSWORD: anu-pass-92}` was stored as
`{"DB_PASSWORD":"YW51LXBhc3MtOTI="}`).

Common Secret types:

```
Opaque                               any keys you like (default)
kubernetes.io/tls                    tls.crt + tls.key (Ingress TLS, lesson 08)
kubernetes.io/dockerconfigjson       registry login for imagePullSecrets
kubernetes.io/service-account-token  a token for a ServiceAccount (legacy style)
kubernetes.io/basic-auth, ssh-auth   username/password, ssh key
```

So what makes a Secret safer than a ConfigMap? Only things around it:
RBAC can allow reading ConfigMaps but not Secrets; the kubelet keeps Secret
volumes in **tmpfs** (RAM, never written to the node's disk; we saw
`tmpfs ... /etc/notes-db`); and clusters can turn on **encryption at rest** so
etcd stores Secrets encrypted with a key (an `EncryptionConfiguration` with
aescbc/aesgcm or a cloud KMS provider). Without that, Secrets sit in etcd in
plain base64.

### 3. Getting values into the container

The full Deployment used in the lab:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
spec:
  replicas: 1
  selector:
    matchLabels:
      app: shop
  template:
    metadata:
      labels:
        app: shop
    spec:
      containers:
      - name: nginx
        image: nginx:1.27-alpine
        env:
        - name: THEME                  # one key -> one env var
          valueFrom:
            configMapKeyRef:
              name: shop-config
              key: THEME
        - name: DB_PASSWORD            # one secret key -> one env var
          valueFrom:
            secretKeyRef:
              name: shop-db
              key: DB_PASSWORD
        volumeMounts:
        - name: config                 # every key -> one file
          mountPath: /etc/shop
          readOnly: true
      volumes:
      - name: config
        configMap:
          name: shop-config
```

Real output:

```
$ kubectl exec deploy/shop -- printenv THEME DB_PASSWORD
light
s3cret-ravi
$ kubectl exec deploy/shop -- ls -la /etc/shop
total 12
drwxrwxrwx    3 root     root          4096 Dec 21 15:20 .
drwxr-xr-x    1 root     root          4096 Dec 21 15:20 ..
drwxr-xr-x    2 root     root          4096 Dec 21 15:20 ..2026_12_21_15_20_02.2886774273
lrwxrwxrwx    1 root     root            32 Dec 21 15:20 ..data -> ..2026_12_21_15_20_02.2886774273
lrwxrwxrwx    1 root     root            15 Dec 21 15:20 CURRENCY -> ..data/CURRENCY
lrwxrwxrwx    1 root     root            12 Dec 21 15:20 THEME -> ..data/THEME
lrwxrwxrwx    1 root     root            18 Dec 21 15:20 welcome.txt -> ..data/welcome.txt
```

Each file is a symlink into a timestamped folder. On an update the kubelet
writes a new folder and flips `..data` in one atomic step, so the app never
reads a half-written file.

`envFrom` takes **all** keys at once, optionally with a prefix:

```yaml
envFrom:
- secretRef:
    name: shop-db
  prefix: SECRET_        # gives SECRET_DB_USER=ravi, SECRET_DB_PASSWORD=...
```

On Kubernetes 1.32 even the key `welcome.txt` became an env var named
`welcome.txt` through `envFrom` (relaxed env var names); older clusters skipped
such keys with an `InvalidEnvironmentVariableNames` event. Prefer simple
`UPPER_SNAKE` keys for env use.

A Secret as files, readable only by the owner:

```yaml
volumes:
- name: db
  secret:
    secretName: notes-db
    defaultMode: 0400
```

```
$ kubectl exec notes-secret-file -- ls -lL /etc/notes-db
-r--------    1 root     root            11 Dec 21 15:21 DB_PASSWORD
```

### 4. Updates: files refresh, env vars do not

Step by step, as in the trace above:

1. `kubectl patch configmap shop-config --type=merge -p '{"data":{"THEME":"dark"}}'`
2. Poll the file. In our run it changed after **about 66 seconds** (the kubelet
   sync period plus its cache TTL; expect up to a minute or two).
3. `printenv THEME` still says `light`. The process got its environment when it
   started; nothing can change the environment of a running process from outside.
4. `kubectl rollout restart deploy/shop` adds an annotation
   `kubectl.kubernetes.io/restartedAt` to the pod template, which counts as a
   template change, so the Deployment rolls out new pods. They read `dark`.

Also remember: a file mounted with `subPath` is a copy and **never** refreshes.
And the app itself must re-read the file (watch it, or read it per request);
nginx, for example, only reads its config on start or reload.

A popular pattern is to put a hash of the config into a pod template annotation
(Helm does this with `checksum/config`), so every config change automatically
causes a rollout.

### 5. Missing references break the pod start

If the ConfigMap or key does not exist, the container is not started:

```
$ kubectl get pod miss
NAME   READY   STATUS                       RESTARTS   AGE
miss   0/1     CreateContainerConfigError   0          7s
  Warning  Failed  kubelet  Error: configmap "orders-config" not found
```

Add `optional: true` to the `configMapKeyRef` / `secretKeyRef` (or to the
volume) when the value may legitimately be absent.

### 6. Immutable ConfigMaps and Secrets

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: shop-flags
data:
  PROMO: "off"
immutable: true
```

```
$ kubectl patch configmap shop-flags --type=merge -p '{"data":{"PROMO":"on"}}'
The ConfigMap "shop-flags" is invalid: data: Forbidden: field is immutable when `immutable` is set
```

Why use it: nobody changes production settings by accident, and the kubelet
stops watching the object, which lowers API server load in big clusters. To
change it, create `shop-flags-v2` and point the Deployment at it (which also
triggers a clean rollout and an easy rollback).

### 7. Secrets in real life

1. **Never commit a Secret manifest with real values to Git.** base64 in a repo
   is a public password.
2. Use one of: **Sealed Secrets** (encrypted in Git, decrypted only in the
   cluster), **SOPS** (encrypted files, decrypted in CI), or an **external
   secret manager** (HashiCorp Vault, AWS Secrets Manager, GCP Secret Manager)
   with the External Secrets Operator or the Secrets Store CSI driver.
3. Turn on **encryption at rest** for etcd, and restrict `get`/`list` on
   Secrets with RBAC (lesson 13). `list` on Secrets reveals all of them.
4. Prefer mounting secrets as files over env vars: env vars leak into crash
   dumps, `ps e` output and child processes more easily.
5. Rotate: a changed Secret only reaches env vars after a restart.

## Do it
Open the lab: you will create a ConfigMap from literals and a file, a Secret
whose value you decode by hand, inject both into Ravi's shop as env vars and
files, watch the file change while the env var stays old, fix it with a rollout
restart, and see an immutable ConfigMap reject an edit.

## Check yourself
Take the quiz: base64 vs encryption, env vs volume updates, envFrom, subPath,
immutable, and what happens when a referenced key is missing.

## Interview angle
Expect "are Kubernetes Secrets secure?" and "I updated a ConfigMap but the app
did not change, why?". Strong answers: base64 is only encoding; security comes
from RBAC, encryption at rest and external secret managers; env vars are read
once at start, mounted files refresh after a delay unless you use subPath; use
`kubectl rollout restart` or a config hash annotation to roll pods.
