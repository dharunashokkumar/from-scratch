---
id: k8s-ingress
title: "Ingress: one front door, many sites"
track: kubernetes
level: 1
minutes: 45
prerequisites: [k8s-services]
skills: [k8s-ingress, ingress-controller, ingress-rules, ingress-tls, ingressclass, gateway-api]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A Service of type ClusterIP is only reachable inside the cluster. A NodePort
opens a strange high port (31578) on every node. A LoadBalancer Service gives
each app its own cloud load balancer, and each one costs money. Real companies
run 20 or 200 web apps and want **one** public address, port 80 and 443, with
`shop.example.com` going to one app and `example.com/api` going to another.
That is what **Ingress** does. Every backend or DevOps interview about
Kubernetes networking asks "how does a request from the internet reach my pod?",
and the honest answer goes: DNS, load balancer, **Ingress controller**, Service,
pod.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big **office building with one front
door**. Many companies rent floors inside: Ravi's shop on floor 2, Anu's notes
office on floor 5. Visitors all come through the same door. At the door sits a
**receptionist** with a **visitor rules sheet** pinned on the desk: "people
asking for Shop go to floor 2", "people asking for Notes go to floor 5",
"people asking for Shop, room API, go to floor 5". The receptionist reads the name on each
visitor's slip, looks at the sheet, and walks them to the right lift. If the
slip names a company that is not on the sheet, the answer is "sorry, not here" (404).
The rules sheet itself does nothing: without a receptionist nobody reads it.

- Ingress = the rules sheet (a YAML object stored in the API server; no process, no port)
- Ingress controller = the receptionist (a real pod, here Traefik, that reads every rules sheet and actually forwards the traffic)
- IngressClass = the name badge of a receptionist ("traefik"); a sheet says which receptionist must read it (`ingressClassName`)
- host = the company name on the visitor slip (the HTTP `Host:` header, like `shop.local`)
- path = the room number on the slip (`/api`, `/healthz`)
- backend = the floor to send them to (a Service name and port)
- Service = the lift lobby of that floor (stable name, spreads visitors over the pods)
- pods = the actual desks where the work happens
- defaultBackend = "if no rule fits, send them to floor 2 anyway"
- TLS Secret = the locked envelope with the building's ID card (certificate + private key) for HTTPS
- 404 page not found = the receptionist saying "no rule for that name"

The choices you write in a rule:

```
pathType Prefix   /api matches /api, /api/, /api/list           (and in Traefik also /apiary!)
pathType Exact    /healthz matches ONLY /healthz                (not /healthz/, not /healthz/x)
pathType ImplementationSpecific   "whatever this controller does" (avoid: not portable)
host: shop.local  only requests with Host: shop.local          (no host = every host)
defaultBackend    used when no host/path rule matches           (else the controller says 404)
tls: + secretName serve HTTPS for those hosts with that cert    (else the controller's fake default cert)
ingressClassName  which controller must read this Ingress        (wrong name = nobody reads it)
```

🎬 **What happens, step by step.** Setup already runs 2 `shop` pods and 2
`notes` pods with a ClusterIP Service each. Traefik listens on port 80 of the
lab machine.

```
event                                          state after it
---------------------------------------------  ---------------------------------------------------
cluster starts (k3s)                           Traefik pod Running in kube-system
                                               IngressClass "traefik" exists (default class)
                                               Ingress objects: none
curl -H 'Host: shop.local' localhost/          Traefik: rules sheet empty -> "404 page not found"
kubectl apply -f web-ingress.yaml              API server stores Ingress web in etcd:
  (rule: shop.local / Prefix -> shop:80)         shop.local / -> Service shop port 80
Traefik's watch loop, round 1                  sees new Ingress web, class traefik = mine
                                               looks up Service shop -> endpoints 10.42.0.9,
                                               10.42.0.10 -> builds route "shop.local /"
                                               ADDRESS column of the Ingress = node IP
curl -H 'Host: shop.local' localhost/          request hits Traefik :80
                                               Host = shop.local -> rule found
                                               path "/" -> Prefix "/" matches
                                               forwards to pod 10.42.0.9 directly
                                               -> "Ravi's shop: 3 items in stock" (200)
kubectl apply (add notes.local rule)           Ingress web now has 2 hosts
Traefik's watch loop, round 2                  route added: notes.local / -> notes pods
curl -H 'Host: notes.local' localhost/         -> "Anu's notes API: you asked for /"
curl -H 'Host: other.local' localhost/         no host rule, no default -> 404 page not found
a shop pod dies, ReplicaSet makes a new one    endpoints change: 10.42.0.10, 10.42.0.31
Traefik's watch loop, round 3                  route for shop.local updated to the new pod IPs
nothing changes for 10 minutes                 watch loop waits, no new rounds (nothing to do)
kubectl delete ingress web                     Traefik's watch loop, last round: routes removed
curl -H 'Host: shop.local' localhost/          -> 404 page not found again
```

