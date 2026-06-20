# Pod Identity CCE

Test suite for Huawei Cloud CCE Pod-Identity, providing pod-level IAM permissions by associating IAM agencies with Kubernetes ServiceAccounts.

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

- CCE cluster v1.28.15-r80+
- Go 1.25+
- Docker
- kubectl configured for CCE cluster
- IAM agency created in Huawei Cloud console

### 1. Build

```bash
make build
make test
make docker-build
```

### 2. Push to SWR

```bash
docker login -u <region>@<tenant-domain> swr.<region>.myhuaweicloud.com
docker tag pod-identity-tester:latest swr.<region>.myhuaweicloud.com/<org>/pod-identity-tester:latest
docker push swr.<region>.myhuaweicloud.com/<org>/pod-identity-tester:latest
```

### 3. Create IAM Agency

Create an IAM agency in the console:
- Name: `cce-pod-identity-test`
- Type: Cloud Service
- Target: `op_svc_cce`
- Permissions: e.g., OBS OperateAccess, ECS ReadOnlyAccess

### 4. Create Pod-Identity Association

Fill in `.env`:

```bash
# .env
HW_IAM_USERNAME=your-username
HW_IAM_PASSWORD=your-password
HW_IAM_DOMAIN=your-account-name
```

Fetch token and run association script:

```bash
bash scripts/get-token.sh
bash scripts/setup-associations.sh
```

### 5. Deploy and Test

```bash
./scripts/deploy.sh
./scripts/run-tests.sh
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
│   └── install/                        # Third-party component installers
├── Dockerfile
├── Makefile
└── go.mod
```

## Environment Variables

### Auto-injected by CCE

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

CCE Pod Identity requires CCE v1.28.15-r80 or later. Both standard and Turbo clusters are supported. Refer to official documentation for a full list of compatible versions and constraints.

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
