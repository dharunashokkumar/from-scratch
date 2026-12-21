### Q: What is Helm, and what are a chart, a release and a revision?
**Mode:** no-ai

Helm is the package manager for Kubernetes. A **chart** is a folder with
`Chart.yaml` (name, chart version, appVersion), `values.yaml` (defaults) and
`templates/` (Kubernetes YAML with Go-template blanks). Helm merges the values,
renders the templates into plain YAML and sends it to the API server, like
kubectl would, using your kubeconfig and RBAC. Installing a chart creates a
**release**: one named, installed copy (`helm install shop ./shop`). The same
chart can be installed many times (`shop`, `shop-staging`). Each install,
upgrade or rollback of a release adds a **revision**, a full snapshot of
values and rendered manifest, so `helm history shop` shows what changed and
`helm rollback shop 1` can go back.

**Follow-ups:**
- What is the difference between `version` and `appVersion` in Chart.yaml? (Chart version changes when the templates change; appVersion is the version of the app inside, shown in helm list.)
- Is there a server component? (Not in Helm 3. Helm 2 had Tiller, removed for security reasons.)
- Why name objects after `.Release.Name`? (Two releases of one chart in a namespace would otherwise collide.)

### Q: How do values work, and which value wins?
**Mode:** no-ai

Defaults live in the chart's `values.yaml`. You override with whole files
(`-f values-prod.yaml`, several allowed, later files win) and with single keys
(`--set replicaCount=3`, `--set image.tag=1.28-alpine`). Precedence from
weakest to strongest: chart values.yaml < `-f` files in order < `--set`. In the
lab, a file saying 4 and `--set replicaCount=6` rendered `replicas: 6`.
Practice: keep per-environment values in reviewed files in git, use `--set`
only for things the pipeline computes, like the image tag of the build. Watch
out: `--set` values are not carried to the next `helm upgrade` unless you pass
them again (or use `--reuse-values`, which has its own surprises), and
`--set` guesses types (use `--set-string` when a value must stay text).

**Follow-ups:**
- How do you see what a release was installed with? (`helm get values shop`, `--all` for merged values, `helm get manifest shop` for the YAML.)
- How do you preview a change before applying it? (`helm template` with the same values, or the helm-diff plugin's `helm diff upgrade`.)

### Q: A Helm upgrade broke production. Walk me through the rollback.
**Mode:** no-ai

1. Confirm and stop the bleeding first: `helm history shop` shows the
   revisions and which one is deployed; `kubectl get pods` / `rollout status`
   shows the damage.
2. `helm rollback shop <last-good-revision> --wait` (for example
   `helm rollback shop 1`). Helm re-applies that revision's stored manifest as a
   **new** revision (history: `3 deployed Rollback to 1`), for every object of
   the release together, not only the Deployment.
3. Verify from the user's side (curl through the ingress) and with
   `helm history` / `kubectl rollout status`.
4. Then fix the chart or values in git, so the next pipeline run does not
   redeploy the bad version. Rollback only changes the cluster.
5. Prevent: deploy with `helm upgrade --install --atomic --timeout`, which
   rolls back by itself when pods do not become ready, plus readiness probes
   that mean something.

**Follow-ups:**
- How is this different from `kubectl rollout undo`? (That only rolls back one Deployment's pod template; Helm rolls back every object of the release and records it.)
- Can rollback bring back a deleted PVC's data? (No. Helm restores objects, not data.)
- What if the bad revision ran a database migration hook? (Rollback does not undo data changes; migrations must be backward compatible.)

### Q: Where does Helm store its state, and why does that matter for security?
**Mode:** no-ai

Helm 3 stores each revision as a Secret of type `helm.sh/release.v1` in the
release's namespace: `sh.helm.release.v1.shop.v1`, `v2`, ... with labels
`owner=helm,name=shop`. It contains the chart, the values and the rendered
manifest, compressed. Consequences: anyone who can read Secrets in that
namespace can read every value ever passed to the chart, including passwords
given with `--set`; history is per namespace; `helm uninstall` deletes it
(unless `--keep-history`); Helm keeps 10 revisions by default
(`--history-max`). So: do not pass real secrets as plain values (use an
external secret store or sealed/external secrets), and restrict `get` on
Secrets with RBAC.

**Follow-ups:**
- What happens if someone deletes those Secrets by hand? (Helm forgets the release; the objects stay but are no longer managed.)
- What does a release stuck in "pending-upgrade" mean? (A previous helm process died mid-upgrade; roll back or fix the status before the next upgrade.)

### Q: Helm or Kustomize?
**Mode:** no-ai

Helm uses templates with values and adds packaging, versioned releases,
history, rollback and sharing through chart repositories. Kustomize
(`kubectl apply -k`) uses no templates: a plain, valid base YAML plus small
overlays that patch it per environment (replicas, image tag, labels). Kustomize
is simpler and the YAML stays readable, but it has no release history or
rollback of its own. Choose Helm to package an app for others or to install
third-party software; Kustomize for small environment differences in your own
repo; many teams combine them (Helm renders, Kustomize patches), often driven
by a GitOps tool such as Argo CD or Flux.

**Follow-ups:**
- How does Argo CD use Helm charts? (It renders them itself and applies the result; the Git repo, not helm history, becomes the source of truth.)

### Q: An AI assistant wrote this template for Ravi's chart. Review it.
**Mode:** ai-pair

```yaml
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      app: {{ .Values.appName }}
      version: {{ .Values.image.tag }}
  template:
    metadata:
      labels:
        app: {{ .Values.appName }}
        version: {{ .Values.image.tag }}
    spec:
      containers:
        - name: shop
          image: nginx:{{ .Values.image.tag }}
          env:
            - name: DB_PASSWORD
              value: {{ .Values.dbPassword }}
```

Model answer:
1. **Selector contains the image tag.** A Deployment's selector is immutable,
   so the first `helm upgrade --set image.tag=1.28-alpine` fails with
   "field is immutable". Selectors must use stable labels only (name and
   instance); put `version` in the pod labels, not in the selector.
2. **Labels come from a free value.** Use a shared `include "shop.selectorLabels"`
   built from `.Chart.Name` and `.Release.Name`, so two releases never select
   each other's pods.
3. **Unquoted values.** `version: {{ .Values.image.tag }}` with tag `1.20`
   renders a number and breaks label validation; use `| quote`.
4. **Hard-coded repository** `nginx:`: take `.Values.image.repository` too.
5. **Password as a plain value.** It ends up in the Deployment and in the
   release Secrets in clear text for anyone who reads them. Reference a Secret
   with `valueFrom.secretKeyRef`.
6. No checksum annotation, so a config change would not roll pods (if config
   comes from a ConfigMap in the chart).

How I verify: `helm lint`, `helm template shop ./shop --set image.tag=1.20`
to see the rendered output, then install in a test namespace and run an
upgrade that changes the tag to prove the selector no longer blocks it.

**Follow-ups:**
- How would you test a chart in CI? (helm lint, helm template piped into a schema validator such as kubeconform, install into a kind/k3s cluster and run `helm test`.)
- What does `values.schema.json` add? (Validation of value types and required keys at install time.)
