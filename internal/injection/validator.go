// Package injection verifies environment variables and token volumes
// injected by the CCE pod-identity controller.
package injection

import (
	"fmt"
	"os"
)

const (
	// EnvCredentialsURI is the pod-identity agent endpoint on the node.
	EnvCredentialsURI = "HC_CONTAINER_CREDENTIALS_FULL_URI"

	// EnvAuthorizationToken is the path to the projected ServiceAccount token.
	EnvAuthorizationToken = "HC_CONTAINER_AUTHORIZATION_TOKEN_FILE"
)

// InjectionInfo holds CCE-injected values.
type InjectionInfo struct {
	CredentialsURI     string
	AuthorizationToken string
}

// GetInfo retrieves injection values from environment.
// Returns error if variables are missing or token file is inaccessible.
func GetInfo() (*InjectionInfo, error) {
	uri := os.Getenv(EnvCredentialsURI)
	if uri == "" {
		return nil, fmt.Errorf("%s not set — check namespace label pod-identity.cce.io/injection: \"on\"", EnvCredentialsURI)
	}

	tokenFile := os.Getenv(EnvAuthorizationToken)
	if tokenFile == "" {
		return nil, fmt.Errorf("%s not set — injection incomplete", EnvAuthorizationToken)
	}

	if _, err := os.Stat(tokenFile); err != nil {
		return nil, fmt.Errorf("token file %s not accessible: %w", tokenFile, err)
	}

	return &InjectionInfo{
		CredentialsURI:     uri,
		AuthorizationToken: tokenFile,
	}, nil
}
