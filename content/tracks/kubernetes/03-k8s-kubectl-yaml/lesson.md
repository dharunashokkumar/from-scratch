---
id: k8s-kubectl-yaml
title: "kubectl and Kubernetes YAML"
track: kubernetes
level: 0
minutes: 45
prerequisites: [k8s-cluster-architecture]
skills: [kubectl, kubeconfig, k8s-yaml, kubectl-apply, labels-selectors, jsonpath, kubectl-explain, kubectl-diff]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every single thing you do with Kubernetes goes through **kubectl** and a
**YAML manifest**. In a job you will read other people's YAML, generate your
own, pull one exact value out of a cluster for a script, find the 3 pods
behind a broken Service by their labels, and preview a change before it hits
production. In interviews you will be asked to write a manifest in a plain
editor, and to explain `apply` vs `create`. People who are fast with kubectl
debug in minutes; people who are not drown in output. This lesson gives you the
grammar of kubectl and the shape of every manifest, and in the lab you practise
each habit on Ravi's `shop`.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The cluster is a **big school office** full of
filing cabinets. **kubectl** is the **request form** you hand to the office
clerk (the API server). Every form has the same boxes: **what to do** (verb:
get, apply, delete), **which kind of file** (resource: pods, deployments),
**which drawer** (namespace), **which files by their sticky tags** (labels),
and **how you want the answer printed** (output format). Your **ID card**
(kubeconfig) says which school you are in and who you are. A **YAML manifest**
is a filled-in **order sheet**: the top says which form type it is
(apiVersion, kind), then the name tag (metadata), then **what you want**
(spec). When the office sends the sheet back, it has an extra part at the bottom
written by the office: **what is actually true right now** (status).

- kubectl = the request form (a command-line client for the API server)
- verb = what to do: get, describe, apply, create, delete, logs, exec, explain, diff
- resource = which kind of file: pods (po), deployments (deploy), services (svc)
- -n namespace = which drawer to look in (default if you say nothing)
- label = a sticky tag on a file (app=shop, tier=frontend)
- -l selector = "give me only the files with these tags"
- -o = how to print the answer: wide, yaml, json, name, jsonpath, custom-columns
- kubeconfig = your ID card: cluster address + your credentials (+ default drawer)
- context = one saved combination of cluster + user + namespace on the ID card
- manifest = the order sheet (YAML file)
- spec = what you WANT (you write it)
- status = what IS (the cluster writes it; never put it in your files)
- apply = "make the cabinet match my sheet" (create if missing, update if present)
- dry-run = fill in the sheet and show it to me, but do not hand it in

The verbs you will type every day, and what they do to the cluster:

```
verb                     changes cluster?  if object exists        if it does not
-----------------------  ----------------  ----------------------  ------------------
kubectl get              no                prints it               NotFound error
kubectl describe         no                prints it + EVENTS      NotFound error
kubectl explain          no (reads docs)   -                       -
kubectl diff -f f.yaml   no                shows what apply would  shows it as new
                                           change (exit 1 if any)
kubectl apply -f f.yaml  yes               updates ONLY the fields creates it
                                           your file manages
kubectl create -f f.yaml yes               AlreadyExists error     creates it
kubectl replace -f f     yes               swaps the WHOLE object  NotFound error
                                           (hand-added labels go)
kubectl delete -f f      yes               deletes it              NotFound error
... --dry-run=client     no                kubectl only prints the object it would send
```

🎬 **What kubectl does, step by step.** Ravi generates, edits, labels,
queries and updates his `shop` Deployment. Output is from a real run.

