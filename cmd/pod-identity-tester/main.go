// Main entry point for the in-pod tester.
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
		runner.Add("ecs-api", testECSAccess)
	}

	results := runner.Run()
	results.Print()

	if results.HasFailures() {
		os.Exit(1)
	}
}
