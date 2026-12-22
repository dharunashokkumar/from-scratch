rm -rf /lab/shop
mkdir -p /lab/shop/templates
cat > /lab/shop/Chart.yaml <<'EOF'
apiVersion: v2
name: shop
description: Ravi's shop web front (nginx)
type: application
version: 0.1.0
appVersion: "1.27-alpine"
EOF
cat > /lab/shop/templates/_helpers.tpl <<'EOF'
{{/* Labels every object of this chart gets. */}}
{{- define "shop.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end }}

{{/* The smaller set used in selectors (must never change after install). */}}
{{- define "shop.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
EOF
cat > /lab/shop/templates/configmap.yaml <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ .Release.Name }}-page
  labels:
    {{- include "shop.labels" . | nindent 4 }}
data:
  index.html: |
    <h1>{{ .Values.message }}</h1>
EOF
cat > /lab/shop/templates/service.yaml <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: {{ .Release.Name }}
  labels:
    {{- include "shop.labels" . | nindent 4 }}
spec:
  type: {{ .Values.service.type }}
  selector:
    {{- include "shop.selectorLabels" . | nindent 4 }}
  ports:
    - name: http
      port: {{ .Values.service.port }}
      targetPort: http
EOF
cat > /lab/shop/templates/deployment.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}
  labels:
    {{- include "shop.labels" . | nindent 4 }}
spec:
  replicas: 1                     # TODO: take it from values (replicaCount)
  selector:
    matchLabels:
      {{- include "shop.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "shop.selectorLabels" . | nindent 8 }}
      annotations:
        checksum/page: {{ include (print $.Template.BasePath "/configmap.yaml") . | sha256sum }}
    spec:
      containers:
        - name: nginx
          image: nginx:1.27-alpine  # TODO: take it from values (image.repository and image.tag)
          ports:
            - name: http
              containerPort: 80
          {{- if .Values.env }}
          env:
            {{- range $key, $value := .Values.env }}
            - name: {{ $key }}
              value: {{ $value | quote }}
            {{- end }}
          {{- end }}
          readinessProbe:
            httpGet:
              path: /
              port: http
          volumeMounts:
            - name: page
              mountPath: /usr/share/nginx/html
      volumes:
        - name: page
          configMap:
            name: {{ .Release.Name }}-page
EOF
cat > /lab/shop/values.yaml <<'EOF'
# Default values for the shop chart. Override with --set or -f.
service:
  type: ClusterIP
  port: 80
message: "Welcome to Ravi's shop"
env:
  SHOP_CITY: Chennai
EOF
