---
id: k8s-incident-drill
title: "Incident drill: the shop is down (503 through the ingress)"
track: kubernetes
level: 3
minutes: 50
prerequisites: [k8s-debugging]
skills: [incident-response, k8s-triage, ingress-debugging, endpoints, readiness-probes, configmap-volumes, postmortem, on-call-communication]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
SRE, DevOps and platform interviews now often include a **live break-fix
round**: you get a shell on a broken cluster, a timer and an interviewer who
watches *how* you work. Real on-call is the same, minus the interviewer. The
classic Kubernetes outage is not one big failure but **several small ones
stacked**: a label typo, a renamed file, a probe on the wrong port. Each one
hides the next, so the site stays down after your first fix and panic starts.
This drill trains the habit that wins both the interview and the 3 a.m. page:
confirm the symptom from the user's side, walk the request path from the
outside in, fix one thing, re-test, and write down what you learned.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop is a **restaurant in a shopping mall**.
A customer walks to the mall's **front desk** (Traefik, the ingress
controller) and says "Ravi's shop, please" (the `Host: shop.local` header).
The desk looks in its **directory** (the Ingress) and finds "Ravi's shop ->
counter `shop`, window 80" (Service `shop`, port 80). The counter has a
**board of open tills** (Endpoints): the till numbers of cooks who are at
work AND said "I am ready". The counter manager fills the board by calling out
an **apron colour** (the Service's selector `app=shop`): every cook wearing
that apron is a candidate. A cook is only put on the board after the **shift
inspector** (the kubelet's readiness probe) knocks on the right door and gets
an answer. And a cook cannot even start work until the **menu card** they were
told to pin up (the `index.html` key of the ConfigMap) is in the folder.
If the board is empty, the front desk tells the customer "no available
server" (HTTP 503).

- customer = `curl -H 'Host: shop.local' http://localhost/`
- front desk = Traefik (ingress controller, listens on port 80 of the node)
- directory entry = Ingress `shop` (host shop.local, path / -> Service shop:80)
- counter = Service `shop` (one stable name and IP for many pods)
- apron colour the counter calls = Service selector (`app: shop`)
- board of open tills = Endpoints / EndpointSlice (IPs of READY matching pods)
- cook = pod of Deployment `shop` (nginx:1.27-alpine, label `app=shop`)
- menu folder = ConfigMap `shop-page`; menu card = its key `index.html`
- pinning the card = configMap volume with `items: key: index.html`
- shift inspector knocking on door 80 = readiness probe `httpGet port`
- "no available server" (503) = the board is empty: zero ready endpoints
- incident ticket = /lab/incident/INCIDENT.txt; the recipe the cooks follow = /lab/incident/shop.yaml
- postmortem = the short note on the staff board: what broke, why, what changes

What the front desk says, and what each answer usually means:

```
what curl shows                     where the request died          first place to look
----------------------------------  ------------------------------  ----------------------------------
000 / connection refused            nothing listens on port 80      ingress controller pods, node port
404 page not found (Traefik)        no Ingress rule for this host   kubectl get ingress, host, path
503 no available server             Ingress ok, Service has NO      kubectl get endpoints shop, then
                                    ready endpoints                 selector, pod phase, readiness
502 Bad Gateway                     endpoint exists but refused /   targetPort vs containerPort,
                                    broke the connection            app listening address
504 Gateway Timeout                 endpoint too slow / blackholed  app hang, NetworkPolicy
200 but wrong page                  routed to the wrong Service      Ingress backend, selector overlap
```

🎬 **What the drill does, step by step.** Real lab run. Last night's change
put three faults into `shop.yaml`: Service selector `app: shpo`, ConfigMap key
`index.htm` (the volume asks for `index.html`), readiness probe on port 8080
(nginx listens on 80).

```
step / command                          state after it
--------------------------------------  -----------------------------------------------------
setup: kubectl apply -f shop.yaml       cm shop-page {index.htm}; deploy shop 2 replicas;
                                        svc shop selector app=shpo; ingress shop.local -> shop:80
curl -H 'Host: shop.local' localhost    503 "no available server"            (customer view)
kubectl describe ingress shop           shop.local / -> shop:80              (directory is fine)
kubectl get endpoints shop              ENDPOINTS <none>                     (board is empty)
kubectl get svc shop -o wide            SELECTOR app=shpo
kubectl get pods --show-labels          2 pods app=shop, 0/1 ContainerCreating
  round 1: fix selector in file, apply  selector app=shop, endpoints STILL <none>, still 503
                                        (pods match now, but none is ready: fault 2 hides)
kubectl describe pod (Events)           FailedMount: configmap references non-existent
                                        config key: index.html
  round 2: key index.htm -> index.html  cm shop-page {index.html}; kubelet retries the mount
           apply, delete stuck pods     new pods Running but READY 0/1; endpoints <none>;
                                        still 503 (fault 3 hides)
kubectl describe pod (Events)           Readiness probe failed: dial tcp 10.42.0.21:8080:
                                        connect: connection refused
  round 3: probe port 8080 -> http      new ReplicaSet, rolling update, old pods Terminating
           apply, rollout status        "deployment shop successfully rolled out", 2/2 READY
kubectl get endpoints shop              10.42.0.22:80,10.42.0.23:80
curl -H 'Host: shop.local' localhost    200 "<h1>Ravi's shop is open</h1>"   (customer view)
kubectl diff -f shop.yaml               no output: live objects == the file -> loop stops
write postmortem.md                     3 lines: impact, three root causes, prevention
```

What if you fix the selector live with `kubectl edit svc shop` instead of in
shop.yaml? The site comes back, and then the next `kubectl apply -f shop.yaml`
(or the next CI deploy) silently puts `app: shpo` back and the shop goes down
again: always fix the source of truth, then apply it.

## Learn

### 1. The first five minutes of any incident

1. **Read the ticket and the last change.** Most outages follow a change.
   INCIDENT.txt says: 23:40 last night, `shop.yaml` was applied ("tidy up
   labels, rename page file, add readiness probe"). Three edits, so suspect
   three faults.
2. **Confirm the symptom yourself, from the customer's side.** Not from a
   dashboard, not from a guess:

   ```
   $ curl -s -i -H 'Host: shop.local' http://localhost/ | head -1
   HTTP/1.1 503 Service Unavailable
   $ curl -s -H 'Host: shop.local' http://localhost/
   no available server
   ```

3. **Say the impact and your plan out loud** (to the interviewer, or in the
   incident channel): "All customers get 503 from the ingress. 503 'no
   available server' from Traefik means it found the route but the Service has
   no ready pods. I will walk ingress -> service -> endpoints -> pods. Next
   update in 10 minutes."
4. **Mitigate before you perfect.** If a rollback to the last good version
   exists, that is often the fastest fix. Here the bad file is the only
   version, so we fix forward, one fault at a time.

### 2. Walk the request path from the outside in

Each hop either passes the request on or explains why not. Real output:

1. **Ingress**: is there a rule for this host, pointing where?

   ```
   $ kubectl describe ingress shop
   Ingress Class:    traefik
   Rules:
     Host        Path  Backends
     ----        ----  --------
     shop.local
                 /   shop:80 ()
   ```

   The empty `()` after `shop:80` is the first clue: no pod IPs behind it.
2. **Endpoints**: which pod IPs does the Service send to?

   ```
   $ kubectl get endpoints shop
   NAME   ENDPOINTS   AGE
   shop   <none>      18s
   ```

3. **Selector vs labels**: does the Service match the pods at all?

   ```
   $ kubectl get svc shop -o wide
   NAME   TYPE        CLUSTER-IP     PORT(S)   SELECTOR
   shop   ClusterIP   10.43.246.41   80/TCP    app=shpo
   $ kubectl get pods --show-labels
   NAME                    READY   STATUS              LABELS
   shop-54b4dd7cf8-7srp6   0/1     ContainerCreating   app=shop,pod-template-hash=54b4dd7cf8
   shop-54b4dd7cf8-wzwjh   0/1     ContainerCreating   app=shop,pod-template-hash=54b4dd7cf8
   ```

   Fault 1: `shpo` vs `shop`. A Service with a selector that matches nothing is
   perfectly valid YAML, so nothing warned anyone.

### 3. Fix one thing, then re-test (and expect the next fault)

1. Fix the file, not the live object, and apply the whole file:

   ```
   $ sed -i 's/app: shpo/app: shop/' shop.yaml
   $ kubectl apply -f shop.yaml
   service/shop configured
   ```

2. Re-test immediately. Endpoints are still `<none>` and curl still says 503.
   This is the moment people panic or start changing random things. Instead,
   say: "The selector was a real fault but not the only one. Endpoints list
   only **ready** pods, and the pods are not even running. Next hop: the pods."

### 4. Pods stuck in ContainerCreating: read the Events

```
$ kubectl describe pod -l app=shop | tail -3
  Warning  FailedMount  3s (x6 over 18s)  kubelet  MountVolume.SetUp failed for volume "page" :
           configmap references non-existent config key: index.html
```

The Deployment mounts the ConfigMap with `items: [{key: index.html, path:
index.html}]`. "Rename page file" renamed the key to `index.htm`. When a
volume names a key that does not exist, the kubelet refuses to mount it, so
the container is never created (the pod stays `Pending` phase, shown as
`ContainerCreating`).

1. Fix the key in shop.yaml (`index.htm:` -> `index.html:`), apply.
2. The kubelet retries the mount on its own (in the lab it took about 35 s,
   and the wait grows with each failure). Deleting the stuck pods makes the
   Deployment create fresh ones that mount at once:
   `kubectl delete pod -l app=shop`.
3. Re-test: pods are now `Running`, but `READY 0/1`, endpoints still empty,
   still 503. Fault 3 was hiding behind fault 2.

### 5. Running but not ready: the readiness probe

```
$ kubectl describe pod -l app=shop | grep -E 'Readiness|Unhealthy'
    Readiness:  http-get http://:8080/ delay=0s timeout=1s period=3s #success=1 #failure=3
  Warning  Unhealthy  3s (x4 over 10s)  kubelet  Readiness probe failed:
           Get "http://10.42.0.21:8080/": dial tcp 10.42.0.21:8080: connect: connection refused
```

nginx listens on 80; the new probe knocks on 8080. The pod is healthy, but the
kubelet reports it not ready, so the EndpointSlice marks it `ready: false` and
the Service never sends traffic to it. The right fix is the probe's port,
**not deleting the probe**: without it, a pod would get traffic before nginx
starts.

```yaml
          readinessProbe:
            httpGet:
              path: /
              port: http          # the named containerPort (80)
            periodSeconds: 3
```

```
$ kubectl apply -f shop.yaml
deployment.apps/shop configured
$ kubectl rollout status deploy/shop --timeout=90s
deployment "shop" successfully rolled out
$ kubectl get endpoints shop
NAME   ENDPOINTS                     AGE
shop   10.42.0.22:80,10.42.0.23:80   77s
$ curl -s -H 'Host: shop.local' http://localhost/
<h1>Ravi's shop is open</h1>
```

Changing the probe changes the pod template, so this one is a rolling update
(new ReplicaSet). The ConfigMap fix was not: it changed no pod template, which
is why stuck pods had to retry or be deleted.

### 6. Close the loop

1. **Verify like a customer**, several times: `curl -s -i -H 'Host: shop.local'
   http://localhost/ | head -1` returns `HTTP/1.1 200 OK` five times in a row.
2. **Verify the source of truth**: `kubectl diff -f shop.yaml` prints nothing
   (exit 0), so the live objects match the file and the next deploy will not
   undo your work. `kubectl diff` is read-only: it asks the API server for a
   dry-run and compares.
3. **Write the postmortem** while it is fresh. Blameless means "the process
   let a typo reach prod", not "Ravi made a typo". Three lines are enough for
   the drill:

   ```
   INC-4127: shop.local returned 503 "no available server" for all customers from 23:40 until the fix,
     because the shop Service had 0 ready endpoints.
   Root causes (three stacked): Service selector typo app=shpo; ConfigMap key renamed to index.htm
     while the volume asks for index.html; readiness probe on 8080 while nginx listens on 80.
   Prevention: kubectl diff + server-side dry-run in CI, a smoke test through the ingress after every
     deploy, labels and ports from one Helm/Kustomize source, alert on 0 ready endpoints.
   ```

### 7. How the round is scored

Interviewers usually score five things (the lab's rubric): **triage order**
(user view first, then the path outside-in), **communication** (impact, plan,
next update, hypotheses said out loud), **root cause vs symptom** (503 is the
symptom; the three faults are causes), **the fix** (small, one at a time,
re-tested, in the file), and **prevention** (changes to the system, not "be
more careful"). Finishing fast with silent random edits scores lower than
finishing a bit later while explaining each step.

## Do it
Open the lab and start the 25-minute timer. Read /lab/incident/INCIDENT.txt,
confirm the 503, and bring Ravi's shop back: 200 with the page through the
ingress, 2/2 pods ready, readiness probe kept, every fix in shop.yaml, and a
3-line postmortem. Guided mode walks you through each hop; free mode gives you
only the goal and hints.

## Check yourself
Take the quiz: what each ingress status code points to, why endpoints are
empty, what ContainerCreating with FailedMount means, readiness vs liveness in
an outage, why to fix the file and not the live object, and what a good
postmortem contains.

## Interview angle
Say the method before you type: "user view, then ingress, service, endpoints,
pods, events". Name the symptom and the causes separately. After each fix,
re-test and say "still 503, so there is another fault". End with real proof
(curl 200, 2/2 ready, `kubectl diff` empty) and prevention that changes the
system: CI dry-run and diff, a post-deploy smoke test through the ingress,
alerts on zero ready endpoints, one templated source for labels and ports.
