### Q: How does a request from one pod to a Service reach a pod? Go as deep as you can.
**Mode:** no-ai

1. **DNS**: the client calls `shop:8080`. Its `/etc/resolv.conf` has
   `nameserver 10.43.0.10` (the kube-dns Service) and the search list
   `default.svc.cluster.local svc.cluster.local cluster.local`, so CoreDNS
   answers `shop.default.svc.cluster.local -> 10.43.134.113`, the ClusterIP.
2. **Endpoints**: the EndpointSlice controller keeps a list of Ready pods that
   match the Service selector `app=shop`: `10.42.0.27/28/29:80`.
3. **kube-proxy** on every node watches Services and EndpointSlices and
   writes netfilter rules. In iptables mode: `KUBE-SERVICES` matches
   `10.43.134.113:8080` and jumps to `KUBE-SVC-...`, which picks one
   `KUBE-SEP-...` chain at random (probabilities 1/3, 1/2, 1), and that chain
   DNATs the packet to `10.42.0.28:80`.
4. The packet is routed over the pod network (flannel in k3s) to the pod;
   nginx answers; **conntrack** rewrites the reply's source back to the
   ClusterIP, so the client never sees the pod IP.

No process proxies the bytes in iptables mode; the kernel does it. Nothing
listens on the ClusterIP, so ping does not work, only the Service ports.

**Follow-ups:**
- What changes in IPVS or nftables mode? (Same idea; IPVS uses kernel virtual servers with real algorithms like round-robin and scales better to thousands of Services; nftables mode is the newer replacement for iptables.)
- Why does one keep-alive client always hit the same pod? (The pick happens per connection; a long-lived connection stays on its pod. gRPC needs client-side or L7 load balancing.)
- What does `internalTrafficPolicy: Local` or `externalTrafficPolicy: Local` change? (Only endpoints on the same node are used; Local external traffic also preserves the client source IP.)

### Q: ClusterIP vs NodePort vs LoadBalancer vs ExternalName vs headless. When do you use each?
**Mode:** no-ai

- **ClusterIP** (default): stable virtual IP and DNS name inside the cluster.
  App-to-app traffic, like notes -> shop.
- **NodePort**: ClusterIP plus a port in 30000-32767 opened on every node.
  Reach it at any `nodeIP:nodePort`. Quick tests, bare metal behind your own
  load balancer.
- **LoadBalancer**: NodePort plus an external load balancer with its own IP
  (cloud LB, MetalLB, or k3s ServiceLB). Public TCP services. For many HTTP
  apps, use one LoadBalancer for the ingress controller instead of one per app.
- **ExternalName**: a DNS CNAME to an outside name, no proxying. Gives an
  external database or API a cluster-internal name.
- **Headless** (`clusterIP: None`): DNS returns the pod IPs directly. For
  StatefulSets (per-pod names) and clients that load-balance themselves.

**Follow-ups:**
- Why does EXTERNAL-IP stay `<pending>`? (No load balancer implementation in the cluster: no cloud controller, no MetalLB, ServiceLB disabled.)
- Is a NodePort reachable on a node that runs none of the pods? (Yes with the default externalTrafficPolicy Cluster; kube-proxy forwards to a pod on another node.)

### Q: Our Service returns "connection refused". How do you debug it?
**Mode:** no-ai

In this order:
1. `kubectl get endpoints shop` (or `kubectl get endpointslices -l
   kubernetes.io/service-name=shop`). If empty: compare
   `kubectl get svc shop -o jsonpath='{.spec.selector}'` with
   `kubectl get pods --show-labels`. Typo, wrong namespace, or pods not Ready
   (`kubectl get pods`, readiness probe). With no endpoints kube-proxy
   installs a REJECT rule, which is exactly the "connection refused".
2. If endpoints exist: is `targetPort` the port the container really listens
   on? `kubectl exec <pod> -- wget -qO- localhost:80`. A Service with
   targetPort 8080 on nginx shows endpoints `...:8080` and still refuses.
3. If it hangs instead of refusing: NetworkPolicy, or the app is stuck.
4. If the name does not resolve: wrong namespace in the name, or CoreDNS
   pods down in kube-system.

**Follow-ups:**
- How do you test from inside the cluster without installing anything? (`kubectl run tmp --rm -it --image=busybox:1.36 --restart=Never -- wget -qO- http://shop:8080`.)
- The Deployment selector and the Service selector differ. Is that allowed? (Yes, they are independent label queries; that is exactly how blue-green switching works.)

### Q: An AI assistant wrote this Service for Anu's notes API. Review it.
**Mode:** ai-pair

The pods have label `app: notes` and the Python server listens on 5000.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: notes
spec:
  type: LoadBalancer
  selector:
    app: notes-api
  ports:
  - port: 80
```

Problems:
1. Selector `app: notes-api` does not match the pods' `app: notes`. The
   Service is created without error, but endpoints are empty and every call
   is refused.
2. No `targetPort`, so it defaults to `port` (80), but the app listens on
   5000. Even with the right selector, calls are refused.
3. `type: LoadBalancer` for an internal API exposes it to the outside (and
   costs a cloud load balancer). Other pods only need ClusterIP.

Fixed:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: notes
spec:
  type: ClusterIP
  selector:
    app: notes
  ports:
  - name: http
    port: 80
    targetPort: 5000
```

How I verify: `kubectl get endpoints notes` lists every notes pod IP with
`:5000`; `kubectl run tmp --rm -it --image=busybox:1.36 --restart=Never --
wget -qO- http://notes` returns the API answer; `kubectl get svc notes` shows
no EXTERNAL-IP.

**Follow-ups:**
- How would you prevent this class of bug? (Render manifests from one source with shared labels, Helm or Kustomize; a CI check that every Service selector matches some workload template.)
- The AI suggests `targetPort: http`. When is that better? (When the container port is named http in the pod spec; the Service keeps working if a new image moves the port.)

### Q: Pods of a Deployment are Running but the Service does not send them traffic. Why?
**Mode:** no-ai

Running is not Ready. EndpointSlices list a pod as ready only when its
readiness probe passes (and all containers are ready). A pod failing its
readiness probe stays out of the list, so the Service skips it. That is the
point: during a rolling update or warm-up, traffic only goes to pods that
can serve. Check `kubectl get pods` (READY 0/1), `kubectl describe pod`
(Readiness probe failed events), and the endpoint conditions in
`kubectl get endpointslices -o yaml` (`ready: false`).

**Follow-ups:**
- What does `publishNotReadyAddresses: true` do? (Lists pods before they are ready; used by headless Services for StatefulSet peer discovery.)
- What happens to a terminating pod's endpoint? (It is marked `terminating: true` and `ready: false`, so new connections stop going to it while it finishes in-flight work.)
