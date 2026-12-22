lab-wait metrics
mkdir -p /lab/answers
# Three orders workers. One of them is quietly eating memory.
cat > /lab/orders.yaml <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: orders-a
  labels: {app: orders}
spec:
  containers:
    - name: worker
      image: python:3.12-alpine
      command: ["python", "-c", "import time; buf = bytearray(20 * 1024 * 1024); time.sleep(10**9)"]
---
apiVersion: v1
kind: Pod
metadata:
  name: orders-b
  labels: {app: orders}
spec:
  containers:
    - name: worker
      image: python:3.12-alpine
      command: ["python", "-c", "import time; buf = bytearray(90 * 1024 * 1024); buf[::4096] = b'x' * len(buf[::4096]); time.sleep(10**9)"]
---
apiVersion: v1
kind: Pod
metadata:
  name: orders-c
  labels: {app: orders}
spec:
  containers:
    - name: worker
      image: busybox:1.36
      command: ["sleep", "1000000"]
EOF
kubectl apply -f /lab/orders.yaml
# A billing pod in namespace legacy with two containers.
kubectl create namespace legacy --dry-run=client -o yaml | kubectl apply -f -
cat > /lab/billing.yaml <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: billing
  namespace: legacy
  labels: {app: billing}
spec:
  containers:
    - name: app
      image: python:3.12-alpine
      command: ["python", "-m", "http.server", "8000"]
    - name: log-shipper
      image: busybox:1.36
      command: ["sh", "-c", "while true; do sleep 30; done"]
EOF
kubectl apply -f /lab/billing.yaml
# The nightly reports pod. It never started.
cat > /lab/reports.yaml <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: reports
  labels: {app: reports}
spec:
  containers:
    - name: report
      image: busybox:1.36
      command: ["sh", "-c", "echo report ready; sleep 1000000"]
      resources:
        requests:
          cpu: "64"
          memory: 64Mi
EOF
kubectl apply -f /lab/reports.yaml
kubectl wait --for=condition=Ready pod/orders-a pod/orders-b pod/orders-c --timeout=120s
kubectl -n legacy wait --for=condition=Ready pod/billing --timeout=120s
