# Pod Identity CCE - Project Guide

## Overview
Testing Huawei Cloud CCE Pod-Identity feature. Go-based test pods verify injection, credential acquisition, rotation, and isolation.

## What Was Built

### Core Components
- **`cmd/pod-identity-tester/main.go`** — CLI entry point. Runs injection, credential, and provider-chain tests based on `TEST_MODE` env var.
- **`pkg/tester/`** — Test runner framework with PASS/FAIL/SKIP result types and formatted output.
- **`internal/injection/validator.go`** — Validates that CCE auto-injected `HC_CONTAINER_CREDENTIALS_FULL_URI` and `HC_CONTAINER_AUTHORIZATION_TOKEN_FILE` env vars, and that the token file exists on disk.
- **`internal/credential/provider.go`** — Wraps the Huawei Cloud Go SDK's `PodIdentityCredentialProvider` to obtain temporary AK/SK/SecurityToken. Also validates the provider chain (env → profile → metadata → pod-identity).
- **`test/e2e/e2e_test.go`** — End-to-end tests: BasicCredentials, GlobalCredentials, provider chain fallback. Requires `RUN_E2E=1`.
- **`test/e2e/rotation_test.go`** — Credential rotation, isolation, and expiry info tests. Requires `RUN_E2E=1`.

### Infrastructure
- **`deployments/base/namespace.yaml`** — Namespace `test-pod-identity` with `pod-identity.cce.io/injection: "on"` label.
- **`deployments/base/serviceaccounts.yaml`** — ServiceAccounts `sa-pod-identity-test` and `sa-pod-identity-readonly`.
- **`deployments/test-pods/test-pod.yaml`** — Job that runs the tester with all tests.
- **`Dockerfile`** — Multi-stage Go 1.25 build. Final image is ~19MB (Alpine-based).
- **`scripts/`** — setup-associations, deploy, run-tests, cleanup.

## Verified on CCE
- CCE Turbo v1.34 in la-south-2 (Santiago) — injection, credential, rotation all confirmed working.
- Pod identity injection confirmed: CCE auto-injects `HC_CONTAINER_CREDENTIALS_FULL_URI` and `HC_CONTAINER_AUTHORIZATION_TOKEN_FILE` env vars + `cce-pod-identity-token` projected volume when namespace has `pod-identity.cce.io/injection: "on"` label.
- Docker image in SWR: `swr.la-south-2.myhuaweicloud.com/pod-identity/pod-identity-tester:latest` (~19MB)

## Known CCE Turbo Quirk: `route-unreachable` Taint
CCE Turbo clusters running Yangtse CNI may leave a persistent `node.kubernetes.io/route-unreachable:NoSchedule` taint on all nodes even after networking is fully operational (`NetworkUnavailable: False`, `YangtseIsUp`). This is a CCE lifecycle artifact — the taint is set on node join and not always removed automatically.

**Fix**: Add this toleration to any user workload (already included in `test-pod.yaml`):
```yaml
tolerations:
- key: "node.kubernetes.io/route-unreachable"
  operator: "Exists"
  effect: "NoSchedule"
```

To patch existing system deployments that don't have it:
```bash
kubectl patch deployment <name> -n kube-system --type='json' \
  -p='[{"op":"add","path":"/spec/template/spec/tolerations/-","value":{"key":"node.kubernetes.io/route-unreachable","operator":"Exists","effect":"NoSchedule"}}]'
```

## Pod-Identity Architecture
1. IAM Agency (type=CloudService, target=op_svc_cce) → bound to ServiceAccount via Pod-Identity Association
2. Label `pod-identity.cce.io/injection: "on"` → CCE auto-injects env vars at pod creation
3. SDK `PodIdentityCredentialProvider` reads env vars → obtains temp AK/SK/SecurityToken from pod-identity-agent (169.254.170.23:3230)
4. Credentials auto-cached and rotated by SDK (validity ~2.5-3h)

## Auto-Injected Environment Variables (by CCE)
- `HC_CONTAINER_CREDENTIALS_FULL_URI` - Credential endpoint (http://169.254.170.23:3230/v1/credentials)
- `HC_CONTAINER_AUTHORIZATION_TOKEN_FILE` - SA token file path (/var/run/secrets/service.cce.pods/serviceaccount/cce-pod-identity-token)

## Configuration Environment Variables (user-set)
- `HW_REGION` - Huawei Cloud region (default: la-south-2)
- `HW_PROJECT_ID` - Project ID for API calls
- `TEST_MODE` - "injection", "credential", or "all" (default: "all")
- `RUN_E2E` - Set to "1" to enable e2e tests

## CCE Cluster Requirements
- Version: v1.28.15-r80, v1.29.15-r40, v1.30.14-r40, v1.31.14-r0, v1.32.9-r0, v1.33.7-r0, v1.34.2-r0 or later
- Both CCE standard and Turbo clusters supported
- Max 200 associations per cluster
- Association takes up to 15s to take effect

## IAM Agency Setup
Before deploying, create IAM agencies in Huawei Cloud console:
- Agency name: `cce-pod-identity-test`
  - Type: Cloud Service
  - Target: `op_svc_cce`
  - Permissions: as needed for testing (e.g., OBS OperateAccess, ECS ReadOnlyAccess)

Then create a Pod-Identity association binding the agency to the ServiceAccount:
```bash
export CCE_CLUSTER_ID=<your-cluster-id>
export HW_PROJECT_ID=<your-project-id>
export HW_AUTH_TOKEN=<your-iam-token>
./scripts/setup-associations.sh
```

## Image Pull Secret
CCE namespaces auto-create a `default-secret` of type `kubernetes.io/dockerconfigjson` for SWR access. The pod spec must reference it:
```yaml
imagePullSecrets:
- name: default-secret
```
Without this, cluster nodes pull anonymously and get `401 Unauthorized` from SWR.

## Commands
- `make build` - Build the tester binary
- `make test` - Run unit tests
- `make test-e2e` - Run e2e tests (requires CCE cluster with pod identity)
- `make docker-build` - Build Docker image
- `make deploy` - Deploy test pods to CCE
- `make run-e2e` - Deploy and run tests
- `make cleanup` - Remove test resources

## Go SDK Reference
- `github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider`
  - `BasicCredentialPodIdentityProvider()` - For region-scoped APIs
  - `GlobalCredentialPodIdentityProvider()` - For global APIs
  - `BasicCredentialProviderChain()` - Chain with PodIdentity as fallback (env → profile → metadata → pod-identity)

## Services Under Test (for future API-level testing)
| Service | Version | Huawei Cloud API |
|---------|---------|----------------|
| Loki | v3.7.2 | OBS |
| Dapr | v1.17.5 | DCS, DMS, OBS |
| FluentBit | v5.0.7 | LTS, OBS |
| KEDA | v2.19.0 | CES, DMS |
| Grafana Tempo | v3.0.2 | OBS |
| Grafana | v13.0.2 | LTS, CES, VPC |
| Health Check | internal | ECS, ELB, VPC |
