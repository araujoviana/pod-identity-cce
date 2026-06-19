#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Installing Loki v3.7.2 ==="

# Add repo if not exists
helm repo add grafana-community https://grafana-community.github.io/helm-charts 2>/dev/null || true
helm repo update grafana-community

# Install Loki with pod identity enabled
# We use a minimal single-binary configuration for testing
helm upgrade --install loki grafana-community/loki \
  --namespace "$NAMESPACE" \
  --version 17.2.0 \
  --values - <<EOF
loki:
  auth_enabled: false
  commonConfig:
    replication_factor: 1
  storage:
    type: s3
    bucketNames:
      chunks: loki-pod-identity-test
      ruler: loki-pod-identity-test
      admin: loki-pod-identity-test
    s3:
      endpoint: obs.sa-brazil-1.myhuaweicloud.com
      region: sa-brazil-1
      s3ForcePathStyle: true
  schemaConfig:
    configs:
      - from: 2024-01-01
        store: tsdb
        object_store: s3
        schema: v13
        index:
          prefix: loki_index_
          period: 24h

deploymentMode: SingleBinary

singleBinary:
  replicas: 1
  persistence:
    storageClass: csi-disk
    size: 10Gi

read:
  replicas: 0
write:
  replicas: 0
backend:
  replicas: 0

# Associate ServiceAccount
serviceAccount:
  create: false
  name: "$SERVICE_ACCOUNT"

# Disable components not needed for basic pod identity testing
gateway:
  nginxConfig:
    resolver: 10.247.3.10

chunksCache:
  enabled: false

resultsCache:
  enabled: false

test:
  enabled: false

lokiCanary:
  enabled: false

monitoring:
  selfMonitoring:
    enabled: false
    grafanaAgent:
      installOperator: false
EOF

echo "Loki installation initiated."
