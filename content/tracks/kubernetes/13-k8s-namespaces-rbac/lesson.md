---
id: k8s-namespaces-rbac
title: "Namespaces, ServiceAccounts and RBAC"
track: kubernetes
level: 2
minutes: 50
prerequisites: [k8s-kubectl-yaml]
skills: [k8s-namespaces, k8s-serviceaccounts, k8s-rbac, k8s-auth-can-i, k8s-least-privilege]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
One cluster usually runs many teams and many apps. Ravi's `shop` team and
Anu's `notes` team should not trip over each other's objects, and the CI
pipeline that deploys `shop` should be able to change `shop` and nothing else.
Kubernetes gives you **namespaces** to split the cluster into named rooms and
**RBAC** (role-based access control) to say who may do what in which room.
Real incidents start with a CI token that was given `cluster-admin` "to make
it work" and then leaked. Interviews ask you to design least-privilege access
for a pipeline, read a Role, and prove access with `kubectl auth can-i`.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The cluster is an **office building**. Each team
gets its own **floor** (namespace) with its own name plates, so two floors may
both have a room called `shop`. Every person or robot that walks in carries an
**ID badge** (a user or a ServiceAccount). The **security desk** (the API
server) checks every request: "who are you?" (authentication), then "is
there a rule that lets this badge do this here?" (authorization, RBAC). The
rules are written on **key cards**: a card that opens certain doors for
certain actions (a Role). A card is useless until someone **hands it to a
badge** (a RoleBinding). Floors are not locked from each other by default:
anyone can still walk to another floor's room if they know its full address
(network and DNS work across namespaces). Only the security desk stops
people from **changing** things.

- namespace = a floor of the building (a scope for names, quotas and RBAC)
- `shop.team-shop` = full room address "room shop on floor team-shop" (DNS name of a Service)
- user = a human's badge (from a certificate or the cloud's login, not stored in Kubernetes)
- ServiceAccount = a robot's badge that lives on one floor (identity for pods and CI)
- token = the badge's chip (a signed JWT the robot shows the API server)
- Role = a key card for ONE floor (allowed verbs on resources in one namespace)
- ClusterRole = a key card design for the WHOLE building (cluster-wide, or reused per floor)
- RoleBinding = handing a card to badges, valid on ONE floor
- ClusterRoleBinding = handing a card to badges, valid on EVERY floor
- verbs = actions (get, list, watch, create, update, patch, delete)
- `kubectl auth can-i` = asking the security desk "would this badge be let through?"
- cluster-admin = the master key (every verb on every resource everywhere)

The four RBAC objects and their reach:

```
object               where it lives      what it grants
-------------------  ------------------  --------------------------------------------------
Role                 one namespace       rules for resources in that namespace only
ClusterRole          cluster (no ns)     rules that can apply anywhere, incl. nodes, namespaces
RoleBinding          one namespace       gives a Role OR a ClusterRole, but only in its namespace
ClusterRoleBinding   cluster (no ns)     gives a ClusterRole in EVERY namespace + cluster objects

RoleBinding -> ClusterRole "view"  = read-only on ONE floor   (common, good)
ClusterRoleBinding -> "view"       = read-only on ALL floors
ClusterRoleBinding -> cluster-admin = master key everywhere   (dangerous for robots)
no binding at all                  = denied (RBAC is deny by default, rules only ADD)
```

🎬 **What the API server does with the CI robot's request, step by step.**
ServiceAccount `ci-deployer` in `team-shop` has a Role `deployment-manager`
(apps/deployments: get list watch create update patch delete) bound by a
RoleBinding in `team-shop` only.

```
request                                          what the API server decides
-----------------------------------------------  ------------------------------------------------
kubectl -n team-shop create token ci-deployer    token = signed JWT, sub=system:serviceaccount:
                                                 team-shop:ci-deployer, expires in 1 h
CI: patch deployment shop in team-shop           1. authn: token signature valid -> user is
                                                    system:serviceaccount:team-shop:ci-deployer
                                                 2. authz: look at every binding for this user
                                                    round 1: RoleBinding ci-deployer-manages-...
                                                    in team-shop -> Role deployment-manager ->
                                                    apps/deployments + patch -> MATCH, stop
                                                 3. ALLOWED -> deployment.apps/shop patched
CI: list deployments in team-notes               round 1: RoleBinding is in team-shop, request is
                                                 in team-notes -> no match
                                                 round 2: no more bindings -> DENIED (403)
                                                 "cannot list resource deployments ... team-notes"
CI: list secrets in team-shop                    round 1: Role covers deployments, not secrets
                                                 round 2: nothing else -> DENIED (403)
CI: scale deployment shop (kubectl scale)        asks for subresource deployments/scale
                                                 round 1: rule says "deployments", not
                                                 "deployments/scale" -> no match -> DENIED
pod probe in team-notes: wget shop.team-shop     no API server involved: DNS + network
                                                 -> nginx page comes back (floors are not walls)
```

