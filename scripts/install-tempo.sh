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
querier:
  replicas: 1
queryFrontend:
  replicas: 1
distributor:
  replicas: 1
compactor:
  enabled: false

storage:
  trace:
    backend: s3
    s3:
      bucket: tempo-test
      endpoint: obs.la-south-2.myhuaweicloud.com
      region: la-south-2
EOF

echo "Tempo installation initiated."
