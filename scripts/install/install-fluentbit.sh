#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Installing FluentBit v5.0.7 ==="

helm repo add fluent https://fluent.github.io/helm-charts/ 2>/dev/null || true
helm repo update fluent

# Install FluentBit
helm upgrade --install fluent-bit fluent/fluent-bit \
  --namespace "$NAMESPACE" \
  --version 0.57.7 \
  --values - <<EOF
serviceAccount:
  create: false
  name: "$SERVICE_ACCOUNT"

# Minimal config for testing
config:
  filters: |
    [FILTER]
        Name                kubernetes
        Match               kube.*
        Kube_URL            https://10.247.0.1:443
        Merge_Log           On
        K8S-Logging.Parser  On

  outputs: |
    [OUTPUT]
        Name  stdout
        Match *
EOF

echo "FluentBit installation initiated."
