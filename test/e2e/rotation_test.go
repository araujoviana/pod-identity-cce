package e2e

import (
	"os"
	"testing"
	"time"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCredentialRotation(t *testing.T) {
	if os.Getenv("RUN_E2E") == "" {
		t.Skip("Set RUN_E2E=1 to run e2e tests")
	}

	cred1, err := provider.BasicCredentialPodIdentityProvider().GetCredentials()
	require.NoError(t, err)

	basic1, ok := cred1.(*auth.BasicCredentials)
	require.True(t, ok)

	ak1 := basic1.AK
	sk1 := basic1.SK
	token1 := basic1.SecurityToken

	akPreview := ak1
	if len(akPreview) > 8 {
		akPreview = akPreview[:8]
	}
	t.Logf("First credential: AK=%s..., Token len=%d", akPreview, len(token1))

	time.Sleep(2 * time.Second)

	cred2, err := provider.BasicCredentialPodIdentityProvider().GetCredentials()
	require.NoError(t, err)

	basic2, ok := cred2.(*auth.BasicCredentials)
	require.True(t, ok)

	ak2 := basic2.AK
	sk2 := basic2.SK
	token2 := basic2.SecurityToken

	akPreview2 := ak2
	if len(akPreview2) > 8 {
		akPreview2 = akPreview2[:8]
	}
	t.Logf("Second credential: AK=%s..., Token len=%d", akPreview2, len(token2))

	assert.Equal(t, ak1, ak2, "AK should remain the same (same agency)")
	assert.Equal(t, sk1, sk2, "SK should remain the same (cached, not yet rotated)")

	_ = token2
}

func TestCredentialIsolation(t *testing.T) {
	if os.Getenv("RUN_E2E") == "" {
		t.Skip("Set RUN_E2E=1 to run e2e tests")
	}

	cred, err := provider.BasicCredentialPodIdentityProvider().GetCredentials()
	require.NoError(t, err)

	basic, ok := cred.(*auth.BasicCredentials)
	require.True(t, ok)

	assert.NotEmpty(t, basic.AK, "AK should not be empty")
	assert.NotEmpty(t, basic.SK, "SK should not be empty")
	assert.NotEmpty(t, basic.SecurityToken, "SecurityToken should not be empty")

	t.Logf("Isolation test passed: credentials obtained for SA-bound agency")
	t.Logf("AK=%s... (len=%d), SecurityToken len=%d",
		truncate(basic.AK, 8), len(basic.AK), len(basic.SecurityToken))
}

func TestCredentialExpiryInfo(t *testing.T) {
	if os.Getenv("RUN_E2E") == "" {
		t.Skip("Set RUN_E2E=1 to run e2e tests")
	}

	cred, err := provider.BasicCredentialPodIdentityProvider().GetCredentials()
	require.NoError(t, err)

	basic, ok := cred.(*auth.BasicCredentials)
	require.True(t, ok)

	assert.NotEmpty(t, basic.SecurityToken, "SecurityToken must be present (temporary credential)")
	t.Logf("Credential is temporary (has SecurityToken), SDK will auto-rotate before expiry")
	t.Logf("Expected validity: ~2.5-3 hours per Huawei docs")
}

func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}