```
command                                         state after it
----------------------------------------------  ----------------------------------------------
kubectl create deployment shop ... --replicas=3 file shop.yaml written (Deployment, 3 replicas,
  --dry-run=client -o yaml > shop.yaml            nginx:1.27-alpine). Cluster: NOTHING created
edit shop.yaml: tier: frontend, port 80         file changed. Cluster: still nothing
kubectl apply -f shop.yaml                      etcd: Deployment shop, generation 1
                                                "deployment.apps/shop created"
controllers + scheduler + kubelet               3 pods Running: shop-76b767f65d-8dtrk/kkjm8/qfgv5
                                                each labelled app=shop, tier=frontend
kubectl create -f shop.yaml                     Error (AlreadyExists): nothing changed
kubectl label deployment shop owner=ravi        Deployment labels: app=shop, owner=ravi
kubectl get pods -l app=shop,tier=frontend      selector loop, pod by pod:
                                                  8dtrk: app=shop? yes, tier=frontend? yes -> keep
                                                  kkjm8: yes, yes -> keep
                                                  qfgv5: yes, yes -> keep
                                                  notes-...: app=shop? no -> skip
                                                  no pods left -> prints 3 names
kubectl get pods -o jsonpath='{range .items[*]}  range loop over the list:
  {.metadata.name} {.status.podIP}{"\n"}{end}'    item 1 -> "shop-76b767f65d-8dtrk 10.42.0.25"
                                                  item 2 -> "shop-76b767f65d-kkjm8 10.42.0.26"
                                                  item 3 -> "shop-76b767f65d-qfgv5 10.42.0.27"
                                                  no item 4 -> {end}, loop stops
sed image -> nginx:1.28-alpine in shop.yaml     file changed. Cluster: still 1.27
kubectl diff -f shop.yaml                       prints - image: nginx:1.27-alpine
                                                       + image: nginx:1.28-alpine
                                                exit code 1 (= "there are differences")
kubectl apply -f shop.yaml                      "configured"; generation 2; rolling update to 1.28
                                                labels still app=shop, owner=ravi (apply keeps
                                                fields it does not manage)
kubectl replace -f shop.yaml                    "replaced"; generation 3; labels now ONLY app=shop
                                                owner=ravi is GONE (not in the file)
kubectl apply -f shop.yaml                      Warning: missing last-applied-configuration
                                                annotation (replace dropped it) -> patched;
                                                "configured"
kubectl apply -f shop.yaml (again)              "unchanged" -> nothing to do, the loop is idle
```

What if you indent `image:` one space deeper than `name:` in a container
item? kubectl stops before it reaches the cluster with `error converting YAML
to JSON: yaml: line 8: mapping values are not allowed in this context`, because
in YAML the spaces at the start of a line ARE the structure.

## Learn

### 1. The grammar of a kubectl command

```
kubectl  VERB     RESOURCE[/NAME]   [-n NAMESPACE]  [-l SELECTOR]  [-o FORMAT]
kubectl  get      pods              -n default      -l app=shop    -o wide
kubectl  describe deployment/shop
kubectl  logs     shop-76b767f65d-8dtrk
kubectl  delete   pod NAME
```

1. **Verb**: what to do (`get`, `describe`, `apply`, `delete`, `logs`,
   `exec`, `explain`, `diff`, `label`, `rollout`).
2. **Resource**: plural, singular or short name all work: `pods`, `pod`,
   `po`; `deployments`, `deploy`; `services`, `svc`; `configmaps`, `cm`.
   `kubectl api-resources` lists them all with their short names. A name
   narrows it to one object: `pod shop` or `pod/shop`.
3. **`-n NAMESPACE`**: which namespace. Without it, the context's default
   (usually `default`). `-A` means all namespaces.
4. **`-l SELECTOR`**: filter by labels (section 5).
5. **`-o FORMAT`**: `wide` (extra columns: IP, node), `yaml` / `json` (the
   whole object), `name` (`pod/shop-...`, good for scripts), `jsonpath` and
   `custom-columns` (exact fields).

### 2. kubeconfig and contexts: which cluster am I talking to?

kubectl finds the cluster in a **kubeconfig** file: `$KUBECONFIG` if set,
else `~/.kube/config`. In the lab:

```
$ echo $KUBECONFIG
/etc/rancher/k3s/k3s.yaml
$ kubectl config get-contexts
CURRENT   NAME      CLUSTER   AUTHINFO   NAMESPACE
*         default   default   default
$ kubectl config view --minify
apiVersion: v1
clusters:
- cluster:
    certificate-authority-data: DATA+OMITTED
    server: https://127.0.0.1:6443
  name: default
contexts:
- context:
    cluster: default
    user: default
  name: default
current-context: default
kind: Config
preferences: {}
users:
- name: default
  user:
    client-certificate-data: DATA+OMITTED
    client-key-data: DATA+OMITTED
```

1. **clusters**: where the API server is (`https://127.0.0.1:6443`) and the
   CA certificate to trust it.
2. **users**: your credentials (here a client certificate; in clouds often a
   token or an exec plugin like `aws eks get-token`).
3. **contexts**: named pairs of cluster + user (+ optional namespace).
   `kubectl config use-context prod` switches. At work you will have dev,
   staging and prod contexts in one file, so **always check
   `kubectl config current-context` before a delete**.

The kubeconfig holds keys to the cluster: treat it like a password file.

### 3. The four parts of every manifest

```yaml
apiVersion: apps/v1        # API group "apps", version v1. Core types (Pod, Service) use just "v1"
kind: Deployment           # the type of object
metadata:                  # who it is
  name: shop
  labels:
    app: shop
spec:                      # what you want
  replicas: 3
  selector:
    matchLabels:
      app: shop
  template:
    metadata:
      labels:
        app: shop
        tier: frontend
    spec:
      containers:
      - image: nginx:1.27-alpine
        name: nginx
        ports:
        - containerPort: 80
```

