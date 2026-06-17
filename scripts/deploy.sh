#!/usr/bin/env bash
set -euo pipefail

echo "=== Deploying Pod Identity Test Infrastructure ==="

kubectl apply -f deployments/base/namespace.yaml
sleep 2

kubectl apply -f deployments/base/serviceaccounts.yaml

echo ""
echo "Deploying test pod..."
kubectl apply -f deployments/test-pods/test-pod.yaml

echo ""
echo "Waiting for pod to start..."
kubectl wait --for=condition=Ready pod/pod-identity-test -n test-pod-identity --timeout=60s || true

echo ""
echo "Pod status:"
kubectl get pods -n test-pod-identity
