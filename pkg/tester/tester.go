// Package tester is a minimal test runner for in-pod validation.
// It collects named test functions, times each one, and prints a results table.
// It is not a replacement for go test — it exists because these checks run
// inside a Kubernetes Job where go test isn't available.
package tester

import (
	"time"
)

type TestFunc func() Result

type Runner struct {
	tests map[string]TestFunc
	order []string
}

func NewRunner() *Runner {
	return &Runner{
		tests: make(map[string]TestFunc),
	}
}

func (r *Runner) Add(name string, fn TestFunc) {
	r.tests[name] = fn
	r.order = append(r.order, name)
}

func (r *Runner) Run() *Results {
	results := &Results{}
	for _, name := range r.order {
		fn, ok := r.tests[name]
		if !ok {
			results.Add(FailResult(name, "test function not found"))
			continue
		}
		start := time.Now()
		result := fn()
		result.Duration = time.Since(start)
		results.Add(result)
	}
	return results
}
