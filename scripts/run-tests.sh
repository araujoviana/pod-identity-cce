#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
POD_NAME="pod-identity-test"

echo "=== Running Pod Identity Tests ==="

kubectl wait --for=condition=Ready pod/"${POD_NAME}" -n "${NAMESPACE}" --timeout=60s 2>/dev/null || {
    echo "Pod not ready. Current status:"
    kubectl get pod "${POD_NAME}" -n "${NAMESPACE}"
    echo ""
    echo "Pod events:"
    kubectl get events -n "${NAMESPACE}" --sort-by='.lastTimestamp'
    exit 1
}

echo "Waiting for pod to complete..."
kubectl wait --for=condition=Succeeded pod/"${POD_NAME}" -n "${NAMESPACE}" --timeout=120s 2>/dev/null || {
    echo "Pod did not succeed. Status:"
    kubectl get pod "${POD_NAME}" -n "${NAMESPACE}"
    echo ""
    echo "Pod logs:"
    kubectl logs "${POD_NAME}" -n "${NAMESPACE}" --tail=100
    exit 1
}

echo ""
echo "=== Test Output ==="
kubectl logs "${POD_NAME}" -n "${NAMESPACE}"

echo ""
echo "=== Tests Complete ==="
