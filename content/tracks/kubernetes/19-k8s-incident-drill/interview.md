### Q: "Users say the site is down." You have kubectl access. Walk me through your first ten minutes.
**Mode:** no-ai

1. **Confirm the symptom like a user** and note the exact answer:
   `curl -s -i -H 'Host: shop.local' http://<ingress>/` gives status + body.
   Also: is it everyone or some users, since when, and what changed (deploy
   log, Git, `helm history`, `kubectl rollout history`)?
2. **Communicate**: post impact, what I know, what I am checking, and when the
   next update comes. If there is an incident commander, I report to them.
3. **Mitigate first**: if a recent change correlates and a rollback exists
   (`kubectl rollout undo`, `helm rollback`), roll back, then debug calmly.
4. **Otherwise walk the path outside in**: ingress (`describe ingress`: host,
   path, backend), Service (`get endpoints`: any ready IPs?), selector vs pod
   labels (`get svc -o wide`, `get pods --show-labels`), pods (phase, READY,
   restarts), then `describe pod` Events and `logs --previous`.
5. **One change at a time**, re-test after each with the same curl, and keep
   notes with timestamps for the postmortem.

**Follow-ups:**
- What does a 503 "no available server" vs a 404 vs a 502 from the ingress tell you? (No ready endpoints vs no matching rule vs the backend refused or broke the connection.)
- When would you roll back instead of fixing forward? (When a recent change correlates and a known-good version exists; fixing forward when the bad version is the only version or the rollback is riskier, like after a schema change.)

### Q: The Service has no endpoints. List every reason you can think of, and how you check each.
**Mode:** no-ai

1. **Selector matches no pods**: typo or changed label. Check
   `kubectl get svc X -o wide` vs `kubectl get pods --show-labels`, or
   `kubectl get pods -l <selector>` returns nothing.
2. **Pods match but are not ready**: readiness probe failing (wrong port or
   path, app slow to start), seen in `describe pod` events "Readiness probe
   failed".
3. **Pods are not running at all**: Pending (no node fits: Insufficient cpu,
   taints, unbound PVC), ContainerCreating (FailedMount: missing ConfigMap,
   Secret or key; image still pulling), ImagePullBackOff, CrashLoopBackOff.
4. **Wrong namespace**: the Service only selects pods in its own namespace.
5. **Deployment scaled to 0** or deleted.
6. **Service without a selector** (manually managed Endpoints) that nobody
   filled in.

Endpoints list only pods that match AND are ready; `kubectl get
endpointslices -l kubernetes.io/service-name=X -o yaml` shows not-ready ones
with `ready: false`, which tells you case 1 from case 2.

**Follow-ups:**
- The endpoints exist but you get 502. What now? (targetPort vs containerPort, the app listening only on 127.0.0.1, wrong protocol.)
- How do you test the Service without the ingress? (`kubectl run tmp --rm -it --image=busybox:1.36 -- wget -qO- http://shop` or curl the ClusterIP from a node.)

### Q: You fixed one fault but the site is still down. How do you keep going without panicking?
**Mode:** no-ai

Say it out loud: "That fault was real, but it was not the only one: the
symptom is the same, so the next hop is still broken." Outages after a change
often stack: in the drill the selector typo hid the ConfigMap key problem,
which hid the readiness probe problem. Each fix is confirmed by evidence (the
selector now matches: pods appear in the EndpointSlice as not ready), and then
I move one hop deeper (pods -> events). I do not revert my correct fix, I do
not change several things at once, and I keep the timeline written down. I
also check whether the change log lists more edits than I have found faults
("tidy labels, rename page file, add probe" = three edits, three suspects).

**Follow-ups:**
- When do you escalate? (When impact is high and you are past the time box for your current hypothesis, or the fault is outside your access, like the cloud load balancer or DNS.)

### Q: What goes into a blameless postmortem for this outage?
**Mode:** no-ai

- **Summary and impact**: shop.local returned 503 for all customers from 23:40
  until the fix (duration, number of failed requests or orders if known).
- **Timeline**: change applied, first alert or report, triage steps, each fix,
  recovery, all with timestamps.
- **Root causes**, separate from the symptom: Service selector typo,
  ConfigMap key renamed while the volume referenced the old name, readiness
  probe on the wrong port. Also the contributing factor: nothing tested the
  change before or after it was applied.
- **What went well / badly** (for example, the 503 body pointed straight at
  the endpoints).
- **Action items that change the system**, each with an owner: CI runs
  `kubectl diff` / server-side dry-run and a schema check; a post-deploy smoke
  test through the ingress that rolls back on failure; one templated source
  (Helm or Kustomize) for labels and ports; an alert on Services with zero
  ready endpoints; progressive rollout so a bad change hits a few pods first.

Blameless means we ask "how did the process let this through?", not "who
typed it", so people report problems honestly.

**Follow-ups:**
- Why is "be more careful" a bad action item? (It changes nothing that would catch the next typo.)

### Q: During the drill an AI assistant suggests these fixes. Which do you accept?
**Mode:** ai-pair

The AI says:
1. "Delete the readiness probe, the pods will become ready immediately."
2. "Run `kubectl patch svc shop -p '{"spec":{"selector":{"app":"shop"}}}'`."
3. "Rename the ConfigMap key back to index.html in shop.yaml and apply."
4. "Restart all pods with `kubectl delete pods --all -A` to clear the issue."

Model answer:
1. **Reject.** It removes the symptom, not the cause: nginx listens on 80 and
   the probe checks 8080. Without a probe, pods get traffic before they can
   serve, and future startup problems go unnoticed. Fix the port (`port: http`).
2. **Accept only as a temporary mitigation**, and say so. It fixes the live
   object, but the next `kubectl apply -f shop.yaml` restores the typo. The
   real fix is in the file, then `kubectl diff -f shop.yaml` must be empty.
3. **Accept.** It fixes the cause in the source of truth. Then delete the
   stuck pods or wait for the kubelet to retry the mount.
4. **Reject.** `--all -A` deletes pods in every namespace, including
   kube-system (DNS, ingress controller): a bigger outage. Scope matters:
   at most `kubectl delete pod -l app=shop` in the default namespace.

How I verify each accepted change: re-run the same curl through the ingress,
`kubectl get endpoints shop`, `kubectl rollout status deploy/shop`, and
`kubectl diff -f shop.yaml` with no output.

**Follow-ups:**
- How would you let an AI help safely during an incident? (Read-only commands freely; every write reviewed, scoped to the namespace, and explained before running.)