What if you apply the Ingress but no controller runs (or `ingressClassName`
names a controller that does not exist)? The object is saved, `kubectl get
ingress` shows it with an empty ADDRESS, and every request still gets 404 or
"connection refused", because a rules sheet with no receptionist forwards nothing.

## Learn

### 1. Ingress resource vs Ingress controller

These are two different things, and interviews check that you know it.

1. The **Ingress resource** is a Kubernetes object (`kind: Ingress`, API
   group `networking.k8s.io/v1`). It is only data: hosts, paths, backends, TLS.
2. The **Ingress controller** is a program running in pods that watches
   Ingress objects and does the actual HTTP proxying. Kubernetes ships **no**
   controller. You install one: Traefik (built into k3s, used in our lab),
   ingress-nginx (very common elsewhere), HAProxy, Contour, or a cloud one (AWS
   Load Balancer Controller, GKE Ingress).
3. The **IngressClass** object names a controller. An Ingress picks one with
   `spec.ingressClassName`. One class can be marked default with the annotation
   `ingressclass.kubernetes.io/is-default-class: "true"`.

In the lab cluster:

```
$ kubectl get ingressclass
NAME      CONTROLLER                      PARAMETERS   AGE
traefik   traefik.io/ingress-controller   <none>       10s

$ kubectl -n kube-system get svc traefik
NAME      TYPE           CLUSTER-IP      EXTERNAL-IP   PORT(S)                      AGE
traefik   LoadBalancer   10.43.147.219   172.19.0.5    80:31578/TCP,443:30912/TCP   10s
```

So Traefik itself is exposed by **one** LoadBalancer Service on ports 80 and
443. Every app behind it only needs a ClusterIP Service. Before any Ingress
exists, Traefik answers everything with its own 404:

```
$ curl -s -i http://localhost/ | head -1
HTTP/1.1 404 Not Found
```

### 2. Your first Ingress: one host

Ravi's `shop` Service exists (port 80). This Ingress sends `shop.local` to it:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: web
spec:
  ingressClassName: traefik
  rules:
  - host: shop.local
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: shop
            port:
              number: 80
```

1. `kubectl apply -f web-ingress.yaml`.
2. There is no DNS for `shop.local` in the lab, so we fake the name by sending
   the Host header ourselves: `curl -H 'Host: shop.local' http://localhost/`.
   A browser does the same thing automatically when you type a real domain.
3. Traefik needs 1-3 seconds to notice the new object, then answers with the
   shop page.

### 3. Many hosts and paths on one door

Add more rules. The real output from the lab, with this Ingress applied:

```yaml
  rules:
  - host: shop.local
    http:
      paths:
      - path: /api
        pathType: Prefix
        backend: {service: {name: notes, port: {number: 80}}}
      - path: /healthz
        pathType: Exact
        backend: {service: {name: notes, port: {number: 80}}}
      - path: /
        pathType: Prefix
        backend: {service: {name: shop, port: {number: 80}}}
  - host: notes.local
    http:
      paths:
      - path: /
        pathType: Prefix
        backend: {service: {name: notes, port: {number: 80}}}
```

```
shop.local/          -> Ravi's shop: 3 items in stock                [200]
shop.local/api/list  -> Anu's notes API: you asked for /api/list     [200]
shop.local/healthz   -> Anu's notes API: you asked for /healthz      [200]
shop.local/healthz/x -> <html>...404 Not Found...nginx/1.27.5  (HTML shortened) [404]
notes.local/         -> Anu's notes API: you asked for /             [200]
other.local/         -> 404 page not found                           [404]
```

Read it slowly:

1. **Most specific path wins.** `/api/list` matches both `/api` and `/`; the
   longer one (`/api`) wins.
2. **The path is passed through unchanged.** Notes received `/api/list`, not
   `/list`. Your backend must expect the prefix (or you configure a rewrite,
   which is controller-specific).
3. **Exact means exact.** `/healthz/x` is not `/healthz`, so it fell to `/`,
   and the shop's nginx answered 404. Notice the two different 404s: an HTML
   page from **nginx** means "routed, but the app has no such page"; the plain
   text `404 page not found` from **Traefik** means "no rule matched". That
   difference is the first thing to look at when debugging.
4. `kubectl describe ingress web` shows the rules and the **pod IPs** behind
   each Service. Empty brackets there mean the Service has no ready pods.

```
Rules:
  Host         Path  Backends
  ----         ----  --------
  shop.local
               /api      notes:80 (10.42.0.11:80,10.42.0.12:80)
               /         shop:80 (10.42.0.9:80,10.42.0.10:80)
  notes.local
               /   notes:80 (10.42.0.11:80,10.42.0.12:80)
```

