---
id: k8s-services
title: Services and how traffic finds pods
track: kubernetes
level: 1
minutes: 50
prerequisites: [k8s-deployments-replicasets]
skills: [services, cluster-ip, nodeport, loadbalancer, endpointslices, kube-proxy, cluster-dns, headless-service]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the last lesson every deleted pod came back with a **new name and a new
IP**. Anu's `notes` API cannot keep a list of Ravi's shop pod IPs: the list is
wrong after every rollout, every crash, every scale. A **Service** gives a group
of pods one address that never changes (a virtual IP and a DNS name like
`shop.default.svc.cluster.local`) and spreads requests across whichever pods are
alive right now. Every app in Kubernetes talks to every other app through a
Service. Interviewers ask "how does a request reach a pod?", "ClusterIP vs
NodePort vs LoadBalancer?", and the classic debugging question "my Service
returns connection refused, what do you check?". The answer to the last one is
almost always: **the endpoints are empty**.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop has a **phone number printed on every
flyer**: 8080-SHOP. The number never changes. Behind it is a **switchboard**.
The cashiers (pods) come and go every day, each with their own desk phone
(pod IP) that changes when a new cashier sits down. A **receptionist** keeps a
**list of who is at work right now** (EndpointSlice): she looks at everyone
wearing the `shop` apron (label selector) and writes down their desk numbers,
but only those who are actually ready to talk. When a customer calls 8080-SHOP,
the switchboard in **every building** (kube-proxy rules on every node) picks one
desk number from the list at random and connects the call there. The customer
never learns the desk number. The **phone book** (cluster DNS) turns the name
"shop" into the flyer number.

- Pod IP = a cashier's desk phone (real, changes whenever the pod is replaced)
- Service = the flyer number and the switchboard behind it (stable)
- ClusterIP = the flyer number itself, `10.43.134.113` (virtual: no machine owns it)
- selector `app=shop` = "connect calls to people wearing the shop apron"
- EndpointSlice = the receptionist's list of ready desk numbers `10.42.0.27:80, ...`
- kube-proxy = the switchboard wiring in every building (iptables rules on every node)
- DNAT = the switchboard rewriting "call 8080-SHOP" into "call desk 10.42.0.28:80"
- CoreDNS = the phone book: `shop.default.svc.cluster.local` -> `10.43.134.113`
- port = the extension printed on the flyer (8080, what clients dial)
- targetPort = the extension at the desk (80, where nginx really listens)
- nodePort = a door number on the outside wall of every building (30000-32767)

The Service types:

```
type          reachable from              how                                     typical use
------------  --------------------------  --------------------------------------  ----------------------------
ClusterIP     inside the cluster only     virtual IP + DNS name (default type)    app-to-app (notes -> shop)
NodePort      outside, via ANY node IP    ClusterIP + port 30000-32767 opened     quick tests, bare metal
              on <nodeIP>:<nodePort>      on every node
LoadBalancer  outside, via an external    NodePort + a cloud/k3s load balancer    public apps on cloud
              IP                          that forwards to the nodes              (k3s: ServiceLB "klipper")
ExternalName  inside (DNS only)           DNS CNAME to an outside name, no IP,    point to a managed DB or API
                                          no proxying, no selector                outside the cluster
headless      inside (DNS only)           clusterIP: None, DNS returns every      StatefulSets, client-side
                                          pod IP instead of one virtual IP        load balancing
```

🎬 **What one request does, step by step.** Service `shop`: ClusterIP
`10.43.134.113`, port 8080 -> targetPort 80, selector `app=shop`, 3 ready pods
`10.42.0.27`, `.28`, `.29`. The busybox pod `client` (IP `10.42.0.30`) runs
`wget -qO- http://shop:8080`. Every value below is from a real lab run.

