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
    s3:
      # These will be ignored if using pod identity but are required for the chart
      endpoint: obs.la-south-2.myhuaweicloud.com
      region: la-south-2
      bucketnames: loki-test-bucket
  schemaConfig:
    configs:
      - from: 2024-01-01
        store: tsdb
        object_store: s3
        schema: v13
        index:
          prefix: loki_index_
          period: 24h

singleBinary:
  replicas: 1

# Associate ServiceAccount
serviceAccount:
  create: false
  name: "$SERVICE_ACCOUNT"

deploymentMode: SingleBinary

# Disable components not needed for basic pod identity testing
test:
  enabled: false
monitoring:
  selfMonitoring:
    enabled: false
    grafanaAgent:
      installOperator: false
EOF

echo "Loki installation initiated."
