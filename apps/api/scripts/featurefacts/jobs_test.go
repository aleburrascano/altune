package main

import (
	"slices"
	"testing"
)

func TestJobNames_ReadsTheNameConstants(t *testing.T) {
	sources := writeTree(t, map[string]string{
		"app/internal/jobs/jobs.go": `package jobs

type Name string

const (
	EvalMeter  Name = "eval meter"
	AlertWatch Name = "alert monitor"
	Interval        = "not a job"
)
`,
		"app/internal/other/other.go": `package other

type Name string

const Stray Name = "stray"
`,
	})

	got := jobNames(sources)

	if want := []string{"alert monitor", "eval meter"}; !slices.Equal(got, want) {
		t.Errorf("jobs = %v, want %v", got, want)
	}
}
