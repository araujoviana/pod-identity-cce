#!/usr/bin/env bash
# Fetches a Huawei Cloud IAM token and writes it into .env
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/../.env"

if [[ -f "${ENV_FILE}" ]]; then
  set -a; source "${ENV_FILE}"; set +a
fi

IAM_USERNAME="${HW_IAM_USERNAME:?Set HW_IAM_USERNAME (your Huawei Cloud account username)}"
IAM_PASSWORD="${HW_IAM_PASSWORD:?Set HW_IAM_PASSWORD (your Huawei Cloud account password)}"
IAM_DOMAIN="${HW_IAM_DOMAIN:-${IAM_USERNAME}}"   # domain name = account name for sub-users
IAM_ENDPOINT="${HW_IAM_ENDPOINT:-iam.myhuaweicloud.com}"

echo "Fetching IAM token for user '${IAM_USERNAME}' (domain: ${IAM_DOMAIN})..."

RESPONSE=$(curl -si -X POST "https://${IAM_ENDPOINT}/v3/auth/tokens" \
  -H "Content-Type: application/json" \
  -d "{
    \"auth\": {
      \"identity\": {
        \"methods\": [\"password\"],
        \"password\": {
          \"user\": {
            \"name\": \"${IAM_USERNAME}\",
            \"password\": \"${IAM_PASSWORD}\",
            \"domain\": { \"name\": \"${IAM_DOMAIN}\" }
          }
        }
      },
      \"scope\": {
        \"project\": { \"id\": \"${HW_PROJECT_ID:?Set HW_PROJECT_ID in .env}\" }
      }
    }
  }")

TOKEN=$(echo "${RESPONSE}" | grep -i "^x-subject-token:" | tr -d '\r' | awk '{print $2}')

if [[ -z "${TOKEN}" ]]; then
  echo "Failed to get token. Response:"
  echo "${RESPONSE}" | tail -5
  exit 1
fi

echo "Token obtained (valid ~24h)."

# Write back into .env
if grep -q "^HW_AUTH_TOKEN=" "${ENV_FILE}"; then
  sed -i "s|^HW_AUTH_TOKEN=.*|HW_AUTH_TOKEN=${TOKEN}|" "${ENV_FILE}"
else
  echo "HW_AUTH_TOKEN=${TOKEN}" >> "${ENV_FILE}"
fi

echo "Written to ${ENV_FILE}"
