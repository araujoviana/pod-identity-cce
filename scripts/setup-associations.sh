#!/usr/bin/env bash
set -euo pipefail

# Load .env from repo root if present
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/../.env"
if [[ -f "${ENV_FILE}" ]]; then
  set -a; source "${ENV_FILE}"; set +a
fi

CLUSTER_ID="${CCE_CLUSTER_ID:?Set CCE_CLUSTER_ID in .env or env var}"
PROJECT_ID="${HW_PROJECT_ID:?Set HW_PROJECT_ID env var}"
REGION="${HW_REGION:-la-south-2}"

echo "=== Creating Pod-Identity Associations ==="
echo "Cluster: ${CLUSTER_ID}"
echo "Project: ${PROJECT_ID}"
echo "Region:  ${REGION}"
echo ""

create_association() {
  local agency=$1
  local sa=$2
  local ns="test-pod-identity"

  echo "Creating association: agency=${agency}, sa=${sa}, namespace=${ns}"

  curl -s -X POST \
    "https://cce.${REGION}.myhuaweicloud.com/api/v3/projects/${PROJECT_ID}/clusters/${CLUSTER_ID}/pod-identity-associations" \
    -H "Content-Type: application/json" \
    -H "X-Auth-Token: ${HW_AUTH_TOKEN:?Set HW_AUTH_TOKEN}" \
    -d "{
            \"kind\": \"PodIdentityAssociation\",
            \"apiVersion\": \"v1\",
            \"metadata\": {
                \"name\": \"${sa}-assoc\"
            },
            \"spec\": {
                \"agencyName\": \"${agency}\",
                \"serviceAccountName\": \"${sa}\",
                \"namespace\": \"${ns}\"
            }
        }"

  echo ""
  echo "Waiting 15s for association to take effect..."
  sleep 15
}

create_association "cce-pod-identity-test" "sa-pod-identity-test"
create_association "cce-pod-identity-readonly" "sa-pod-identity-readonly"

echo ""
echo "=== Associations created ==="
echo ""
echo "IMPORTANT: Ensure the IAM agencies exist before running this script."
echo "  Agency 'cce-pod-identity-test':     Type=CloudService, Target=op_svc_cce"
echo "  Agency 'cce-pod-identity-readonly': Type=CloudService, Target=op_svc_cce"
