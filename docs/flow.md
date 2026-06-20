# How It Works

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
