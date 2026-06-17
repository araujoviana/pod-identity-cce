package main

import (
	"os"

	"github.com/pod-identity-cce/internal/credential"
	"github.com/pod-identity-cce/internal/injection"
	"github.com/pod-identity-cce/pkg/tester"
)

func main() {
	mode := os.Getenv("TEST_MODE")
	if mode == "" {
		mode = "all"
	}

	runner := tester.NewRunner()

	if mode == "all" || mode == "injection" {
		runner.Add("injection", testInjection)
	}
	if mode == "all" || mode == "credential" {
		runner.Add("credential", testCredential)
	}
	if mode == "all" || mode == "credential" {
		runner.Add("provider-chain", testProviderChain)
	}

	results := runner.Run()
	results.Print()

	if results.HasFailures() {
		os.Exit(1)
	}
}

func testInjection() tester.Result {
	return injection.Validate()
}

func testCredential() tester.Result {
	return credential.Validate()
}

func testProviderChain() tester.Result {
	return credential.ValidateProviderChain()
}