What if the CI robot is given `cluster-admin` with a ClusterRoleBinding "to
make it work"? Every request in the trace above becomes ALLOWED, including
reading every Secret in `kube-system`, and anyone who steals that one token
owns the whole cluster.

## Learn

### 1. Namespaces: names, scope, DNS

1. A **namespace** is a name prefix for objects. Two Deployments called `shop`
   can exist in `team-shop` and `team-notes`. A fresh cluster has `default`,
   `kube-system` (cluster components), `kube-public` and `kube-node-lease`.
2. Most objects are **namespaced** (pods, Deployments, Services, ConfigMaps,
   Secrets, Roles, ServiceAccounts). Some are **cluster-scoped** (nodes,
   namespaces, PersistentVolumes, ClusterRoles). `kubectl api-resources
   --namespaced=false` lists them.
3. `kubectl -n team-shop ...` (or `--namespace`) picks the namespace; without
   it you are in `default`. Set a default for your shell with
   `kubectl config set-context --current --namespace=team-shop`.
4. Namespaces give **scope** for names, ResourceQuotas and RBAC. They are
   **not** a network or security wall by themselves. A Service named `shop` in
   `team-shop` is reachable from any pod as `shop.team-shop` (full name
   `shop.team-shop.svc.cluster.local`). Real output from a busybox pod in
   `team-notes`:

   ```
   $ kubectl -n team-notes exec probe -- wget -qO- -T 3 http://shop
   wget: bad address 'shop'
   $ kubectl -n team-notes exec probe -- wget -qO- -T 3 http://shop.team-shop | grep -o '<title>.*</title>'
   <title>Welcome to nginx!</title>
   $ kubectl -n team-notes exec probe -- cat /etc/resolv.conf
   search team-notes.svc.cluster.local svc.cluster.local cluster.local
   nameserver 10.43.0.10
   options ndots:5
   ```

   The short name `shop` only searches the pod's **own** namespace first,
   which is why it fails from `team-notes`. To block traffic between
   namespaces you need NetworkPolicies (a later topic).

### 2. Who is asking: users and ServiceAccounts

1. **Users** (humans) are not Kubernetes objects. The API server trusts an
   outside source: a client certificate (your kubeconfig in this lab), or the
   cloud's login (EKS IAM, GKE Google accounts, OIDC).
2. A **ServiceAccount** is a Kubernetes object, an identity for programs. Its
   full user name is `system:serviceaccount:<namespace>:<name>`.
3. Every namespace gets a ServiceAccount named `default`, and every pod that
   does not say otherwise runs as it. The kubelet mounts a short-lived token
   for it into the pod:

   ```
   $ kubectl -n team-notes exec probe -- ls /var/run/secrets/kubernetes.io/serviceaccount/
   ca.crt
   namespace
   token
   ```

   The `default` ServiceAccount has no permissions beyond basic discovery, so
   this token is harmless until someone binds a Role to it. If a pod never
   talks to the API, set `automountServiceAccountToken: false` in its spec.
4. Get a token for CI: `kubectl -n team-shop create token ci-deployer
   --duration=10m`. It prints a JWT that expires. Long-lived token Secrets are
   the old way; avoid them.

### 3. RBAC: rules, Roles and bindings

A **rule** = API groups + resources + verbs. The core group is `""` (pods,
services, secrets, configmaps); Deployments live in `apps`.

1. Write `/lab/ci-deployer.yaml` for Ravi's CI pipeline:

   ```yaml
   apiVersion: v1
   kind: ServiceAccount
   metadata:
     name: ci-deployer
     namespace: team-shop
   ---
   apiVersion: rbac.authorization.k8s.io/v1
   kind: Role
   metadata:
     name: deployment-manager
     namespace: team-shop
   rules:
   - apiGroups: ["apps"]
     resources: ["deployments"]
     verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
   ---
   apiVersion: rbac.authorization.k8s.io/v1
   kind: RoleBinding
   metadata:
     name: ci-deployer-manages-deployments
     namespace: team-shop
   subjects:
   - kind: ServiceAccount
     name: ci-deployer
     namespace: team-shop
   roleRef:
     kind: Role
     name: deployment-manager
     apiGroup: rbac.authorization.k8s.io
   ```

2. Apply it: `kubectl apply -f /lab/ci-deployer.yaml`.
3. Read the binding back:

   ```
   $ kubectl describe rolebinding ci-deployer-manages-deployments -n team-shop
   Role:
     Kind:  Role
     Name:  deployment-manager
   Subjects:
     Kind            Name         Namespace
     ----            ----         ---------
     ServiceAccount  ci-deployer  team-shop
   ```

Rules only **add** permissions; there is no "deny" rule. Anything not
granted is refused. `roleRef` cannot be changed after creation: delete and
recreate the binding instead.

### 4. Prove it with `kubectl auth can-i`

`--as` makes the API server evaluate the request as another identity
(impersonation; your admin user is allowed to do that). The answer is
printed, and the exit code is 0 for yes and 1 for no, so scripts can use it.

