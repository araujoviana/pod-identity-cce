package injection

import (
	"os"
	"testing"

	"github.com/pod-identity-cce/pkg/tester"
	"github.com/stretchr/testify/assert"
)

func TestValidate_WithValidEnvVars(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "token-*")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	os.Setenv("HC_CONTAINER_CREDENTIALS_FULL_URI", "http://169.254.170.23:3230/credential")
	os.Setenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE", tmpFile.Name())
	defer os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	defer os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	result := Validate()
	assert.Equal(t, tester.Pass, result.Status)
}

func TestValidate_MissingCredentialsURI(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Setenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE", "/var/run/secrets/cce-pod-identity/token")
	defer os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	result := Validate()
	assert.Equal(t, tester.Fail, result.Status)
	assert.Contains(t, result.Message, "HC_CONTAINER_CREDENTIALS_FULL_URI")
}

func TestValidate_MissingTokenFile(t *testing.T) {
	os.Setenv("HC_CONTAINER_CREDENTIALS_FULL_URI", "http://169.254.170.23:3230/credential")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")
	defer os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")

	result := Validate()
	assert.Equal(t, tester.Fail, result.Status)
	assert.Contains(t, result.Message, "HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")
}

func TestValidate_TokenFileNotExists(t *testing.T) {
	os.Setenv("HC_CONTAINER_CREDENTIALS_FULL_URI", "http://169.254.170.23:3230/credential")
	os.Setenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE", "/nonexistent/token/file")
	defer os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	defer os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	result := Validate()
	assert.Equal(t, tester.Fail, result.Status)
	assert.Contains(t, result.Message, "does not exist")
}

func TestGetInfo_Success(t *testing.T) {
	os.Setenv("HC_CONTAINER_CREDENTIALS_FULL_URI", "http://169.254.170.23:3230/credential")
	os.Setenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE", "/var/run/secrets/cce-pod-identity/token")
	defer os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	defer os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	info, err := GetInfo()
	assert.NoError(t, err)
	assert.Equal(t, "http://169.254.170.23:3230/credential", info.CredentialsURI)
	assert.Equal(t, "/var/run/secrets/cce-pod-identity/token", info.AuthorizationToken)
}

func TestGetInfo_MissingEnvVars(t *testing.T) {
	os.Unsetenv("HC_CONTAINER_CREDENTIALS_FULL_URI")
	os.Unsetenv("HC_CONTAINER_AUTHORIZATION_TOKEN_FILE")

	_, err := GetInfo()
	assert.Error(t, err)
}
