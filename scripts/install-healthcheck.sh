#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="test-pod-identity"
SERVICE_ACCOUNT="sa-pod-identity-test"

echo "=== Deploying Health Check Pod ==="

kubectl apply -n "$NAMESPACE" -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: health-check
spec:
  serviceAccountName: "$SERVICE_ACCOUNT"
  containers:
  - name: health-check
    image: alpine:latest
    command: ["sleep", "infinity"]
  tolerations:
  - key: "node.kubernetes.io/network-unavailable"
    operator: "Exists"
    effect: "NoSchedule"
  - key: "node.kubernetes.io/route-unreachable"
    operator: "Exists"
    effect: "NoSchedule"
EOF

echo "Health check pod deployed."
