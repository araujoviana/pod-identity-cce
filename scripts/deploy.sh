#!/usr/bin/env bash
set -euo pipefail

echo "=== Deploying Pod Identity Test Infrastructure ==="

kubectl apply -f deployments/base/namespace.yaml
sleep 2

kubectl apply -f deployments/base/serviceaccounts.yaml

echo ""
echo "Deploying test job..."
kubectl apply -f deployments/test-pods/test-pod.yaml

echo ""
echo "Pod status:"
kubectl get pods -n test-pod-identity
