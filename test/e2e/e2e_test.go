package e2e

import (
	"os"
	"testing"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider"
	"github.com/pod-identity-cce/internal/injection"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPodIdentityE2E(t *testing.T) {
	if os.Getenv("RUN_E2E") == "" {
		t.Skip("Set RUN_E2E=1 to run e2e tests")
	}

	t.Run("injection_env_vars", func(t *testing.T) {
		info, err := injection.GetInfo()
		require.NoError(t, err, "CCE should have injected pod-identity env vars into this pod")
		assert.NotEmpty(t, info.CredentialsURI)
		assert.NotEmpty(t, info.AuthorizationToken)
	})

	t.Run("credential_acquisition", func(t *testing.T) {
		cred, err := provider.BasicCredentialPodIdentityProvider().GetCredentials()
		require.NoError(t, err)

		basic, ok := cred.(*auth.BasicCredentials)
		require.True(t, ok, "expected BasicCredentials")

		assert.NotEmpty(t, basic.AK, "AK should not be empty")
		assert.NotEmpty(t, basic.SK, "SK should not be empty")
		assert.NotEmpty(t, basic.SecurityToken, "SecurityToken should not be empty")
	})

	t.Run("global_credential_acquisition", func(t *testing.T) {
		cred, err := provider.GlobalCredentialPodIdentityProvider().GetCredentials()
		require.NoError(t, err)

		global, ok := cred.(*auth.GlobalCredentials)
		require.True(t, ok, "expected GlobalCredentials")

		assert.NotEmpty(t, global.AK, "AK should not be empty")
		assert.NotEmpty(t, global.SK, "SK should not be empty")
	})

	t.Run("provider_chain_fallback", func(t *testing.T) {
		chain := provider.BasicCredentialProviderChain()
		cred, err := chain.GetCredentials()
		require.NoError(t, err, "provider chain should find pod identity credentials")
		require.NotNil(t, cred)
	})

	t.Run("global_provider_chain_fallback", func(t *testing.T) {
		chain := provider.GlobalCredentialProviderChain()
		cred, err := chain.GetCredentials()
		require.NoError(t, err, "global provider chain should find pod identity credentials")
		require.NotNil(t, cred)
	})
}