### 4. Two Traefik surprises we measured (controllers differ)

The Ingress spec says `Prefix` matches whole path **segments**: `/api` should
match `/api/list` but not `/apiary`. In our lab, Traefik 3.3 sent `/apiary` to
notes too:

```
shop.local/apiary -> Anu's notes API: you asked for /apiary  [200]
```

Second, Traefik orders its routes by the **length of its internal rule text**.
`Path(/healthz)` is longer than `PathPrefix(/)`, so `/healthz` always won.
`Path(/status)` is exactly as long as `PathPrefix(/)`, a tie, and in repeated
runs `/status` sometimes went to notes and sometimes to the shop. A short Exact
path like `/ping` never won:

```
round 1: /healthz:200 /ping:404 /status:404
round 3: /healthz:200 /ping:404 /status:200
```

Lesson: the Ingress object is portable, but each controller has quirks. Always
test your routes with curl after a change, and read your controller's docs.

### 5. HTTPS with a TLS Secret

1. Make (or buy, or get from cert-manager + Let's Encrypt) a certificate and key.
   For the lab, a self-signed one:
   `openssl req -x509 -nodes -newkey rsa:2048 -days 30 -keyout shop.key -out shop.crt -subj "/CN=shop.local" -addext "subjectAltName=DNS:shop.local"`
2. Store it as a Secret of type `kubernetes.io/tls` (keys `tls.crt`, `tls.key`):
   `kubectl create secret tls shop-tls --cert=shop.crt --key=shop.key`
3. Add to the Ingress, next to `rules`:

   ```yaml
   tls:
   - hosts:
     - shop.local
     secretName: shop-tls
   ```

4. Test, letting curl send the right name (SNI) to 127.0.0.1:

   ```
   $ curl -sk -v --resolve shop.local:443:127.0.0.1 https://shop.local/
   *  subject: CN=shop.local
   *  issuer: CN=shop.local
   < HTTP/2 200
   Ravi's shop: 3 items in stock
   ```

   For `notes.local`, which has no tls entry, Traefik still answered on 443 but
   with `subject: CN=TRAEFIK DEFAULT CERT`, a fake certificate that browsers
   reject. The Secret must be in the **same namespace** as the Ingress.

### 6. Default backend

`spec.defaultBackend` catches requests that match no rule. In our Traefik, a
`defaultBackend` written next to rules in `web` was ignored (other.local still
got 404), while a separate Ingress with **only** a defaultBackend worked:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: fallback
spec:
  ingressClassName: traefik
  defaultBackend:
    service:
      name: shop
      port:
        number: 80
```

### 7. Debugging checklist when you get 404 or 503

1. `kubectl get ingress`: empty ADDRESS means no controller claimed it. Check
   `ingressClassName` against `kubectl get ingressclass`. (We created one with
   class `nginx`: no address, and requests got Traefik's 404.)
2. Which 404? Plain text from the controller = no rule matched (wrong host, wrong
   path, typo in the Service name: a backend `shopp` also gave 404). HTML from
   your app = routed fine, the app lacks the page.
3. `kubectl describe ingress`: are there pod IPs behind each backend?
4. `kubectl get endpointslices -l kubernetes.io/service-name=shop`: are the pods
   ready? (Probes, lesson 11.)
5. Controller logs: `kubectl -n kube-system logs deploy/traefik`.

### 8. The successor: Gateway API

Ingress only knows HTTP host and path, and every extra feature (rewrites,
timeouts, canary weights) lives in controller-specific annotations. The newer
**Gateway API** (`Gateway`, `HTTPRoute`, `GRPCRoute` objects, group
`gateway.networking.k8s.io`) splits the job: the platform team owns the
`Gateway` (the door), app teams own `HTTPRoute`s (their rules), and features
like header matching and traffic splitting are part of the standard. Its CRDs
are even installed in our k3s (`kubectl api-resources | grep gateway`). Ingress
is not going away soon, so you need both: Ingress for the many clusters that
use it, Gateway API for new designs.

## Do it
Open the lab: you will see Traefik's 404 with no rules, route `shop.local` and
`notes.local` through one Ingress, add an `/api` Prefix and a `/healthz` Exact
path, turn on HTTPS with a TLS Secret, and catch unknown hosts with a default
backend.

## Check yourself
Take the quiz: resource vs controller, Prefix vs Exact, which 404 means what,
how TLS Secrets attach, and what Gateway API changes.

## Interview angle
Expect "trace a request from the browser to the pod" and "why is my Ingress
returning 404?". Strong answers name the controller as a separate component,
explain host and path matching, mention that the Service needs ready
endpoints, and know TLS terminates at the controller. Bonus points for knowing
that controllers differ (path matching, annotations) and that Gateway API is
the newer standard.
