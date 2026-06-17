package credential

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate_MissingEnvVars(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	result := Validate()
	assert.Equal(t, "FAIL", string(result.Status))
}

func TestGetPodIdentityCredentials_EnvVarsNotSet(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	_, err := GetPodIdentityCredentials()
	assert.Error(t, err)
}

func TestGetGlobalPodIdentityCredentials_EnvVarsNotSet(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	_, err := GetGlobalPodIdentityCredentials()
	assert.Error(t, err)
}