```
event                                    state after it
---------------------------------------  ---------------------------------------------------
apply Service shop                       API: Service shop, ClusterIP 10.43.134.113 picked
                                         from the service range 10.43.0.0/16
EndpointSlice controller                 finds Ready pods with app=shop -> slice shop-ppm6k:
                                         10.42.0.27, 10.42.0.28, 10.42.0.29 (port 80)
kube-proxy (inside k3s) on node lab      writes iptables nat rules: KUBE-SERVICES matches
                                         10.43.134.113:8080 -> chain KUBE-SVC-BILYYKAKWI7RYELB
                                         with 3 KUBE-SEP chains (one DNAT per pod)
client: wget http://shop:8080            "shop" has fewer than 5 dots (ndots:5) -> try the
                                         search list: shop.default.svc.cluster.local
DNS query to 10.43.0.10 (CoreDNS)        answer A 10.43.134.113 (the ClusterIP, not a pod)
client sends SYN                         packet: 10.42.0.30:<random> -> 10.43.134.113:8080
node netfilter, KUBE-SERVICES            dst 10.43.134.113 tcp/8080 matches -> KUBE-SVC-...
KUBE-SVC rule 1                          random 1/3 -> no
KUBE-SVC rule 2                          random 1/2 of the rest -> yes -> KUBE-SEP-AGQK...
KUBE-SEP DNAT                            packet rewritten: 10.42.0.30 -> 10.42.0.28:80
                                         conntrack remembers the rewrite
nginx in pod .28                         answers "shop says hi from shop-6875c5cc44-nv2hk"
reply leaves pod .28                     conntrack reverses it: src 10.43.134.113:8080
client                                   sees an answer from the ClusterIP; never saw .28
next wget                                new connection -> new random pick (maybe .27)
pod .28 deleted                          slice: .27, .29, new pod's IP; rules rewritten;
                                         ClusterIP and DNS name unchanged
selector typo app=shopp                  slice EMPTY -> rule "has no endpoints" -> REJECT
                                         wget: "Connection refused" (loop has nothing to pick)
```

What if the selector has a typo (`app: shopp`)? The Service is created without
any error, DNS still resolves, but the endpoint list is empty and every request
gets "Connection refused". Always run `kubectl get endpoints <svc>` first.

## Learn

### 1. Why pod IPs are not enough

1. Every pod gets its own IP from the pod network (`10.42.0.0/16` in k3s).
2. When a pod is replaced (crash, rollout, scale, node failure), the new pod
   gets a new IP. Real output: we deleted `shop-6875c5cc44-kphbd` (`10.42.0.57`)
   and its replacement came back as `10.42.0.61`.
3. A Deployment has many pods. A client should not choose between them.

A Service solves all three: one stable virtual IP, one DNS name, load
spreading, and automatic updates as pods come and go.

### 2. The Service manifest, field by field

Put both objects in `/lab/shop.yaml` (the `---` line separates them):

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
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
        # write the pod's own name into the page, so you can SEE which pod answered
        command: ["/bin/sh", "-c"]
        args:
        - echo "shop says hi from $HOSTNAME" > /usr/share/nginx/html/index.html && exec nginx -g "daemon off;"
        ports:
        - name: http
          containerPort: 80
---
apiVersion: v1
kind: Service
metadata:
  name: shop
spec:
  type: ClusterIP        # the default; written out for clarity
  selector:
    app: shop            # send traffic to pods with this label
  ports:
  - name: http
    port: 8080           # what clients dial: shop:8080
    targetPort: 80       # where the container listens (could also be the name "http")
```

1. `selector` is a plain label match, like the ReplicaSet's. A Service does
   not know about Deployments at all, only labels.
2. `port` is the Service's port; `targetPort` is the pod's port. They may
   differ. If you leave `targetPort` out, it equals `port`.
3. Using a named `targetPort: http` lets each pod version move its port
   without changing the Service.

### 3. Create it and look at every piece

```
$ kubectl apply -f /lab/shop.yaml
deployment.apps/shop created
service/shop created
$ kubectl get svc shop
NAME   TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)    AGE
shop   ClusterIP   10.43.134.113   <none>        8080/TCP   3s
$ kubectl get pods -l app=shop -o wide
NAME                    READY   STATUS    RESTARTS   AGE   IP           NODE
shop-6875c5cc44-4xl2d   1/1     Running   0          3s    10.42.0.27   lab
shop-6875c5cc44-6ps28   1/1     Running   0          3s    10.42.0.29   lab
shop-6875c5cc44-nv2hk   1/1     Running   0          3s    10.42.0.28   lab
$ kubectl get endpointslices -l kubernetes.io/service-name=shop
NAME         ADDRESSTYPE   PORTS   ENDPOINTS                          AGE
shop-ppm6k   IPv4          80      10.42.0.29,10.42.0.28,10.42.0.27   3s
```

1. The **ClusterIP** `10.43.134.113` comes from the service range
   (`10.43.0.0/16` in k3s). No network card has it; it exists only as rules.
2. The **EndpointSlice** lists the pod IPs that are Ready and match the
   selector. It is owned by the Service and kept up to date by the
   EndpointSlice controller. `kubectl get endpoints shop` shows the older,
   simpler Endpoints object with the same data.
3. A pod that is Running but not Ready (failing readiness probe) is left out
   of the list, so it gets no traffic. That is how rolling updates avoid
   sending users to half-started pods.

### 4. Call it by name from another pod

Start a long-running busybox pod as a test client, then call the Service:

```
$ kubectl run client --image=busybox:1.36 --restart=Never -- sleep 36000
$ kubectl exec client -- nslookup shop.default.svc.cluster.local
Server:		10.43.0.10
Address:	10.43.0.10:53

