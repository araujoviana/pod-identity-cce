package credential

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCredentials_EnvVarsNotSet(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	_, err := GetCredentials()
	assert.Error(t, err)
}

func TestGetGlobalCredentials_EnvVarsNotSet(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	_, err := GetGlobalCredentials()
	assert.Error(t, err)
}

func TestGetCredentialsFromChain_NoSources(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")
	os.Unsetenv("HW_ACCESS_KEY")
	os.Unsetenv("HW_SECRET_KEY")

	_, err := GetCredentialsFromChain()
	assert.Error(t, err)
}
