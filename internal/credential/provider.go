// Package credential handles Huawei Cloud credential retrieval via pod identity.
package credential

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider"
)

// GetCredentials fetches temporary region-scoped credentials (AK/SK/SecurityToken).
func GetCredentials() (auth.ICredential, error) {
	return provider.BasicCredentialPodIdentityProvider().GetCredentials()
}

// GetGlobalCredentials fetches temporary credentials for global-scope services (e.g., IAM).
func GetGlobalCredentials() (auth.ICredential, error) {
	return provider.GlobalCredentialPodIdentityProvider().GetCredentials()
}

// GetCredentialsFromChain resolves credentials via env -> profile -> metadata -> pod-identity.
func GetCredentialsFromChain() (auth.ICredential, error) {
	return provider.BasicCredentialProviderChain().GetCredentials()
}
