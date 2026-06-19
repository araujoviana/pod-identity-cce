#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Installing Dapr v1.17.5 ==="

helm repo add dapr https://dapr.github.io/helm-charts/ 2>/dev/null || true
helm repo update dapr

# Install Dapr
helm upgrade --install dapr dapr/dapr \
  --namespace "$NAMESPACE" \
  --version 1.17.5 \
  --set global.tag=1.17.5 \
  --set dapr_operator.serviceAccountName="$SERVICE_ACCOUNT" \
  --set dapr_placement.serviceAccountName="$SERVICE_ACCOUNT" \
  --set dapr_sentry.serviceAccountName="$SERVICE_ACCOUNT" \
  --set dapr_scheduler.cluster.storageClassName=csi-disk

echo "Dapr installation initiated."
