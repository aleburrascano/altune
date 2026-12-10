package service

import (
	"altune/api/overseer/internal/domain"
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
	History []domain.Signal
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

func securityHealth(last *suiteResult) (domain.Severity, string) {
	if last == nil || last.total() == 0 {
		return domain.SeverityWarn, "no self-test run yet"
	}
	failing, unreached := last.failing(), last.unreached()
	switch {
	case failing > 0:
		return domain.SeverityCritical, fmt.Sprintf("regression detected — %d of %d self-tests failing", failing, last.total())
	case unreached > 0:
		return domain.SeverityWarn, fmt.Sprintf("partial run — %d of %d self-tests reached", last.total()-unreached, last.total())
	default:
		return domain.SeverityOK, fmt.Sprintf("all defenses held — %d/%d self-tests passed", last.passed(), last.total())
	}
}

func shorten(s string) string {
	if len(s) > maxErrLen {
		return s[:maxErrLen] + "…"
	}
	return s
}

func summarySignal(res suiteResult) domain.Signal {
	return domain.Signal{
		At:   res.at,
		Kind: "selftest",
		Text: fmt.Sprintf("security self-test %d/%d passed", res.passed(), res.total()),
	}
}

func (SecurityData) IsBucketData() {}
