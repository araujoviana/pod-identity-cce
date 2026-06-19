package injection

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetInfo_Success(t *testing.T) {
	tmp, err := os.CreateTemp("", "token-*")
	require.NoError(t, err)
	defer os.Remove(tmp.Name())
	tmp.Close()

	os.Setenv(EnvCredentialsURI, "http://169.254.170.23:3230/v1/credentials")
	os.Setenv(EnvAuthorizationToken, tmp.Name())
	defer os.Unsetenv(EnvCredentialsURI)
	defer os.Unsetenv(EnvAuthorizationToken)

	info, err := GetInfo()
	require.NoError(t, err)
	assert.Equal(t, "http://169.254.170.23:3230/v1/credentials", info.CredentialsURI)
	assert.Equal(t, tmp.Name(), info.AuthorizationToken)
}

func TestGetInfo_MissingCredentialsURI(t *testing.T) {
	os.Unsetenv(EnvCredentialsURI)
	os.Setenv(EnvAuthorizationToken, "/some/token")
	defer os.Unsetenv(EnvAuthorizationToken)

	_, err := GetInfo()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), EnvCredentialsURI)
}

func TestGetInfo_MissingTokenEnvVar(t *testing.T) {
	os.Setenv(EnvCredentialsURI, "http://169.254.170.23:3230/v1/credentials")
	os.Unsetenv(EnvAuthorizationToken)
	defer os.Unsetenv(EnvCredentialsURI)

	_, err := GetInfo()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), EnvAuthorizationToken)
}

func TestGetInfo_TokenFileNotOnDisk(t *testing.T) {
	os.Setenv(EnvCredentialsURI, "http://169.254.170.23:3230/v1/credentials")
	os.Setenv(EnvAuthorizationToken, "/nonexistent/token/file")
	defer os.Unsetenv(EnvCredentialsURI)
	defer os.Unsetenv(EnvAuthorizationToken)

	_, err := GetInfo()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not accessible")
}

func TestGetInfo_BothMissing(t *testing.T) {
	os.Unsetenv(EnvCredentialsURI)
	os.Unsetenv(EnvAuthorizationToken)

	_, err := GetInfo()
	assert.Error(t, err)
}
