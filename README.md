# Pod Identity CCE

Test suite for [Huawei Cloud CCE Pod-Identity](https://support.huaweicloud.com/en-us/usermanual-cce/cce_01_0336.html) — a pod-level fine-grained IAM permission solution that directly associates IAM agencies with Kubernetes ServiceAccounts.

## How It Works

```
┌─────────────┐    ┌──────────────┐    ┌───────────────────┐
│  IAM Agency  │───▶│  SA Binding  │───▶│  Pod gets temp    │
│  (delegation)│    │  (association)│    │  AK/SK/Token      │
└─────────────┘    └──────────────┘    └───────────────────┘
                                              │
                    ┌─────────────────────────┘
                    ▼
         ┌─────────────────────┐
         │  Namespace label:   │
         │  pod-identity.cce.io│
         │  /injection: "on"   │
         └─────────────────────┘
                    │
                    ▼  CCE auto-injects at pod creation
    ┌───────────────────────────────────────┐
    │  HC_CONTAINER_CREDENTIALS_FULL_URI    │
    │  HC_CONTAINER_AUTHORIZATION_TOKEN_FILE│
    │  + cce-pod-identity-token volume      │
    └───────────────────────────────────────┘
                    │
                    ▼  SDK reads env vars
    ┌───────────────────────────────────────┐
    │  PodIdentityCredentialProvider        │
    │  → POST SA token to 169.254.170.23   │
    │  → Receive temp AK/SK/SecurityToken  │
    │  → Auto-cache & rotate (~2.5-3h)     │
    └───────────────────────────────────────┘
```

## What Gets Tested

| Test | What it verifies |
|------|-----------------|
| **Injection** | CCE auto-injected `HC_CONTAINER_CREDENTIALS_FULL_URI` and `HC_CONTAINER_AUTHORIZATION_TOKEN_FILE` env vars, and the token file exists on disk |
| **Credential** | SDK `PodIdentityCredentialProvider` successfully obtains non-empty temporary AK/SK/SecurityToken |
| **Provider Chain** | `BasicCredentialProviderChain` (env → profile → metadata → pod-identity) resolves to pod identity credentials |
| **Global Credentials** | `GlobalCredentialPodIdentityProvider` works for global-scope APIs |
| **Rotation** | Credentials are cached and can be re-obtained; SDK auto-rotates before expiry |
| **Isolation** | Different ServiceAccounts get different permissions (different agencies) |

## Quick Start

### Prerequisites

- CCE cluster v1.28.15-r80+ (both standard and Turbo supported)
- Go 1.25+
- Docker
- kubectl configured for your CCE cluster
- IAM agency created in Huawei Cloud console

### 0. Connect to Your CCE Cluster

**Via Huawei Cloud Console:**
1. Open [CCE Console](https://console.huaweicloud.com/cce) → select your cluster
2. Click **"Connect"** (top-right) → download the kubeconfig file
3. Place it at `~/.kube/config` (or merge with an existing config)

**Via hcloud CLI:**
```bash
# Install hcloud CLI: https://support.huaweicloud.com/en-us/usermanual-hcli/hcli_01_015.html
hcloud CCE ShowClusterCert --cluster_id=<cluster-id> --project_id=<project-id> \
  | jq -r '.certificate' > ~/.kube/config
```

**Verify connection:**
```bash
kubectl get nodes
```

> **CCE Turbo note:** nodes may have a persistent `node.kubernetes.io/route-unreachable:NoSchedule` taint even when networking is healthy. This is a Yangtse CNI lifecycle artifact. All test pod specs in this repo already include the required toleration.

### 1. Build

```bash
make build
make test          # unit tests (should all pass)
make docker-build  # build ~19MB Alpine image
```

### 2. Push to SWR

```bash
docker login -u <region>@<tenant-domain> swr.<region>.myhuaweicloud.com
docker tag pod-identity-tester:latest swr.<region>.myhuaweicloud.com/<org>/pod-identity-tester:latest
docker push swr.<region>.myhuaweicloud.com/<org>/pod-identity-tester:latest
```

### 3. Create IAM Agency

In Huawei Cloud console, create an IAM agency:
- **Name:** `cce-pod-identity-test`
- **Type:** Cloud Service
- **Target:** `op_svc_cce`
- **Permissions:** as needed (e.g., OBS OperateAccess, ECS ReadOnlyAccess)

### 4. Create Pod-Identity Association

Fill in `.env` (never committed — already in `.gitignore`):

```bash
# .env
HW_IAM_USERNAME=your-username
HW_IAM_PASSWORD=your-password
HW_IAM_DOMAIN=your-account-name   # same as username for main accounts
```

Then fetch a token and run the association script:

```bash
bash scripts/get-token.sh          # fetches token, writes HW_AUTH_TOKEN into .env
bash scripts/setup-associations.sh # creates SA → agency bindings in CCE
```

### 5. Deploy & Test

```bash
./scripts/deploy.sh       # deploy namespace, SAs, and test job
./scripts/run-tests.sh    # wait for completion and show results
```

Or manually:

```bash
kubectl apply -f deployments/base/
kubectl apply -f deployments/test-pods/
kubectl logs job/pod-identity-test -n test-pod-identity
```

### 6. Cleanup

```bash
./scripts/cleanup.sh
```

## Project Structure

```
pod-identity-cce/
├── cmd/pod-identity-tester/main.go     # CLI entry point
├── internal/
│   ├── credential/provider.go          # Pod identity credential validation
│   └── injection/validator.go          # Env var + token file injection check
├── pkg/tester/
│   ├── tester.go                       # Test runner
│   └── result.go                       # PASS/FAIL/SKIP results
├── test/e2e/
│   ├── e2e_test.go                     # Full lifecycle e2e tests
│   └── rotation_test.go               # Credential rotation + isolation
├── deployments/
│   ├── base/                           # Namespace + ServiceAccounts
│   └── test-pods/test-pod.yaml         # Test job manifest
├── scripts/                            # setup, deploy, run, cleanup
├── Dockerfile                          # Multi-stage Go 1.25 → Alpine
├── Makefile
└── go.mod
```

## Environment Variables

### Auto-injected by CCE (don't set these yourself)

| Variable | Value |
|----------|-------|
| `HC_CONTAINER_CREDENTIALS_FULL_URI` | `http://169.254.170.23:3230/v1/credentials` |
| `HC_CONTAINER_AUTHORIZATION_TOKEN_FILE` | `/var/run/secrets/service.cce.pods/serviceaccount/cce-pod-identity-token` |

### User-configured

| Variable | Default | Description |
|----------|---------|-------------|
| `TEST_MODE` | `all` | `injection`, `credential`, or `all` |
| `HW_REGION` | `la-south-2` | Huawei Cloud region |
| `HW_PROJECT_ID` | — | Project ID for API calls |
| `RUN_E2E` | — | Set to `1` to enable e2e tests |

## CCE Cluster Requirements

- **Version:** v1.28.15-r80, v1.29.15-r40, v1.30.14-r40, v1.31.14-r0, v1.32.9-r0, v1.33.7-r0, v1.34.2-r0 or later
- **Type:** Both CCE standard and Turbo clusters supported
- **Associations:** Max 200 per cluster; takes ~15s to take effect
- **Credential validity:** ~2.5-3 hours (auto-rotated by SDK)

## Services Targeted for Future API-Level Testing

| Service | Version | Huawei Cloud API |
|---------|---------|----------------|
| Loki | v3.7.2 | OBS |
| Dapr | v1.17.5 | DCS, DMS, OBS |
| FluentBit | v5.0.7 | LTS, OBS |
| KEDA | v2.19.0 | CES, DMS |
| Grafana Tempo | v3.0.2 | OBS |
| Grafana | v13.0.2 | LTS, CES, VPC |
| Health Check | internal | ECS, ELB, VPC |

## Go SDK

Uses [huaweicloud-sdk-go-v3](https://github.com/huaweicloud/huaweicloud-sdk-go-v3) built-in pod identity support:

```go
import "github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider"

// Region-scoped APIs (OBS, ECS, VPC, etc.)
cred, _ := provider.BasicCredentialPodIdentityProvider().GetCredentials()

// Global APIs (IAM, etc.)
cred, _ := provider.GlobalCredentialPodIdentityProvider().GetCredentials()

// Provider chain: env → profile → metadata → pod-identity
cred, _ := provider.BasicCredentialProviderChain().GetCredentials()
```

## License

[MIT](LICENSE)
