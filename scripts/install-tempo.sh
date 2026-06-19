#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Installing Grafana Tempo v3.0.2 ==="

helm repo add grafana-community https://grafana-community.github.io/helm-charts 2>/dev/null || true
helm repo update grafana-community

# Install Tempo Distributed (minimal)
helm upgrade --install tempo grafana-community/tempo-distributed \
  --namespace "$NAMESPACE" \
  --set global.image.tag=3.0.2 \
  --values - <<EOF
serviceAccount:
  create: false
  name: "$SERVICE_ACCOUNT"

# Minimal testing config
ingester:
  replicas: 1
  extraEnv:
    - name: AWS_ACCESS_KEY_ID
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: access_key
    - name: AWS_SECRET_ACCESS_KEY
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: secret_key
querier:
  replicas: 1
  extraEnv:
    - name: AWS_ACCESS_KEY_ID
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: access_key
    - name: AWS_SECRET_ACCESS_KEY
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: secret_key
queryFrontend:
  replicas: 1
  extraEnv:
    - name: AWS_ACCESS_KEY_ID
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: access_key
    - name: AWS_SECRET_ACCESS_KEY
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: secret_key
distributor:
  replicas: 1
  extraEnv:
    - name: AWS_ACCESS_KEY_ID
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: access_key
    - name: AWS_SECRET_ACCESS_KEY
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: secret_key
compactor:
  enabled: true
  extraEnv:
    - name: AWS_ACCESS_KEY_ID
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: access_key
    - name: AWS_SECRET_ACCESS_KEY
      valueFrom:
        secretKeyRef:
          name: obs-credentials
          key: secret_key

storage:
  trace:
    backend: s3
    s3:
      bucket: tempo-pod-identity-test
      endpoint: obs.sa-brazil-1.myhuaweicloud.com
      region: sa-brazil-1
      bucket_lookup_type: 1

memcached:
  host: "tempo-memcached.test-pod-identity.svc.cluster.local"
EOF

echo "Tempo installation initiated."
