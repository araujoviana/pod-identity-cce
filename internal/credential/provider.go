package credential

import (
	"fmt"
	"os"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider"
	"github.com/pod-identity-cce/pkg/tester"
)

func Validate() tester.Result {
	uri := os.Getenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	tokenFile := os.Getenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	if uri == "" {
		return tester.FailResult("credential", "HC_CONTAINER_CREDENTIALS_FULL_URI not set")
	}
	if tokenFile == "" {
		return tester.FailResult("credential", "HC_CONTAINER_AUTHORIZATION_TOKEN_FILE not set")
	}

	cred, err := GetPodIdentityCredentials()
	if err != nil {
		return tester.FailResult("credential", fmt.Sprintf("failed to obtain credentials: %v", err))
	}

	basic, ok := cred.(*auth.BasicCredentials)
	if !ok {
		return tester.FailResult("credential", "credentials are not BasicCredentials type")
	}

	if basic.AK == "" || basic.SK == "" {
		return tester.FailResult("credential", "obtained credentials have empty AK or SK")
	}

	akPreview := basic.AK
	if len(akPreview) > 8 {
		akPreview = akPreview[:8]
	}

	return tester.PassResult("credential", fmt.Sprintf("credentials obtained: AK=%s... (len=%d), SecurityToken present=%v",
		akPreview, len(basic.AK), basic.SecurityToken != ""))
}

func GetPodIdentityCredentials() (auth.ICredential, error) {
	p := provider.BasicCredentialPodIdentityProvider()
	return p.GetCredentials()
}

func GetGlobalPodIdentityCredentials() (auth.ICredential, error) {
	p := provider.GlobalCredentialPodIdentityProvider()
	return p.GetCredentials()
}

func ValidateProviderChain() tester.Result {
	chain := provider.BasicCredentialProviderChain()
	cred, err := chain.GetCredentials()
	if err != nil {
		return tester.FailResult("provider-chain", fmt.Sprintf("provider chain failed: %v", err))
	}

	basic, ok := cred.(*auth.BasicCredentials)
	if !ok {
		return tester.FailResult("provider-chain", "chain returned non-BasicCredentials")
	}

	if basic.AK == "" {
		return tester.FailResult("provider-chain", "chain returned empty AK")
	}

	return tester.PassResult("provider-chain", "credential provider chain resolved pod identity credentials")
}