A fifth part, `status`, appears when you read an object back
(`kubectl get deploy shop -o yaml`). The cluster writes it; you never do.

YAML rules that bite beginners:

1. **Indentation is structure.** Use spaces only (never tabs), and keep
   siblings exactly aligned. Two spaces per level is the convention.
2. `key: value` is a map entry; `- ` starts a **list item**. `containers:` is
   a list, so each container starts with `- `, and its keys line up after the
   dash.
3. Strings rarely need quotes, but values that look like other types do:
   `"80"` vs `80`, `"true"`, `"1.20"` (unquoted, `1.20` becomes the number
   1.2), and anything with `: ` or a leading `*`.
4. `---` separates several objects in one file.

Two real errors and what they mean:

```
$ kubectl apply -f bad.yaml        # image: indented one space too far
error: error parsing bad.yaml: error converting YAML to JSON: yaml: line 8: mapping values are not allowed in this context
$ kubectl apply -f bad2.yaml       # "imagee:" typo
Error from server (BadRequest): error when creating "bad2.yaml": Pod in version "v1" cannot be handled as a Pod: strict decoding error: unknown field "spec.containers[0].imagee"
```

The first is a **YAML** error (kubectl could not even read the file); the
second is a **schema** error (valid YAML, but the API server does not know the
field).

### 4. Do not write YAML from memory: generate it and look it up

1. **Generate** a starting manifest with `--dry-run=client -o yaml`. Nothing
   reaches the cluster:

   ```
   $ kubectl create deployment shop --image=nginx:1.27-alpine --replicas=3 --dry-run=client -o yaml
   apiVersion: apps/v1
   kind: Deployment
   metadata:
     creationTimestamp: null
     labels:
       app: shop
     name: shop
   spec:
     replicas: 3
     selector:
       matchLabels:
         app: shop
     strategy: {}
     template:
       metadata:
         creationTimestamp: null
         labels:
           app: shop
       spec:
         containers:
         - image: nginx:1.27-alpine
           name: nginx
           resources: {}
   status: {}
   ```

   Delete the noise (`creationTimestamp: null`, `strategy: {}`,
   `resources: {}`, `status: {}`) and add what you need. The same trick works
   for `kubectl run` (pods), `kubectl create service`, `configmap`, `secret`,
   `job`.
2. **Look up** any field with `kubectl explain`, offline, for your exact
   cluster version:

   ```
   $ kubectl explain deployment.spec.replicas
   GROUP:      apps
   KIND:       Deployment
   VERSION:    v1

   FIELD: replicas <integer>

   DESCRIPTION:
       Number of desired pods. This is a pointer to distinguish between explicit
       zero and not specified. Defaults to 1.
   ```

   `kubectl explain deployment.spec.template.spec.containers.ports` shows that
   `containerPort <integer> -required-` lives inside each port item. Add
   `--recursive` to see the whole tree of field names.

### 5. Labels and selectors

A **label** is a `key=value` tag on any object. Kubernetes itself finds things
by labels: a Deployment finds its pods with `selector.matchLabels`, a Service
finds its pods the same way (lesson 07).

```
$ kubectl get pods --show-labels
NAME                     READY   STATUS        RESTARTS   AGE     LABELS
notes-656487c64c-gch25   1/1     Terminating   0          3m28s   app=notes,pod-template-hash=656487c64c
shop-76b767f65d-8dtrk    1/1     Running       0          1s      app=shop,pod-template-hash=76b767f65d,tier=frontend
shop-76b767f65d-kkjm8    1/1     Running       0          1s      app=shop,pod-template-hash=76b767f65d,tier=frontend
shop-76b767f65d-qfgv5    1/1     Running       0          1s      app=shop,pod-template-hash=76b767f65d,tier=frontend
$ kubectl label deployment shop owner=ravi
deployment.apps/shop labeled
$ kubectl get pods -l app=shop,tier=frontend -o name
pod/shop-76b767f65d-8dtrk
pod/shop-76b767f65d-kkjm8
pod/shop-76b767f65d-qfgv5
```

Selector forms: `app=shop` (equals), `app!=shop` (not equals),
`app=shop,tier=frontend` (comma = AND), `'tier in (frontend,backend)'`,
`'!canary'` (label absent). `kubectl label ... key-` removes a label,
`--overwrite` changes one. `pod-template-hash` was added by the Deployment
to tell its ReplicaSets apart.

### 6. Exact values: jsonpath and custom-columns

