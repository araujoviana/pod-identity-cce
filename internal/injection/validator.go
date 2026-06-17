package injection

import (
	"fmt"
	"os"

	"github.com/pod-identity-cce/pkg/tester"
)

const (
	EnvCredentialsURI     = "HC_CONTAINER_CREDENTIALS_FULL_URI"
	EnvAuthorizationToken = "HC_CONTAINER_AUTHORIZATION_TOKEN_FILE"
)

type InjectionInfo struct {
	CredentialsURI     string
	AuthorizationToken string
}

func Validate() tester.Result {
	uri := os.Getenv(EnvCredentialsURI)
	if uri == "" {
		return tester.FailResult("injection", fmt.Sprintf("%s env var not set - pod identity injection not active", EnvCredentialsURI))
	}

	tokenFile := os.Getenv(EnvAuthorizationToken)
	if tokenFile == "" {
		return tester.FailResult("injection", fmt.Sprintf("%s env var not set - pod identity injection not active", EnvAuthorizationToken))
	}

	if _, err := os.Stat(tokenFile); err != nil {
		return tester.FailResult("injection", fmt.Sprintf("token file %s does not exist or is not accessible: %v", tokenFile, err))
	}

	return tester.PassResult("injection", fmt.Sprintf("injection verified: URI=%s, TokenFile=%s", uri, tokenFile))
}

func GetInfo() (*InjectionInfo, error) {
	uri := os.Getenv(EnvCredentialsURI)
	tokenFile := os.Getenv(EnvAuthorizationToken)
	if uri == "" || tokenFile == "" {
		return nil, fmt.Errorf("pod identity injection env vars not set")
	}
	return &InjectionInfo{
		CredentialsURI:     uri,
		AuthorizationToken: tokenFile,
	}, nil
}
