### Q: Design access for a CI pipeline that deploys the shop app into its own namespace.
**Mode:** no-ai

1. A dedicated **ServiceAccount** `ci-deployer` in `team-shop`. Never the
   `default` ServiceAccount and never a human's credentials.
2. A **Role** in `team-shop` with only what the pipeline touches, for example
   `apps/deployments` and `apps/deployments/scale` with get, list, watch,
   create, update, patch (delete only if it really deletes), plus
   `services`/`configmaps` if it applies those too. No `secrets` unless it must
   write them, and then only by `resourceNames`.
3. A **RoleBinding** in `team-shop` from the Role to the ServiceAccount.
4. **Short-lived tokens**: `kubectl create token ci-deployer --duration=15m`
   per run, or better, the CI system's OIDC federation so no static token
   exists at all.
5. **Prove it** in the repo with tests that run on every change:
   `kubectl auth can-i create deployments -n team-shop --as=system:serviceaccount:team-shop:ci-deployer`
   is yes; the same in `team-notes` is no; `get secrets` is no.

**Follow-ups:**
- Why not a ClusterRole + ClusterRoleBinding? (It would work in every namespace; a leaked token would reach other teams.)
- How do you restrict to one Deployment? (`resourceNames: ["shop"]` in the rule; note create cannot be limited by name.)
- How do you audit who changed what? (API server audit logs record the user, verb and object.)

### Q: Explain Role, ClusterRole, RoleBinding and ClusterRoleBinding, and the useful combinations.
**Mode:** no-ai

- **Role**: rules (apiGroups, resources, verbs) inside one namespace.
- **ClusterRole**: rules with no namespace; needed for cluster-scoped objects
  (nodes, namespaces, PVs) and handy as a reusable template.
- **RoleBinding**: gives a Role **or** a ClusterRole to subjects, valid only in
  the binding's namespace.
- **ClusterRoleBinding**: gives a ClusterRole to subjects in every namespace
  and for cluster-scoped objects.

Combinations: Role + RoleBinding (team-local custom rights);
ClusterRole + RoleBinding (reuse `view`/`edit` in one namespace, very common);
ClusterRole + ClusterRoleBinding (cluster-wide, for operators, monitoring,
admins). A ClusterRoleBinding cannot reference a Role. RBAC is additive and
deny-by-default: there are no deny rules.

**Follow-ups:**
- Can you change roleRef of an existing binding? (No, delete and recreate it.)
- Which built-in ClusterRole cannot read Secrets? (view.)
- What is an aggregated ClusterRole? (view/edit/admin pull in rules from ClusterRoles labelled aggregate-to-view etc., so CRDs can extend them.)

### Q: Are namespaces a security boundary?
**Mode:** no-ai

Not by themselves. A namespace scopes **names**, **RBAC** and **quotas**. It
does not isolate:
- **network**: any pod can reach `shop.team-shop` unless NetworkPolicies say
  otherwise;
- **nodes**: pods from different namespaces share the same kernel on a node;
- **cluster-scoped objects**: nodes, PVs, CRDs, ClusterRoles.

To make namespaces a real tenant boundary you add RBAC per namespace,
NetworkPolicies (default deny + explicit allows), ResourceQuotas and
LimitRanges, Pod Security admission (no privileged pods, no hostPath), and
for hostile tenants separate node pools or separate clusters.

**Follow-ups:**
- What DNS name reaches a Service in another namespace? (`name.namespace`, full `name.namespace.svc.cluster.local`.)
- Why does the short name fail from another namespace? (resolv.conf search list starts with the pod's own namespace.)

### Q: A pod logs "forbidden: User system:serviceaccount:team-notes:default cannot list resource pods". What happened and how do you fix it?
**Mode:** no-ai

The pod's app calls the Kubernetes API (for example a controller or a
discovery library) using the token the kubelet mounted for the namespace's
`default` ServiceAccount, which has no rights. Fix:
1. Create a dedicated ServiceAccount, e.g. `notes-reader`.
2. Give it a Role with only `get, list, watch` on `pods` in `team-notes` and a
   RoleBinding.
3. Set `serviceAccountName: notes-reader` in the pod template and roll out.
4. Verify with `kubectl auth can-i list pods -n team-notes --as=system:serviceaccount:team-notes:notes-reader`.

Do **not** bind rights to `default`: every pod in the namespace would get them.
Pods that never call the API should set `automountServiceAccountToken: false`.

**Follow-ups:**
- Where is the token inside the pod? (`/var/run/secrets/kubernetes.io/serviceaccount/token`.)
- Do those tokens expire? (Yes, projected tokens are short-lived and rotated by the kubelet.)

### Q: An AI assistant wrote this to "fix" a CI 403. Review it.
**Mode:** ai-pair

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: ci-fix
subjects:
- kind: ServiceAccount
  name: default
  namespace: team-shop
roleRef:
  kind: ClusterRole
  name: cluster-admin
  apiGroup: rbac.authorization.k8s.io
```

"This gives CI the permissions it needs."

Problems:
1. **cluster-admin**: every verb on every resource in every namespace. A
   leaked CI token owns the cluster, can read every Secret and create more
   bindings.
2. **ClusterRoleBinding**: cluster-wide reach, though CI only deploys to
   `team-shop`.
3. **Subject is `default`**: every pod in `team-shop` that mounts the default
   token, including Ravi's nginx, now has cluster-admin.
4. It does not address the real error. The 403 message says exactly which
   verb/resource/namespace is missing (for example
   `cannot patch resource "deployments/scale"`); add only that.

Fix: a dedicated ServiceAccount `ci-deployer`, a Role in `team-shop` for
`apps/deployments` and `deployments/scale` with the needed verbs, and a
RoleBinding in `team-shop`. Then delete `ci-fix`.

Verify:
```
kubectl auth can-i patch deployments --subresource=scale -n team-shop --as=system:serviceaccount:team-shop:ci-deployer   # yes
kubectl auth can-i get secrets -n team-shop --as=system:serviceaccount:team-shop:ci-deployer                             # no
kubectl auth can-i '*' '*' --as=system:serviceaccount:team-shop:default                                                 # no
kubectl get clusterrolebindings -o wide | grep cluster-admin                                                            # no ci-fix
```

**Follow-ups:**
- The AI says "use `can-i patch deployments/scale`". What is wrong? (With a slash it checks a deployment NAMED scale; use `--subresource=scale`.)
- How would you stop this from being merged again? (Policy in CI or an admission policy that rejects bindings to cluster-admin outside an allow list.)