```
$ kubectl get pods -l app=shop -o jsonpath='{range .items[*]}{.metadata.name} {.status.podIP}{"\n"}{end}'
shop-76b767f65d-8dtrk 10.42.0.25
shop-76b767f65d-kkjm8 10.42.0.26
shop-76b767f65d-qfgv5 10.42.0.27
$ kubectl get deploy shop -o jsonpath='{.spec.template.spec.containers[0].image}'
nginx:1.27-alpine
$ kubectl get pods -l app=shop -o custom-columns=NAME:.metadata.name,IP:.status.podIP,NODE:.spec.nodeName
NAME                    IP           NODE
shop-76b767f65d-8dtrk   10.42.0.25   lab
shop-76b767f65d-kkjm8   10.42.0.26   lab
shop-76b767f65d-qfgv5   10.42.0.27   lab
```

Read a jsonpath like a file path through the YAML: `.spec.template.spec.
containers[0].image`. A list of objects comes back as `.items`; `{range
.items[*]}...{end}` loops over it. Find the path by looking at `-o yaml`
first. Filters work too: `{.spec.containers[?(@.name=="web")].image}`.

### 7. apply vs create vs replace, and diff first

1. `kubectl create -f` creates and fails if the object exists:
   `Error from server (AlreadyExists): ... deployments.apps "shop" already exists`.
2. `kubectl apply -f` creates or updates. It remembers what your file set (in
   the `kubectl.kubernetes.io/last-applied-configuration` annotation) and
   changes only those fields, so changes made by others (a label added by
   hand, replicas set by an autoscaler) survive. Use it for everything you
   keep in git.
3. `kubectl replace -f` throws the old object away and stores your file as the
   whole truth. In the real run, the hand-added `owner=ravi` label survived
   `apply` but disappeared after `replace`:

   ```
   $ kubectl get deploy shop --show-labels       # after apply
   NAME   READY   UP-TO-DATE   AVAILABLE   AGE   LABELS
   shop   3/3     3            3           10s   app=shop,owner=ravi
   $ kubectl replace -f shop.yaml
   deployment.apps/shop replaced
   $ kubectl get deploy shop --show-labels
   NAME   READY   UP-TO-DATE   AVAILABLE   AGE   LABELS
   shop   3/3     3            3           10s   app=shop
   ```

4. `kubectl diff -f` shows what `apply` would change, as a unified diff, and
   exits 1 when there is a difference (0 when none):

   ```
   $ kubectl diff -f shop.yaml
   ...
   -  generation: 1
   +  generation: 2
   ...
          containers:
   -      - image: nginx:1.27-alpine
   +      - image: nginx:1.28-alpine
            imagePullPolicy: IfNotPresent
   ```

   Make `diff` a habit before every apply to a shared cluster.
5. Mixing them has a cost: after `replace`, the object has lost apply's
   memory annotation, so the next `kubectl apply` prints `Warning: resource
   deployments/shop is missing the kubectl.kubernetes.io/last-applied-configuration
   annotation ... The missing annotation will be patched automatically.` Pick
   `apply` for everything and stay with it.

### 8. Reading what is there: get, describe, logs, events

| Command | Shows | Use it for |
|---|---|---|
| `kubectl get pods` | one line per object, current status | "what is running?" |
| `kubectl get pod X -o yaml` | the full object: spec + status | exact fields, paths for jsonpath |
| `kubectl describe pod X` | human summary + **events** at the bottom | "why is it stuck?" |
| `kubectl logs X [-c C] [--previous]` | the container's stdout/stderr | "what did the app say?" |
| `kubectl get events --sort-by=.lastTimestamp` | recent events in the namespace | "what happened lately?" |

Events are kept only for a while (about an hour by default), so read them
early when something breaks.

## Do it
Open the lab. You will generate Ravi's `shop` manifest with dry-run, look up a
field with `explain`, fix the YAML by hand and apply it, add a label to a live
object and select pods by labels, pull names and IPs out with jsonpath, and
preview an image change with `kubectl diff` before applying it.

## Check yourself
Take the quiz: the parts of a command and a manifest, spec vs status, apply vs
create vs replace, selectors, jsonpath and YAML indentation errors.

## Interview angle
You will be asked to write a Deployment manifest without help, so know the
skeleton by heart and know how to generate it with `--dry-run=client -o yaml`
when you may use a terminal. Expect "difference between apply and create?"
(declarative, idempotent, three-way merge vs imperative create-only), "how do
you find which cluster kubectl talks to?" (`kubectl config current-context`)
and "how do you get one field for a script?" (jsonpath). Mention `kubectl
diff` before applying to production: it signals you have been on call.
