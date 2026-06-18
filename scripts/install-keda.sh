#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Installing KEDA v2.19.0 ==="

helm repo add kedacore https://kedacore.github.io/charts 2>/dev/null || true
helm repo update kedacore

# Install KEDA
helm upgrade --install keda kedacore/keda \
  --namespace "$NAMESPACE" \
  --version 2.19.0 \
  --set operator.serviceAccount.name="$SERVICE_ACCOUNT" \
  --set operator.serviceAccount.create=false \
  --set metricsServer.serviceAccount.name="$SERVICE_ACCOUNT" \
  --set metricsServer.serviceAccount.create=false

echo "KEDA installation initiated."
