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
	"os"
	"strings"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth"
	ecs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2"
	ecsModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
	ecsRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/region"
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

// testECSAccess uses the pod identity credentials to call the ECS API and list
// servers in the configured region. A successful response proves the temporary
// credentials are valid and carry the IAM agency's ECS ReadOnlyAccess permissions.
func testECSAccess() tester.Result {
	cred, err := credential.GetCredentials()
	if err != nil {
		return tester.FailResult("ecs-api", fmt.Sprintf("failed to get credentials: %v", err))
	}

	if bc, ok := cred.(*auth.BasicCredentials); ok {
		if bc.ProjectId == "" {
			bc.ProjectId = os.Getenv("HW_PROJECT_ID")
		}
	}

	hwRegion := os.Getenv("HW_REGION")
	if hwRegion == "" {
		hwRegion = "sa-brazil-1"
	}

	httpClient, buildErr := ecs.EcsClientBuilder().
		WithRegion(ecsRegion.ValueOf(hwRegion)).
		WithCredential(cred).
		SafeBuild()
	if buildErr != nil {
		return tester.FailResult("ecs-api", fmt.Sprintf("ECS client build failed: %v", buildErr))
	}
	client := ecs.NewEcsClient(httpClient)

	response, err := client.ListServersDetails(&ecsModel.ListServersDetailsRequest{})
	if err != nil {
		return tester.FailResult("ecs-api", fmt.Sprintf("ECS ListServers failed: %v", err))
	}

	servers := *response.Servers
	names := make([]string, 0, len(servers))
	for _, s := range servers {
		names = append(names, s.Name)
	}

	return tester.PassResult("ecs-api", fmt.Sprintf(
		"listed %d ECS server(s) in %s using pod identity credentials: [%s]",
		len(servers), hwRegion, strings.Join(names, ", "),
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
