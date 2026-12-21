### Q: Write a Deployment manifest for an nginx web app with 3 replicas on port 80, and explain each part.
**Mode:** no-ai

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
  labels:
    app: shop
spec:
  replicas: 3
  selector:
    matchLabels:
      app: shop
  template:
    metadata:
      labels:
        app: shop
    spec:
      containers:
      - name: web
        image: nginx:1.27-alpine
        ports:
        - containerPort: 80
```

- `apiVersion: apps/v1` + `kind: Deployment`: which API group, version and
  type. Core types like Pod and Service use plain `v1`.
- `metadata`: name (unique per namespace and kind) and labels.
- `spec.replicas`: desired pod count.
- `spec.selector.matchLabels`: which pods this Deployment owns. It must match
  `spec.template.metadata.labels`, or the API server rejects it.
- `spec.template`: the pod to stamp out (its own metadata and spec).
- `containers` is a list: name, a pinned image (never `latest`), and the port
  as documentation.

In production I would add resource requests and limits, readiness and
liveness probes, and config from ConfigMaps and Secrets (later lessons). With
a terminal I would not type it from memory: `kubectl create deployment shop
--image=nginx:1.27-alpine --replicas=3 --dry-run=client -o yaml` and clean it
up.

**Follow-ups:**
- What happens if the selector does not match the template labels? (Rejected: ``spec.template.metadata.labels: Invalid value: ... `selector` does not match template `labels` ``.)
- Can you change the selector later? (No, it is immutable for apps/v1 Deployments; you create a new Deployment.)

### Q: What is the difference between `kubectl apply`, `kubectl create` and `kubectl replace`?
**Mode:** no-ai

- `create -f`: imperative create. Fails with AlreadyExists if the object is
  there.
- `apply -f`: declarative. Creates the object if missing, otherwise updates
  only the fields your file manages. It remembers what you applied last
  (`last-applied-configuration` annotation, or field managers with
  `--server-side`) and does a three-way merge between that, your file and the
  live object, so fields set by others (an HPA's replicas, a label added by a
  tool) survive. Idempotent: apply twice, the second says `unchanged`.
- `replace -f`: swaps the whole object for your file. Anything not in the file
  is lost (I have seen a hand-added label disappear this way), and it fails if
  the object does not exist.

For anything kept in git I use `apply`, preceded by `kubectl diff`.

**Follow-ups:**
- What does kubectl diff exit with when there are changes? (1; 0 means no differences, greater than 1 means an error.)
- What is server-side apply? (`kubectl apply --server-side`: the API server tracks which manager owns each field and reports conflicts, instead of kubectl's annotation.)

### Q: How do labels and selectors work, and where does Kubernetes itself use them?
**Mode:** no-ai

Labels are `key=value` tags on any object (`app=shop`, `tier=frontend`,
`env=prod`). Selectors pick objects by labels: equality (`app=shop`,
`app!=shop`), set-based (`tier in (frontend,backend)`, `!canary`), with commas
meaning AND.

Kubernetes is built on them:
- A **Deployment / ReplicaSet** owns the pods matching `selector.matchLabels`.
- A **Service** sends traffic to pods matching its `selector`.
- **NetworkPolicies**, **PodDisruptionBudgets**, node selectors and affinity
  all select by labels.

That is also a classic outage: change a pod template's `app` label and the
Service suddenly has zero endpoints. Annotations, by contrast, are for
non-identifying data (tool settings, build info) and cannot be selected on.

**Follow-ups:**
- How do you add, change and remove a label on a live pod? (`kubectl label pod X tier=web`, `--overwrite` to change, `tier-` to remove.)
- What is `pod-template-hash`? (A label the Deployment adds so each ReplicaSet selects only its own pods.)

### Q: An AI assistant gave you this manifest and command. Review them.
**Mode:** ai-pair

```yaml
apiVersion: v1
kind: Deployment
metadata:
  name: notes
spec:
  replicas: "2"
  selector:
    matchLabels:
      app: notes-api
  template:
    metadata:
      labels:
        app: notes
    spec:
    containers:
    - name: api
      image: python:3.12-alpine
      command: ["python", "-m", "http.server", "5000"]
status:
  readyReplicas: 2
```

"Run `kubectl replace --force -f notes.yaml` on prod to deploy it."

Problems:

1. `apiVersion: v1` is wrong for a Deployment: it is `apps/v1` (`no matches
   for kind "Deployment" in version "v1"`).
2. `replicas: "2"` is a string; the field is an integer. The API server
   answers `cannot unmarshal string into Go struct field
   DeploymentSpec.spec.replicas of type int32`. Write `2`.
3. The selector `app: notes-api` does not match the template label
   `app: notes`: rejected with `` `selector` does not match template `labels` ``.
4. `containers:` is at the same indentation as `spec:` instead of inside it,
   so the pod spec is empty (and `containers` becomes an unknown field of the
   template).
5. `status:` does not belong in a manifest; the cluster writes it.
6. `replace --force` **deletes and recreates** the Deployment, killing all
   pods at once: an outage on prod. Use `kubectl apply`.

Fixed:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: notes
spec:
  replicas: 2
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

How I would verify: `kubectl config current-context` (am I on the right
cluster?), `kubectl apply --dry-run=server -f notes.yaml` (the API server
validates without saving), `kubectl diff -f notes.yaml`, then `kubectl apply`
and `kubectl rollout status deployment/notes`.

**Follow-ups:**
- What is the difference between --dry-run=client and --dry-run=server? (client: kubectl only builds the object; server: the API server runs validation and admission but does not persist it.)
- How would you catch these errors in CI? (`kubectl apply --dry-run=server` against a test cluster, or a schema validator such as kubeconform.)

### Q: How do you get exactly one value out of the cluster for a shell script?
**Mode:** no-ai

Use `-o jsonpath` (or `-o json` piped to `jq`). Find the path by reading
`-o yaml` first, then:

```
kubectl get deploy shop -o jsonpath='{.spec.template.spec.containers[0].image}'
kubectl get pods -l app=shop -o jsonpath='{range .items[*]}{.metadata.name} {.status.podIP}{"\n"}{end}'
kubectl get pod notes -o jsonpath='{.spec.containers[?(@.name=="api")].image}'
```

`.items` is the list a multi-object get returns, `{range}...{end}` loops,
`[?()]` filters. `-o custom-columns=NAME:.metadata.name,IP:.status.podIP`
gives a table with chosen columns, and `-o name` gives `kind/name` lines for
piping into other commands. In scripts, also wait properly
(`kubectl wait --for=condition=Ready`, `kubectl rollout status`) instead of
sleeping.

**Follow-ups:**
- Why not grep the normal `kubectl get` output? (Columns change between versions and with -o wide; jsonpath is stable and exact.)
- How do you sort pods by restart count? (`--sort-by='.status.containerStatuses[0].restartCount'`.)
