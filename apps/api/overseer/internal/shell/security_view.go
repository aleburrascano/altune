package shell

import (
	"altune/api/overseer/internal/core"
	"fmt"
	"time"
)

const maxErrLen = 200

type SecurityData struct {
	HasRun  bool
	Passed  int
	Total   int
	LastRun time.Time
	Checks  []CheckView
	History []core.Signal
}

type CheckView struct {
	Name    string
	Desc    string
	Reached bool
	Passed  bool
	Status  int
	Error   string
}

func suiteData(last *suiteResult) SecurityData {
	if last == nil {
		return SecurityData{}
	}
	checks := make([]CheckView, 0, len(last.results))
	for _, r := range last.results {
		cv := CheckView{Name: r.name, Desc: r.desc, Reached: r.reached(), Passed: r.passed, Status: r.status}
		if r.err != nil {
			cv.Error = shorten(r.err.Error())
		}
		checks = append(checks, cv)
	}
	return SecurityData{
		HasRun:  true,
		Passed:  last.passed(),
		Total:   last.total(),
		LastRun: last.at,
		Checks:  checks,
	}
}

func securityHealth(last *suiteResult) (core.Severity, string) {
	if last == nil || last.total() == 0 {
		return core.SeverityWarn, "no self-test run yet"
	}
	failing, unreached := last.failing(), last.unreached()
	switch {
	case failing > 0:
		return core.SeverityCritical, fmt.Sprintf("regression detected — %d of %d self-tests failing", failing, last.total())
	case unreached > 0:
		return core.SeverityWarn, fmt.Sprintf("partial run — %d of %d self-tests reached", last.total()-unreached, last.total())
	default:
		return core.SeverityOK, fmt.Sprintf("all defenses held — %d/%d self-tests passed", last.passed(), last.total())
	}
}

func shorten(s string) string {
	if len(s) > maxErrLen {
		return s[:maxErrLen] + "…"
	}
	return s
}

func summarySignal(res suiteResult) core.Signal {
	return core.Signal{
		At:   res.at,
		Kind: "selftest",
		Text: fmt.Sprintf("security self-test %d/%d passed", res.passed(), res.total()),
	}
}

func (SecurityData) IsBucketData() {}
