package main

// tests.go — validation functions for the pod-identity test suite.
//
// Each function is a self-contained check that calls into the functional
// packages (internal/credential, internal/injection) and wraps the result
// in a tester.Result for the runner to display.
//
// To add a new test: write a function with signature `func() tester.Result`
// and register it in main.go with runner.Add("name", theFunction).

import (
	"fmt"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	"github.com/pod-identity-cce/internal/credential"
	"github.com/pod-identity-cce/internal/injection"
	"github.com/pod-identity-cce/pkg/tester"
)

// testInjection checks that CCE's admission webhook ran for this pod.
// If this fails, either the namespace is missing the injection label or
// the pod was created before the label was applied.
func testInjection() tester.Result {
	info, err := injection.GetInfo()
	if err != nil {
		return tester.FailResult("injection", err.Error())
	}
	return tester.PassResult("injection", fmt.Sprintf(
		"injection verified: URI=%s, TokenFile=%s",
		info.CredentialsURI, info.AuthorizationToken,
	))
}

// testCredential checks that the SDK can exchange the SA token for real
// temporary credentials. A non-empty AK proves the pod-identity agent
// responded and the IAM agency association is valid for this ServiceAccount.
func testCredential() tester.Result {
	cred, err := credential.GetCredentials()
	if err != nil {
		return tester.FailResult("credential", fmt.Sprintf("failed to obtain credentials: %v", err))
	}

	basic, ok := cred.(*auth.BasicCredentials)
	if !ok {
		return tester.FailResult("credential", "unexpected credential type returned by provider")
	}
	if basic.AK == "" || basic.SK == "" {
		return tester.FailResult("credential", "obtained credentials have empty AK or SK")
	}

	akPreview := basic.AK
	if len(akPreview) > 8 {
		akPreview = akPreview[:8]
	}
	return tester.PassResult("credential", fmt.Sprintf(
		"credentials obtained: AK=%s... (len=%d), SecurityToken present=%v",
		akPreview, len(basic.AK), basic.SecurityToken != "",
	))
}

// testProviderChain checks that the SDK's credential chain resolves to pod
// identity when no higher-priority sources (env vars, credentials file) are
// present. This mirrors how a real application would configure its SDK client.
func testProviderChain() tester.Result {
	cred, err := credential.GetCredentialsFromChain()
	if err != nil {
		return tester.FailResult("provider-chain", fmt.Sprintf("provider chain failed: %v", err))
	}

	basic, ok := cred.(*auth.BasicCredentials)
	if !ok {
		return tester.FailResult("provider-chain", "chain returned unexpected credential type")
	}
	if basic.AK == "" {
		return tester.FailResult("provider-chain", "chain returned empty AK")
	}

	return tester.PassResult("provider-chain", "credential provider chain resolved pod identity credentials")
}