Name:	shop.default.svc.cluster.local
Address: 10.43.134.113
$ for i in 1 2 3 4 5 6; do kubectl exec client -- wget -qO- http://shop:8080; done
shop says hi from shop-6875c5cc44-nv2hk
shop says hi from shop-6875c5cc44-4xl2d
shop says hi from shop-6875c5cc44-4xl2d
shop says hi from shop-6875c5cc44-6ps28
shop says hi from shop-6875c5cc44-6ps28
shop says hi from shop-6875c5cc44-nv2hk
```

1. The DNS name has four parts: `shop` (Service) `.default` (namespace)
   `.svc` `.cluster.local` (cluster domain). From the same namespace, `shop`
   is enough; from another namespace use `shop.default`.
2. It works because of the pod's `/etc/resolv.conf`:

   ```
   search default.svc.cluster.local svc.cluster.local cluster.local
   nameserver 10.43.0.10
   options ndots:5
   ```

   `10.43.0.10` is the ClusterIP of the `kube-dns` Service (CoreDNS pods).
   The search list turns `shop` into `shop.default.svc.cluster.local`.
3. Spreading is **random per connection**, not round-robin: the same pod
   can answer twice in a row. Long-lived connections (HTTP keep-alive, gRPC)
   stay on one pod.
4. Tip: busybox `nslookup shop` with the short name also tries the other
   search suffixes and prints NXDOMAIN lines for them; use the full name to
   get clean output.

### 5. Under the hood: kube-proxy and iptables

kube-proxy runs on every node (in k3s it is built into the `k3s` process).
It watches Services and EndpointSlices and writes packet-rewriting rules. In
k3s the default mode is iptables. Real rules from the lab node:

```
$ iptables-save -t nat | grep 'default/shop:http'
-A KUBE-SERVICES -d 10.43.134.113/32 -p tcp ... --dport 8080 -j KUBE-SVC-BILYYKAKWI7RYELB
-A KUBE-SVC-BILYYKAKWI7RYELB ... "default/shop:http -> 10.42.0.27:80" -m statistic --mode random --probability 0.33333333349 -j KUBE-SEP-3DKWTM4EF7DXHR7V
-A KUBE-SVC-BILYYKAKWI7RYELB ... "default/shop:http -> 10.42.0.28:80" -m statistic --mode random --probability 0.50000000000 -j KUBE-SEP-AGQKJ7QSWJUOMIZF
-A KUBE-SVC-BILYYKAKWI7RYELB ... "default/shop:http -> 10.42.0.29:80" -j KUBE-SEP-DWM35WS6ASVRH5IF
-A KUBE-SEP-AGQKJ7QSWJUOMIZF -p tcp ... -j DNAT --to-destination 10.42.0.28:80
```

Read it as a walk:

1. **KUBE-SERVICES**: "is the destination 10.43.134.113:8080? then jump to the
   shop chain".
2. **KUBE-SVC-...**: pick one backend. Rule 1 matches 1/3 of the time. If
   not, rule 2 matches 1/2 of the remaining. If not, rule 3 always matches.
   Result: each pod gets 1/3.
3. **KUBE-SEP-...** (service endpoint): DNAT, rewrite the destination to the
   real pod IP and port 80. Conntrack remembers it, so the reply is rewritten
   back and the client sees the ClusterIP answering.

Nothing listens on the ClusterIP. You cannot ping it (ICMP is not translated);
only the Service's TCP/UDP ports work.

### 6. The classic bug: a selector that matches nothing

```
$ kubectl patch svc shop -p '{"spec":{"selector":{"app":"shopp"}}}'
service/shop patched
$ kubectl get endpointslices -l kubernetes.io/service-name=shop
NAME         ADDRESSTYPE   PORTS     ENDPOINTS   AGE
shop-ppm6k   IPv4          <unset>   <unset>     14s
$ kubectl get endpoints shop
NAME   ENDPOINTS   AGE
shop   <none>      14s
$ kubectl exec client -- wget -qO- -T 3 http://shop:8080
wget: can't connect to remote host (10.43.134.113): Connection refused
$ iptables-save | grep 'default/shop:http'
-A KUBE-SERVICES -d 10.43.134.113/32 ... "default/shop:http has no endpoints" ... -j REJECT --reject-with icmp-port-unreachable
```

The debugging order for "my Service does not answer":

1. `kubectl get endpoints shop` (or endpointslices). Empty? Compare
   `kubectl get svc shop -o jsonpath='{.spec.selector}'` with
   `kubectl get pods --show-labels`. Typo, wrong namespace, or pods not Ready.
2. Endpoints present but "Connection refused"? `targetPort` does not match
   the port the container listens on. Real run: a Service with targetPort 8080
   on nginx (which listens on 80) listed `10.42.0.56:8080,...` as endpoints and
   still answered `Connection refused`.
3. Endpoints present and it hangs? Look at NetworkPolicies, or the app itself
   (`kubectl exec` into the pod and `wget localhost:80`).
4. DNS name does not resolve? Wrong namespace in the name, or CoreDNS down
   (`kubectl -n kube-system get pods -l k8s-app=kube-dns`).

### 7. NodePort: reach the Service from outside the cluster

```yaml
apiVersion: v1
kind: Service
metadata:
  name: shop-nodeport
