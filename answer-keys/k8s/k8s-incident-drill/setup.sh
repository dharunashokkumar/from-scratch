lab-wait traefik
mkdir -p /lab/incident
cd /lab/incident
cat > shop.yaml <<'EOF'
# Ravi's shop: page (ConfigMap) + nginx (Deployment) + Service + Ingress.
# Deployed by the 23:40 "tidy up" change. Do not trust it.
apiVersion: v1
kind: ConfigMap
metadata:
  name: shop-page
  labels:
    app: shop
data:
  index.htm: |
    <h1>Ravi's shop is open</h1>
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: shop
  labels:
    app: shop
spec:
  replicas: 2
  selector:
    matchLabels:
      app: shop
  template:
    metadata:
      labels:
        app: shop
    spec:
      containers:
        - name: nginx
          image: nginx:1.27-alpine
          ports:
            - name: http
              containerPort: 80
          readinessProbe:
            httpGet:
              path: /
              port: 8080
            periodSeconds: 3
          volumeMounts:
            - name: page
              mountPath: /usr/share/nginx/html
      volumes:
        - name: page
          configMap:
            name: shop-page
            items:
              - key: index.html
                path: index.html
---
apiVersion: v1
kind: Service
metadata:
  name: shop
  labels:
    app: shop
spec:
  selector:
    app: shpo
  ports:
    - name: http
      port: 80
      targetPort: 80
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: shop
spec:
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
EOF
cat > INCIDENT.txt <<'EOF'
INC-4127  SEV1  opened 09:05 by support
Customers: "the shop site is down" (http://shop.local/ through the ingress).
Last change: 23:40 last night, ravi applied /lab/incident/shop.yaml
("tidy up labels, rename page file, add readiness probe").
Expected: curl -H 'Host: shop.local' http://localhost/ -> 200 with "Ravi's shop is open",
2 of 2 shop pods ready.
EOF
kubectl apply -f shop.yaml
sleep 5
