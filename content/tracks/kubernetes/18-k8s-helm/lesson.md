---
id: k8s-helm
title: "Helm: packaging an app as a chart, releases, upgrades and rollbacks"
track: kubernetes
level: 2
minutes: 50
prerequisites: [k8s-services, k8s-configmaps-secrets]
skills: [helm, helm-charts, go-templates, helm-values, helm-upgrade-rollback, release-history, helm-in-ci, kustomize-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
By now Ravi's `shop` is not one YAML file. It is a ConfigMap with the page, a
Deployment, a Service, maybe an Ingress, and each of them exists three times:
for dev, staging and prod, with a different replica count, image tag and
message in each. Copying four files three times and editing them by hand is
how typos reach production. **Helm** is the package manager for Kubernetes:
you write the YAML **once** as templates with blanks in it, keep the values
that change in a separate file, and install the whole bundle with one command.
Helm also remembers every version you installed, so "go back to what we had
yesterday" is one command too. Almost every company installs third-party
software (ingress controllers, Prometheus, databases) with Helm charts, and
many CI/CD pipelines end with `helm upgrade --install`. Interviews ask "what is
Helm, what is a chart, what is a release?", "how do you roll back?", "Helm or
Kustomize?" and "where does Helm keep its state?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Helm is a **wedding-invitation printing shop**.
The shop has a **master design** for an invitation with blanks in it:
"___ and ___ invite you on ___ at ___". That design is the **chart**. A family
fills in a **form** with their own names, date and hall: those are the
**values**. The printer (**Helm**) puts the form into the blanks and prints
finished cards (plain Kubernetes YAML), then hands the cards to the **post
office** (the Kubernetes API server), which delivers them. The shop keeps an
**order book**: "Order `shop`, printing #1 on Monday with these answers,
printing #2 on Tuesday with new answers". If Tuesday's cards have a mistake,
the shop reprints Monday's answers as printing #3. It never tears a page out
of the book. The order book is kept in a locked drawer **inside the family's
own house** (Secrets in the release's namespace), not at the shop.

- chart = the master design with blanks (a folder: Chart.yaml + values.yaml + templates/)
- Chart.yaml = the label on the design folder (chart name, chart version, app version)
- templates/ = the card designs with blanks like `{{ .Values.replicaCount }}`
- values.yaml = the default answers printed on the back of the design
- `--set key=value` = one answer written on a sticky note at the counter
- `-f my-values.yaml` = a whole filled-in form you bring from home
- Go template = the blank-filling language (`{{ }}`, `if`, `range`, `include`)
- `helm template` = print a proof copy on your desk, send nothing to the post office
- `helm lint` = the shop's spell-check of the design before printing
- release = one order in the order book, with its own name (`shop`)
- revision = one printing of that order (#1, #2, #3), each a full snapshot
- `helm install` = first printing of a new order
- `helm upgrade` = a new printing of the same order with new answers or a new design
- `helm rollback shop 1` = reprint the answers of printing #1 as a NEW printing
- `helm uninstall` = cancel the order: take back every card it delivered
- release Secret `sh.helm.release.v1.shop.v3` = one page of the order book, kept in the namespace
- Kustomize = the other shop: no blanks, you take a finished card and stick patches on it

The commands you will use, and what each one changes:

```
command                          talks to cluster?  changes cluster?  new revision?
-------------------------------  -----------------  ----------------  -------------
helm create shop                 no                 no                no  (writes a starter folder)
helm lint ./shop                 no                 no                no  (checks the chart)
helm template shop ./shop        no                 no                no  (prints rendered YAML)
helm install shop ./shop         yes                yes, creates      yes (#1)
helm upgrade shop ./shop ...     yes                yes, patches      yes (#N+1)
helm upgrade --install ...       yes                install or patch  yes (CI uses this)
helm rollback shop 1             yes                yes, back to #1   yes (#N+1 = copy of #1)
helm list / status / history     yes                no                no
helm get values|manifest shop    yes                no                no
helm uninstall shop              yes                yes, deletes all  removes the history too

where values come from, weakest -> strongest (later wins):
  chart's values.yaml  <  -f file1.yaml  <  -f file2.yaml  <  --set key=value
```

🎬 **What Helm does, step by step.** Ravi's chart `/lab/shop` has
`replicaCount: 2`, `image.tag: "1.27-alpine"`, `message: "Welcome to Ravi's
shop"`. Real lab run, namespace `default`.

```
command                                  state after it
---------------------------------------  ---------------------------------------------------
helm lint /lab/shop                      "1 chart(s) linted, 0 chart(s) failed"; cluster untouched
helm template shop /lab/shop             3 objects printed: ConfigMap shop-page, Service shop,
                                         Deployment shop (replicas: 2, nginx:1.27-alpine);
                                         cluster untouched, no release exists
helm install shop /lab/shop --wait       render -> send 3 objects -> wait until 2/2 pods Ready
                                         cluster: cm shop-page, svc shop, deploy shop 2/2
                                         order book: Secret sh.helm.release.v1.shop.v1
                                         history: #1 deployed "Install complete"
helm upgrade shop /lab/shop              render with replicaCount=3, tag=1.28-alpine
  --set replicaCount=3                   deploy shop: 3 pods, nginx:1.28-alpine (rolling update)
  --set image.tag=1.28-alpine --wait     Secrets: v1, v2
                                         history: #1 superseded, #2 deployed "Upgrade complete"
helm get values shop                     USER-SUPPLIED VALUES: image.tag 1.28-alpine, replicaCount 3
helm rollback shop 1 --wait              take #1's stored manifest, apply it again
                                         deploy shop: 2 pods, nginx:1.27-alpine
                                         Secrets: v1, v2, v3 (nothing deleted)
                                         history: #1 sup, #2 sup, #3 deployed "Rollback to 1"
helm upgrade --install shop /lab/shop    release exists -> behaves as upgrade
  -f values-prod.yaml                    --set image.tag=9.9-missing: pods ImagePullBackOff,
  --set image.tag=9.9-missing            30 s timeout hit -> --atomic rolls back by itself
  --atomic --timeout 30s                 history: #4 failed, #5 deployed "Rollback to 3"
helm upgrade --install ... -f prod       good values: #6 deployed "Upgrade complete",
  --atomic                               page now says "Welcome to Ravi's shop - prod"
helm uninstall shop                      deploy, svc, cm deleted; all 6 release Secrets deleted
helm list -a                             empty: the order is gone, and so is its book
```

What if Ravi fixes prod with `kubectl edit deploy shop` instead of changing
values? The next `helm upgrade` renders the chart again from values and
overwrites his hand edit, so the "fix" silently disappears on the next deploy:
with Helm, the chart and its values are the only source of truth.

## Learn

### 1. The problem Helm solves

Without Helm you have plain YAML files. That works until you need:

1. **The same app in several environments.** Dev wants 1 replica, prod wants
   3; staging uses a test image tag. Copies of the same files drift apart.
2. **One command for a whole app.** An app is many objects. `kubectl apply -f
   dir/` works, but nothing groups them, and deleting the app means
   remembering every object.
3. **Versions and rollback.** `kubectl rollout undo` rolls back **one
   Deployment**. If the release also changed a ConfigMap and a Service, you
   need to roll back all of them together.
4. **Installing other people's software.** Prometheus is dozens of objects.
   Its maintainers ship one chart; you set a few values.

Helm 3 is a single binary on your laptop or CI runner. There is no server part
in the cluster (Helm 2 had one, called Tiller; it is gone). Helm talks to the
API server with your kubeconfig, exactly like kubectl, so it can do only what
your RBAC allows.

### 2. Anatomy of a chart

A chart is a folder. Ravi's chart in the lab:

```
shop/
  Chart.yaml              # name, chart version, appVersion
  values.yaml             # default values
  templates/
    _helpers.tpl          # named snippets (files starting with _ render nothing)
    configmap.yaml        # the page
    deployment.yaml
    service.yaml
```

`Chart.yaml`:

```yaml
apiVersion: v2                 # v2 = Helm 3 chart
name: shop
description: Ravi's shop web front (nginx)
type: application
version: 0.1.0                 # version of the CHART (bump when templates change)
appVersion: "1.27-alpine"      # version of the APP inside (shown in helm list)
```

`values.yaml` (the defaults):

```yaml
replicaCount: 2
image:
  repository: nginx
  tag: "1.27-alpine"           # quoted: keep it a string
service:
  type: ClusterIP
  port: 80
message: "Welcome to Ravi's shop"
env:
  SHOP_CITY: Chennai
```

`helm create shop` writes a bigger starter chart (Deployment, Service,
Ingress, HPA, ServiceAccount, a test pod and a `NOTES.txt`). It uses the nginx
image with the tag taken from `appVersion` (`1.16.0` by default), so in an
offline lab you would set `image.tag` to `1.27-alpine` before installing. In
this lesson we use a smaller hand-written chart so every line is visible.

### 3. Go templates: the blank-filling language

Everything between `{{` and `}}` is a template action. The dot `.` is the
data Helm passes in:

| You write | You get |
|---|---|
| `{{ .Values.replicaCount }}` | a value from values.yaml / `-f` / `--set` |
| `{{ .Release.Name }}` | the release name you typed (`shop`) |
| `{{ .Release.Namespace }}` | the namespace of the release |
| `{{ .Chart.Name }}`, `{{ .Chart.Version }}` | fields of Chart.yaml |
| `{{ .Values.message \| quote }}` | the value in double quotes (a pipeline) |
| `{{- ... }}` / `{{ ... -}}` | trim the whitespace and newline before / after |

The Deployment template, line by line (the important parts):

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}                       # 1
  labels:
    {{- include "shop.labels" . | nindent 4 }}    # 2
spec:
  replicas: {{ .Values.replicaCount }}            # 3
  selector:
    matchLabels:
      {{- include "shop.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "shop.selectorLabels" . | nindent 8 }}
      annotations:                                # 4
        checksum/page: {{ include (print $.Template.BasePath "/configmap.yaml") . | sha256sum }}
    spec:
      containers:
        - name: nginx
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          ports:
            - name: http
              containerPort: 80
          {{- if .Values.env }}                   # 5
          env:
            {{- range $key, $value := .Values.env }}
            - name: {{ $key }}
              value: {{ $value | quote }}
            {{- end }}
          {{- end }}
```

1. Objects are named after the release, so two releases of one chart
   (`shop` and `shop-staging`) never collide.
2. `define` in `_helpers.tpl` creates a named snippet; `include` pastes it,
   and `nindent 4` adds a newline and indents it 4 spaces. One place for the
   labels means no typo can make the selector differ from the pod labels.
3. A plain value.
4. A **checksum annotation**: the hash of the rendered ConfigMap. When the
   page changes, the hash changes, the pod template changes, and the
   Deployment rolls new pods. Without it, a ConfigMap change alone would not
   restart anything.
5. `if` prints the block only when `env` is set; `range` loops over a map
   (keys come out sorted).

### 4. Render before you install: lint and template

1. `helm lint ./shop` checks syntax and structure:

   ```
   $ helm lint /lab/shop
   ==> Linting /lab/shop
   [INFO] Chart.yaml: icon is recommended

   1 chart(s) linted, 0 chart(s) failed
   ```

   With a broken brace it fails and names the line:

   ```
   [ERROR] templates/: parse error at (shop/templates/deployment.yaml:8): unexpected "}" in operand
   Error: 1 chart(s) linted, 1 chart(s) failed
   ```

2. `helm template shop ./shop` renders locally and prints plain YAML. Nothing
   is sent to the cluster. Use `--show-only templates/deployment.yaml` to see
   one file. This is how you **review** what a chart will do.
3. Values precedence, real output:

   ```
   $ helm template shop ./shop -f /tmp/v.yaml --set replicaCount=6 \
       --show-only templates/deployment.yaml | grep replicas
     replicas: 6                     # v.yaml said 4, --set wins
   $ helm template shop ./shop --set env.SHOP_ENV=staging \
       --show-only templates/deployment.yaml | grep -A5 'env:'
             env:
               - name: SHOP_CITY
                 value: "Chennai"
               - name: SHOP_ENV
                 value: "staging"
   ```

   Rule: `values.yaml` < `-f a.yaml` < `-f b.yaml` < `--set`. Use files for
   anything you want reviewed in git; use `--set` for one-off values such as
   the image tag a CI build just produced.

### 5. Install, upgrade, history (real lab run)

1. Install and wait until the pods are Ready:

   ```
   $ helm install shop /lab/shop --wait --timeout 120s
   NAME: shop
   NAMESPACE: default
   STATUS: deployed
   REVISION: 1
   $ helm list
   NAME  NAMESPACE  REVISION  STATUS    CHART       APP VERSION
   shop  default    1         deployed  shop-0.1.0  1.27-alpine
   $ kubectl get secrets
   NAME                         TYPE                 DATA   AGE
   sh.helm.release.v1.shop.v1   helm.sh/release.v1   1      3s
   ```

   That Secret is the release record: the chart, the values and the rendered
   manifest of revision 1, compressed. It lives in the release's namespace.
2. Upgrade with new values. Helm renders again and patches only what changed:

   ```
   $ helm upgrade shop /lab/shop --set replicaCount=3 --set image.tag=1.28-alpine --wait
   Release "shop" has been upgraded. Happy Helming!
   $ helm history shop
   REVISION  STATUS      CHART       APP VERSION  DESCRIPTION
   1         superseded  shop-0.1.0  1.27-alpine  Install complete
   2         deployed    shop-0.1.0  1.27-alpine  Upgrade complete
   $ helm get values shop
   USER-SUPPLIED VALUES:
   image:
     tag: 1.28-alpine
   replicaCount: 3
   ```

   Note `APP VERSION` still says 1.27-alpine: it comes from Chart.yaml, not
   from the image you set. `helm get manifest shop` prints exactly what was
   applied.
3. Important: values given with `--set` are **not remembered** by the next
   plain `helm upgrade`. A new upgrade without `--set` goes back to the
   chart defaults (unless you add `--reuse-values`). Keep values in files.

### 6. Rollback adds a revision

```
$ helm rollback shop 1 --wait
Rollback was a success! Happy Helming!
$ helm history shop
REVISION  STATUS      DESCRIPTION
1         superseded  Install complete
2         superseded  Upgrade complete
3         deployed    Rollback to 1
$ kubectl get deploy shop -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image}'
2 nginx:1.27-alpine
```

Rollback takes the stored manifest of revision 1 and applies it as revision 3.
History is never rewritten, so you can always see what happened. Helm keeps
the last 10 revisions by default (`--history-max`).

### 7. Helm in CI: `upgrade --install` and `--atomic`

A pipeline does not know if this is the first deploy. One command covers both:

```
helm upgrade --install shop ./shop -f values-prod.yaml \
  --set image.tag=$GIT_SHA --atomic --timeout 5m
```

`--install` installs when the release is missing. `--atomic` waits for
readiness and, if the timeout passes, **rolls back by itself** and exits
non-zero so the pipeline fails. Real run with a missing image tag:

```
$ helm upgrade --install shop ./shop -f values-prod.yaml --set image.tag=9.9-missing --atomic --timeout 30s
Error: UPGRADE FAILED: release shop failed, and has been rolled back due to atomic being set: context deadline exceeded
$ helm history shop
4  failed      Upgrade "shop" failed: context deadline exceeded
5  deployed    Rollback to 3
```

(In Helm 4 the flag is called `--rollback-on-failure`; Helm 3.19 in the lab
uses `--atomic`.)

### 8. Kustomize, the alternative

Kustomize (built into `kubectl apply -k`) uses **no templates**. You keep a
complete, valid base YAML and write small **overlays** per environment that
patch it (`replicas: 3` for prod, a different image tag). Pros: plain YAML,
nothing to learn about Go templates. Cons: no release history, no rollback
command, no packaging for others. Rule of thumb: Helm to **package and share**
an app (and to install third-party software), Kustomize for small
per-environment differences in your own repo. Many teams use both.

## Do it
Open the lab. Ravi's half-finished chart is in /lab/shop: finish the
templates, lint and render it, install release `shop` with 2 replicas, upgrade
it to 3 replicas and nginx 1.28 with `--set`, read the history, roll back to
revision 1, find the release Secrets, and finish with the CI-style
`helm upgrade --install -f values-prod.yaml --atomic`.

## Check yourself
Take the quiz: chart vs release vs revision, values precedence, what
`helm template` sends to the cluster (nothing), what rollback does to history,
where Helm stores its state, and Helm vs Kustomize.

## Interview angle
Expect "what is Helm and why use it?", "chart vs release?", "how do you roll
back a bad release?" and "how do you deploy with Helm from CI?". Strong answers
mention: values precedence (`--set` beats `-f` beats values.yaml), rendering
with `helm template` to review changes, `upgrade --install --atomic` in
pipelines, release history stored as Secrets in the namespace (so RBAC on
Secrets matters), and that hand edits with kubectl are overwritten on the next
upgrade. In an AI-pair round, check AI-written charts for unquoted values,
selectors built from values that can change, and missing checksum annotations.