spec:
  type: NodePort
  selector:
    app: shop
  ports:
  - name: http
    port: 8080         # still gets a ClusterIP on 8080
    targetPort: 80
    nodePort: 30080    # opened on EVERY node; leave it out to get a random 30000-32767
```

```
$ kubectl apply -f /lab/shop-nodeport.yaml
service/shop-nodeport created
$ kubectl get svc
NAME            TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)          AGE
kubernetes      ClusterIP   10.43.0.1       <none>        443/TCP          2m52s
shop            ClusterIP   10.43.134.113   <none>        8080/TCP         18s
shop-nodeport   NodePort    10.43.199.206   <none>        8080:30080/TCP   0s
$ NODE_IP=$(kubectl get node lab -o jsonpath='{.status.addresses[?(@.type=="InternalIP")].address}')
$ curl -s http://$NODE_IP:30080
shop says hi from shop-6875c5cc44-nv2hk
```

`8080:30080/TCP` reads "port 8080 on the ClusterIP, 30080 on every node".
The lab shell runs on the node, so `$NODE_IP` (here `172.19.0.11`, yours
differs) is the address an outside client would use. kube-proxy adds a
`KUBE-NODEPORTS` rule that sends port 30080 into the same KUBE-SVC chain.

### 8. LoadBalancer, ExternalName and headless

1. **LoadBalancer** = NodePort + something that gives an external IP. On AWS,
   GCP or Azure the cloud controller creates a cloud load balancer. k3s ships
   **ServiceLB (klipper-lb)**: a small `svclb-*` pod per node that forwards
   the port on the node's own IP. Real run with a `shop-lb` Service on port 8080:

   ```
   NAME      TYPE           CLUSTER-IP     EXTERNAL-IP   PORT(S)          AGE
   shop-lb   LoadBalancer   10.43.202.35   172.19.0.4    8080:31215/TCP   8s
   ```

   That is also how Traefik, the ingress controller, gets port 80 in our lab.
   On a cloud cluster with no load balancer integration, EXTERNAL-IP stays
   `<pending>` forever.
2. **ExternalName**: no selector, no IP, only a DNS CNAME:

   ```
   $ kubectl exec client -- nslookup payments.default.svc.cluster.local
   payments.default.svc.cluster.local	canonical name = api.example.com
   ```

3. **Headless** (`clusterIP: None`): no virtual IP and no kube-proxy rules.
   DNS returns all ready pod IPs and the client chooses:

   ```
   $ kubectl exec client -- nslookup shop-headless.default.svc.cluster.local
   Name:	shop-headless.default.svc.cluster.local
   Address: 10.42.0.57
   Name:	shop-headless.default.svc.cluster.local
   Address: 10.42.0.56
   Name:	shop-headless.default.svc.cluster.local
   Address: 10.42.0.58
   ```

   StatefulSets use this to give each pod its own DNS name (lesson 15).

## Do it
Open the lab: create the shop Deployment and a ClusterIP Service, call it by
DNS name from a busybox pod, save the endpoint IPs, break the selector and
prove the endpoints go empty, fix it, and expose shop as a NodePort that you
curl from the lab shell through the node IP.

## Check yourself
Take the quiz: port vs targetPort vs nodePort, what DNS returns for a normal
and a headless Service, what kube-proxy writes, and the empty-endpoints bug.

## Interview angle
Expect "how does a request to a Service reach a pod?", "ClusterIP vs NodePort
vs LoadBalancer", and a debugging scenario with "connection refused".
Interviewers listen for: label selectors, EndpointSlices holding only Ready
pods, kube-proxy rewriting packets with DNAT (no proxy process in the path in
iptables mode), CoreDNS and the search path, and checking endpoints before
anything else.
