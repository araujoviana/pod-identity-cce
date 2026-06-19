// Package injection reads the environment variables that CCE's pod-identity
// controller injects at pod creation time.
//
// How CCE injection works:
//  1. Namespace gets label pod-identity.cce.io/injection: "on"
//  2. When a pod is created in that namespace, CCE's admission webhook fires
//  3. The webhook injects two env vars and mounts a projected ServiceAccount token
//
// This package does NOT authenticate — it only surfaces what the control plane
// provided. Authentication happens later when the SDK exchanges the SA token
// for temporary AK/SK credentials.
package injection

import (
	"fmt"
	"os"
)

const (
	// EnvCredentialsURI is the endpoint of the pod-identity agent running on the node.
	// CCE sets this to http://169.254.170.23:3230/v1/credentials — a link-local
	// address only reachable from within the node, never from outside the cluster.
	EnvCredentialsURI = "HC_CONTAINER_CREDENTIALS_FULL_URI"

	// EnvAuthorizationToken is the path to the projected ServiceAccount token file.
	// The SDK presents this file's content to the agent to prove the pod's identity.
	// The token is scoped to this specific SA and expires every 24h (auto-rotated by kubelet).
	EnvAuthorizationToken = "HC_CONTAINER_AUTHORIZATION_TOKEN_FILE"
)

// InjectionInfo holds the values CCE injected into the pod at creation time.
type InjectionInfo struct {
	CredentialsURI     string
	AuthorizationToken string
}

// GetInfo returns the injection values from environment variables.
//
// Returns an error if either variable is missing (injection not active) or if
// the token file doesn't exist on disk (volume mount failed). Either condition
// means the pod cannot obtain pod-identity credentials.
func GetInfo() (*InjectionInfo, error) {
	uri := os.Getenv(EnvCredentialsURI)
	if uri == "" {
		return nil, fmt.Errorf("%s not set — check that the namespace has label pod-identity.cce.io/injection: \"on\"", EnvCredentialsURI)
	}

	tokenFile := os.Getenv(EnvAuthorizationToken)
	if tokenFile == "" {
		return nil, fmt.Errorf("%s not set — pod-identity injection incomplete", EnvAuthorizationToken)
	}

	if _, err := os.Stat(tokenFile); err != nil {
		return nil, fmt.Errorf("token file %s not accessible: %w", tokenFile, err)
	}

	return &InjectionInfo{
		CredentialsURI:     uri,
		AuthorizationToken: tokenFile,
	}, nil
}
