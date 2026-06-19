// Package credential wraps the Huawei Cloud Go SDK's pod-identity credential
// providers.
//
// Credential flow:
//  1. SDK reads HC_CONTAINER_CREDENTIALS_FULL_URI (agent endpoint) and
//     HC_CONTAINER_AUTHORIZATION_TOKEN_FILE (SA token path) from the environment
//  2. SDK POSTs the SA token to the node-local agent at 169.254.170.23:3230
//  3. Agent validates the token against the Kubernetes API and the IAM association
//  4. Agent returns temporary AK/SK/SecurityToken (valid ~2.5-3h)
//  5. SDK caches the token and refreshes it automatically before expiry
//
// The credentials are scoped to the IAM agency bound to the pod's ServiceAccount
// via a pod-identity association in CCE. Different SAs get different permissions.
package credential

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider"
)

// GetCredentials obtains temporary credentials scoped to a single region.
// Use this for most Huawei Cloud services: ECS, VPC, OBS, CCE, SWR, etc.
func GetCredentials() (auth.ICredential, error) {
	return provider.BasicCredentialPodIdentityProvider().GetCredentials()
}

// GetGlobalCredentials obtains temporary credentials for global-scope APIs.
// Use this for IAM and other services accessed via iam.myhuaweicloud.com
// rather than a regional endpoint.
func GetGlobalCredentials() (auth.ICredential, error) {
	return provider.GlobalCredentialPodIdentityProvider().GetCredentials()
}

// GetCredentialsFromChain resolves credentials using the SDK's full provider chain.
// Sources are tried in order: environment variables → credentials file
// (~/.huaweicloud/credentials) → EC2-style metadata endpoint → pod identity.
//
// Pod identity is last in the chain, so this works correctly in both local
// development (where env vars or a credentials file may be present) and in
// production pods (where pod identity is the only source).
func GetCredentialsFromChain() (auth.ICredential, error) {
	return provider.BasicCredentialProviderChain().GetCredentials()
}
