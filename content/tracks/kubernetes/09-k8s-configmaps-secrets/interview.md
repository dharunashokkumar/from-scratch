### Q: What is the difference between a ConfigMap and a Secret? Are Secrets secure?
**Mode:** no-ai

Both are key/value objects in the API server that pods consume as env vars or
files, up to 1 MiB each. A **ConfigMap** holds non-sensitive settings in plain
text. A **Secret** holds sensitive values, stored base64-encoded under `data`,
with a `type` (`Opaque`, `kubernetes.io/tls`, `kubernetes.io/dockerconfigjson`...).

By default a Secret is **not** encrypted: base64 is an encoding anyone can
reverse (`kubectl get secret shop-db -o jsonpath='{.data.DB_PASSWORD}' | base64 -d`
prints the password). What makes Secrets safer is what you build around them:
- RBAC that lets fewer people and service accounts `get`/`list` Secrets
  (and `list` reveals all values, not just names).
- Encryption at rest in etcd (`EncryptionConfiguration` with aesgcm/aescbc or
  a KMS provider).
- Secret volumes live in tmpfs on the node, never on disk.
- External managers (Vault, AWS/GCP secret managers) synced in by External
  Secrets Operator or the Secrets Store CSI driver, with rotation and audit.

**Follow-ups:**
- Who can read a Secret even without RBAC permission to get it? (Anyone who can create a pod in that namespace can mount it; anyone with etcd or node root access.)
- How do you keep Secrets in Git safely? (Sealed Secrets or SOPS-encrypted files; never plain base64.)

### Q: I updated a ConfigMap but my app still uses the old value. Why, and how do you fix it?
**Mode:** no-ai

It depends how the pod consumes it:
1. **Env vars** (`configMapKeyRef`, `envFrom`) are copied into the process when
   the container starts. A running process's environment never changes, so you
   must restart the pods: `kubectl rollout restart deploy/shop`.
2. **Volume mounts** of the whole ConfigMap are refreshed by the kubelet after
   a delay (sync period plus cache, about a minute in our lab: 66 s). The app
   must re-read the file (watch it or reload). nginx, for example, needs a reload.
3. **subPath** mounts never refresh.

For automatic rollouts, put a hash of the config in a pod template annotation
(Helm's `checksum/config` pattern) or use versioned immutable ConfigMaps
(`shop-config-v2`), so every config change is a normal rollout with an easy
rollback.

**Follow-ups:**
- Why might versioned immutable ConfigMaps be better than editing one in place? (Rollback restores the old reference; no surprise partial updates; less kubelet watch load.)
- How do you see what value a running container actually has? (`kubectl exec deploy/shop -- printenv THEME` and `cat` the mounted file.)

### Q: A pod is stuck in CreateContainerConfigError. Walk me through it.
**Mode:** no-ai

1. `kubectl describe pod <pod>` and read the events: usually
   `Error: configmap "orders-config" not found` or `secret ... not found` or
   `couldn't find key QUEUE in ConfigMap`.
2. Check the object exists **in the same namespace** as the pod
   (`kubectl get cm,secret -n <ns>`) and the key name is spelled exactly.
3. Fix by creating it, correcting the reference, or marking the reference
   `optional: true` if absence is valid.
4. No restart needed: the kubelet retries and starts the container once the
   reference resolves.

**Follow-ups:**
- What status do you see instead if the ConfigMap is used as a volume and missing? (The pod stays in ContainerCreating with a FailedMount event.)

### Q: An AI assistant wrote this for Anu's notes API. Review it.
**Mode:** ai-pair

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: notes-db
data:
  DB_PASSWORD: anu-pass-92
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: notes
spec:
  replicas: 3
  selector:
    matchLabels: {app: notes}
  template:
    metadata:
      labels: {app: notes}
    spec:
      containers:
      - name: api
        image: python:3.12-alpine
        env:
        - name: DB_PASSWORD
          value: anu-pass-92
        - name: LOG_LEVEL
          valueFrom:
            configMapKeyRef: {name: notes-config, key: log_level}
```

Problems:
1. `data:` must hold base64. `anu-pass-92` is not valid base64, so the API
   rejects it. Use `stringData:` for plain text, or encode it.
2. The Deployment ignores the Secret and **hard-codes the password** in
   `value:`. It is now visible in the Deployment spec, in `kubectl describe`,
   and in Git. Use `valueFrom.secretKeyRef: {name: notes-db, key: DB_PASSWORD}`,
   or better mount the Secret as a file.
3. The ConfigMap `notes-config` is not defined here. If it does not exist, the
   pods sit in `CreateContainerConfigError`. Create it, or mark it `optional: true`
   if a default log level is fine.
4. The Secret manifest itself should not live in Git with a real value; use
   Sealed Secrets/SOPS or an external secret manager.

How I verify: `kubectl apply --dry-run=server -f` catches the base64 error;
after the fix `kubectl get deploy notes -o yaml | grep -c anu-pass` is 0;
`kubectl rollout status deploy/notes`; `kubectl exec deploy/notes -- printenv
DB_PASSWORD` shows the value comes through.

**Follow-ups:**
- The AI suggests `envFrom: secretRef` for everything. Any risk? (Every key becomes an env var, including ones added later; env vars leak more easily than files; key names must be valid.)
- How would you rotate the password without downtime? (Database accepts old and new during the switch; update the Secret; rollout restart; then remove the old password.)

### Q: How do you manage secrets for a production cluster end to end?
**Mode:** no-ai

1. Source of truth outside the cluster: Vault or a cloud secret manager, with
   access policies and audit logs.
2. Sync into the cluster with External Secrets Operator (creates normal
   Secrets) or the Secrets Store CSI driver (mounts files directly).
3. Encrypt etcd at rest, ideally with a KMS provider.
4. RBAC: app service accounts can read only their own Secrets; humans rarely
   need `get secrets` in production.
5. Consume as files where possible; rotate regularly; restart or reload apps
   on rotation (a checksum annotation or a reloader controller).
6. Git holds only references or encrypted values (Sealed Secrets, SOPS).

**Follow-ups:**
- What is the blast radius of `list secrets` cluster-wide? (Every secret in every namespace, including service account and TLS keys.)
