package tester

import (
	"fmt"
	"strings"
	"time"
)

type Status string

const (
	Pass    Status = "PASS"
	Fail    Status = "FAIL"
	Skip    Status = "SKIP"
	Unknown Status = "UNKNOWN"
)

type Result struct {
	Name     string
	Status   Status
	Duration time.Duration
	Message  string
}

func PassResult(name, msg string) Result {
	return Result{Name: name, Status: Pass, Message: msg}
}

func FailResult(name, msg string) Result {
	return Result{Name: name, Status: Fail, Message: msg}
}

func SkipResult(name, msg string) Result {
	return Result{Name: name, Status: Skip, Message: msg}
}

type Results struct {
	Items []Result
}

func (r *Results) Add(result Result) {
	r.Items = append(r.Items, result)
}

func (r *Results) HasFailures() bool {
	for _, item := range r.Items {
		if item.Status == Fail {
			return true
		}
	}
	return false
}

func (r *Results) Print() {
	fmt.Println("\n=== Pod Identity Test Results ===")
	fmt.Printf("%-30s %-6s %-10s %s\n", "TEST", "STATUS", "DURATION", "MESSAGE")
	fmt.Println(strings.Repeat("-", 80))
	for _, item := range r.Items {
		fmt.Printf("%-30s %-6s %-10s %s\n", item.Name, item.Status, item.Duration.Round(time.Millisecond), item.Message)
	}
	fmt.Println(strings.Repeat("-", 80))
	passed := 0
	failed := 0
	skipped := 0
	for _, item := range r.Items {
		switch item.Status {
		case Pass:
			passed++
		case Fail:
			failed++
		case Skip:
			skipped++
		}
	}
	fmt.Printf("Total: %d | Passed: %d | Failed: %d | Skipped: %d\n", len(r.Items), passed, failed, skipped)
}
