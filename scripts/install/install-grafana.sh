#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Installing Grafana v13.0.2 ==="

helm repo add grafana-community https://grafana-community.github.io/helm-charts 2>/dev/null || true
helm repo update grafana-community

# Install Grafana
helm upgrade --install grafana grafana-community/grafana \
  --namespace "$NAMESPACE" \
  --version 12.4.8 \
  --set image.tag=13.0.2 \
  --set serviceAccount.create=false \
  --set serviceAccount.name="$SERVICE_ACCOUNT" \
  --set persistence.enabled=false

echo "Grafana installation initiated."
