cat > /lab/shop/values.yaml <<'EOF'
# Default values for the shop chart. Override with --set or -f.
replicaCount: 2
image:
  repository: nginx
  tag: "1.27-alpine"
service:
  type: ClusterIP
  port: 80
message: "Welcome to Ravi's shop"
env:
  SHOP_CITY: Chennai
EOF
sed -i 's|^  replicas: 1 .*|  replicas: {{ .Values.replicaCount }}|' /lab/shop/templates/deployment.yaml
sed -i 's|^          image: nginx:1.27-alpine .*|          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"|' /lab/shop/templates/deployment.yaml
helm lint /lab/shop
