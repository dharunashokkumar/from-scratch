### Q: What is the difference between an Ingress and an Ingress controller?
**Mode:** no-ai

An **Ingress** is a Kubernetes API object (`networking.k8s.io/v1`, kind
`Ingress`): a list of rules saying "host X, path Y goes to Service Z port N",
plus optional TLS settings. It is only data stored in etcd.

An **Ingress controller** is a program running in pods (Traefik, ingress-nginx,
HAProxy, a cloud load balancer controller) that watches Ingress objects through
the API server and actually receives the traffic, matches Host and path, ends
TLS and forwards to the backend pods. Kubernetes ships no controller, so an
Ingress without one does nothing. The `IngressClass` object names a controller,
and each Ingress picks one with `spec.ingressClassName`; one class can be the
default.

The controller itself is usually exposed by one LoadBalancer Service (in k3s:
`kube-system/traefik` on 80 and 443), so you pay for one load balancer instead
of one per app.

**Follow-ups:**
- Can two controllers run in one cluster? (Yes, each with its own IngressClass; each Ingress names the class it wants.)
- Does traffic go through the Service's ClusterIP? (Most controllers, Traefik and ingress-nginx included, read the endpoints and send traffic straight to pod IPs; the Service is used to find them.)
- Where does TLS end? (At the controller, unless you configure passthrough or re-encryption to the backend.)

### Q: Walk me through how a request to https://shop.example.com/api/orders reaches a pod.
**Mode:** no-ai

1. DNS resolves `shop.example.com` to the public IP of the load balancer in
   front of the Ingress controller.
2. The load balancer forwards TCP 443 to a controller pod (through the
   controller's LoadBalancer or NodePort Service).
3. The controller does the TLS handshake with the certificate from the Secret
   listed in `spec.tls` for that host (SNI tells it which host).
4. It reads the `Host` header and the path, picks the most specific matching
   rule (here `/api` Prefix), and gets the backend Service, say `notes:80`.
5. It looks up the Service's ready endpoints (EndpointSlices) and forwards the
   HTTP request to one pod IP, path unchanged (`/api/orders`).
6. The pod answers; the response goes back the same way.

If no rule matches and there is no default backend, the controller answers 404
itself.

**Follow-ups:**
- What if the Service has zero ready pods? (Controller returns 503 or the route is dropped; check readiness probes and endpoints.)
- How would you strip `/api` before it reaches the app? (Controller-specific: a Traefik StripPrefix middleware, an ingress-nginx rewrite-target annotation, or a URLRewrite filter in Gateway API.)

### Q: Users get 404 from your new Ingress. How do you debug it?
**Mode:** no-ai

1. `kubectl get ingress`: is ADDRESS filled in? Empty means no controller
   claimed it; compare `ingressClassName` with `kubectl get ingressclass`.
2. Look at **which** 404: plain text from the controller (Traefik's
   `404 page not found`) means no rule matched: wrong host header, wrong path,
   Exact vs Prefix, or a backend Service name that does not exist. An HTML 404
   from nginx or the app means routing worked and the app has no such page
   (often because the app does not expect the path prefix).
3. Test with the exact host: `curl -v -H 'Host: shop.example.com' http://<lb-ip>/path`.
4. `kubectl describe ingress` shows each backend with its pod IPs; empty means
   no ready endpoints, so check the Service selector and readiness probes.
5. Read the controller logs for errors about the Ingress (missing Secret,
   missing Service).

**Follow-ups:**
- Why might `/apiary` hit your `/api` backend? (Some controllers, Traefik in our lab, treat Prefix as a plain string prefix instead of path segments. Test your routes.)
- Why might an Exact rule lose to `/`? (Controller ordering quirks: Traefik ranks routes by rule length, so a short Exact path like `/ping` lost to `PathPrefix(/)` in our lab.)

### Q: An AI assistant suggests this Ingress for HTTPS on shop.example.com. Review it.
**Mode:** ai-pair

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: shop
  namespace: shop
spec:
  ingressClassName: nginx
  tls:
  - hosts: [shop.example.com]
    secretName: shop-tls          # Secret lives in namespace "default"
  rules:
  - host: shop.example.com
    http:
      paths:
      - path: /api
        pathType: Exact
        backend:
          service:
            name: notes
            port:
              number: 8080
      - path: /
        pathType: Prefix
        backend:
          service:
            name: shop
            port:
              number: 80
```

Problems:
1. **Secret in the wrong namespace.** The TLS Secret must be in the same
   namespace as the Ingress (`shop`). From `default` the controller cannot use
   it and serves its default fake certificate. Fix: create `shop-tls` in
   namespace `shop` (or let cert-manager create it there).
2. **`/api` with Exact** matches only `/api`, so `/api/orders` falls through to
   the shop. Use `pathType: Prefix` for an API prefix.
3. **`ingressClassName: nginx`** must match a class that exists in this
   cluster. In k3s it is `traefik`; check `kubectl get ingressclass`.
4. Check the backends: does Service `notes` exist in namespace `shop`, and
   does it really expose port 8080? An Ingress can only reach Services in its
   own namespace.

How I verify: `kubectl get ingress -n shop` shows an ADDRESS;
`curl -v --resolve shop.example.com:443:<lb-ip> https://shop.example.com/api/orders`
shows `subject: CN=shop.example.com` and the notes response;
`curl .../` shows the shop; controller logs have no Secret errors.

**Follow-ups:**
- The AI says "just add `nginx.ingress.kubernetes.io/ssl-redirect`". Will it work on Traefik? (No, annotations are controller-specific; Traefik uses its own annotations or middlewares.)
- How would you renew the certificate automatically? (cert-manager with an ACME issuer writes and renews the TLS Secret.)

### Q: Why is the Gateway API considered the successor to Ingress?
**Mode:** no-ai

Ingress covers only host and path routing for HTTP(S). Everything else
(rewrites, header matching, timeouts, canary weights, TCP/gRPC) lives in
controller-specific annotations, so manifests are not portable. Ingress also
mixes the platform team's concerns (which load balancer, which ports, which
certificates) with each app team's routes in one object.

Gateway API splits it into roles: a `GatewayClass` (which implementation), a
`Gateway` (the listener: ports, hostnames, TLS, owned by the platform team) and
`HTTPRoute`/`GRPCRoute` objects (owned by app teams, attached to a Gateway).
Header matching, weighted traffic splits and redirects are standard fields.
Like Ingress, it still needs a controller that implements it. Ingress remains
widely used, so you should know both.

**Follow-ups:**
- How would you do a 90/10 canary with Gateway API? (One HTTPRoute rule with two backendRefs, weights 90 and 10.)
- Can one Gateway serve routes from many namespaces? (Yes, controlled by `allowedRoutes` on the listener; cross-namespace backend references need a ReferenceGrant.)
