#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
JOB_NAME="pod-identity-test"

echo "=== Running Pod Identity Tests ==="

echo "Waiting for job to complete (timeout: 5m)..."
kubectl wait --for=condition=complete job/"${JOB_NAME}" -n "${NAMESPACE}" --timeout=300s 2>/dev/null || {
    # Check if it failed rather than timed out
    FAILED=$(kubectl get job "${JOB_NAME}" -n "${NAMESPACE}" -o jsonpath='{.status.failed}' 2>/dev/null || echo "0")
    if [[ "${FAILED}" -gt 0 ]]; then
        echo "Job failed. Logs:"
    else
        echo "Job timed out. Logs so far:"
    fi
    kubectl logs -n "${NAMESPACE}" -l "job-name=${JOB_NAME}" --tail=100
    exit 1
}

echo ""
echo "=== Test Output ==="
kubectl logs -n "${NAMESPACE}" -l "job-name=${JOB_NAME}"

echo ""
echo "=== Tests Complete ==="