```
$ SA=system:serviceaccount:team-shop:ci-deployer
$ kubectl auth can-i create deployments -n team-shop --as=$SA
yes
$ kubectl auth can-i create deployments -n team-notes --as=$SA
no
$ kubectl auth can-i get secrets -n team-shop --as=$SA
no
$ kubectl auth can-i delete pods -n team-shop --as=$SA
no
```

`kubectl auth can-i --list -n team-shop --as=$SA` prints everything it may do
(here: `deployments.apps [get list watch create update patch delete]` plus
the discovery URLs every identity gets).

Doing a real call as the ServiceAccount returns the same 403:

```
$ kubectl get deploy -n team-notes --as=$SA
Error from server (Forbidden): deployments.apps is forbidden: User "system:serviceaccount:team-shop:ci-deployer" cannot list resource "deployments" in API group "apps" in the namespace "team-notes"
```

Read a 403 like a sentence: WHO cannot VERB resource WHAT in API group GROUP
in namespace WHERE. It tells you exactly which rule is missing.

### 5. Subresources: the scale trap

`kubectl scale` does not patch the Deployment; it patches the **subresource**
`deployments/scale`. Our Role names only `deployments`, so (real output; calling with the
robot's own token gives the same 403):

```
$ kubectl -n team-shop scale deploy/shop --replicas=2 --as=$SA
Error from server (Forbidden): deployments.apps "shop" is forbidden: User "system:serviceaccount:team-shop:ci-deployer" cannot patch resource "deployments/scale" in API group "apps" in the namespace "team-shop"
$ kubectl -n team-shop patch deploy shop -p '{"spec":{"replicas":2}}' --as=$SA
deployment.apps/shop patched
```

Fix: add `"deployments/scale"` to `resources`. Check it with
`kubectl auth can-i patch deployments --subresource=scale -n team-shop --as=$SA`.
Careful: `can-i patch deployments/scale` (with a slash) means "the
deployment NAMED scale" and answers yes, which is misleading. Other common
subresources: `pods/log`, `pods/exec`, `pods/portforward`.

### 6. Reusing ClusterRoles: read-only for one namespace

Kubernetes ships four user-facing ClusterRoles: `view` (read most things,
**not** Secrets), `edit` (change most things, no RBAC), `admin` (everything
in a namespace incl. RBAC) and `cluster-admin` (everything everywhere).

A **RoleBinding** may point at a ClusterRole. The rules then apply only in
the binding's namespace. Anu's teammate gets read-only access to `team-notes`:

```
$ kubectl -n team-notes create serviceaccount viewer
$ kubectl -n team-notes create rolebinding viewer-view --clusterrole=view --serviceaccount=team-notes:viewer
$ V=system:serviceaccount:team-notes:viewer
list pods -n team-notes              yes
watch deployments -n team-notes      yes
delete pods -n team-notes            no
get secrets -n team-notes            no
list pods -n team-shop               no
```

(The last block is `kubectl auth can-i <verb> <resource> -n <ns> --as=$V` for
each line.) The same ClusterRole through a **ClusterRoleBinding** would give
read access to every namespace.

### 7. Why cluster-admin for CI is dangerous

1. A ClusterRoleBinding to `cluster-admin` means `can-i '*' '*'` is yes
   everywhere, including reading Secrets in `kube-system`, deleting
   namespaces and creating new RoleBindings (so it can give itself or others
   anything).
2. CI tokens live in CI settings, logs and runners that many people touch.
   One leak = the whole cluster.
3. Find such bindings: `kubectl get clusterrolebindings -o wide | grep cluster-admin`.
   In k3s you will also see `helm-kube-system-traefik` (the built-in Helm
   installer); know which ones are expected.
4. Least privilege recipe: one ServiceAccount per pipeline, a Role per
   namespace with only the resources it deploys, short-lived tokens
   (`create token --duration`), and a `can-i` test in the pipeline repo that
   proves both the yes and the no.

## Do it
Open the lab. You will create `team-shop` and `team-notes`, reach `shop` across
namespaces by its DNS name, give the `ci-deployer` robot exactly the rights to
manage Deployments in `team-shop`, prove the yes and the no with
`kubectl auth can-i`, act as the robot, give a viewer read-only access through
the `view` ClusterRole, and remove a dangerous `cluster-admin` binding.

## Check yourself
Take the quiz: Role vs ClusterRole, RoleBinding vs ClusterRoleBinding, what a
ServiceAccount user name looks like, whether namespaces isolate network
traffic, subresources, and reading a 403.

## Interview angle
Expect "design access for a CI pipeline that deploys one app" (answer: its
own ServiceAccount, a Role in that namespace, a RoleBinding, short-lived
token, prove with `auth can-i`), "Role vs ClusterRole and the four
combinations", "are namespaces a security boundary?" (no, add RBAC,
NetworkPolicies, quotas), and an AI-generated manifest that binds
`cluster-admin` that you must fix.
