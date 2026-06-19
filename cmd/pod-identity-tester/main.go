// Pod Identity Tester — validates that CCE's pod-identity feature is working
// end-to-end inside a running pod.
//
// Controlled by the TEST_MODE environment variable:
//
//	injection  — verify CCE injected the required env vars into this pod
//	credential — verify injection + credential acquisition + provider chain
//	all        — run everything (default)
//
// Exits with code 1 if any test fails, so a Kubernetes Job marks itself Failed.
// Individual test logic lives in tests.go; credential/injection logic in internal/.
package main

import (
	"os"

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
		runner.Add("provider-chain", testProviderChain)
	}

	results := runner.Run()
	results.Print()

	if results.HasFailures() {
		os.Exit(1)
	}
}
