#!/usr/bin/env bash
set -euo pipefail

echo "=== Cleaning up Pod Identity Test Resources ==="

kubectl delete -f deployments/test-pods/test-pod.yaml --ignore-not-found=true
kubectl delete -f deployments/base/serviceaccounts.yaml --ignore-not-found=true
kubectl delete -f deployments/base/namespace.yaml --ignore-not-found=true

echo "Cleanup complete."
