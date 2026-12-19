package shell

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type AlertSources struct {
	DependencyHealth func(context.Context) core.DependencyHealth
	Coverage         ports.CoverageEvents
	Sessions         ports.SourceSessions
	Jobs             ports.JobHealthReader
	Requests         ports.RequestLatencyReader
	PostgresHealth   ports.PostgresHealthReader
	Clock            clock.Func
}

var ErrClockRequired = errors.New("alerts: Sources.Clock is required")

var ErrRequestsRequired = errors.New("alerts: Sources.Requests is required: the API error ratio is the symptom the page is for")

func AlertConditions(s AlertSources) ([]core.Condition, error) {
	if s.Clock == nil {
		return nil, ErrClockRequired
	}
	if s.Requests == nil {
		return nil, ErrRequestsRequired
	}
	gap, queryFailing := coverageConditions(s.Coverage, s.Clock)
	conditions := []core.Condition{
		apiErrorRatioCondition(s.Requests, s.Clock),
		dependencyCondition(s.DependencyHealth), gap, queryFailing,
		youTubeCookiesCondition(s.Sessions),
	}
	conditions = append(conditions, postgresConditions(s.PostgresHealth, s.Clock)...)
	for _, name := range s.Jobs.Alertable() {
		conditions = append(conditions, jobCondition(name, s.Jobs))
	}
	return conditions, nil
}

func dependencyCondition(health func(context.Context) core.DependencyHealth) core.Condition {
	return core.Condition{
		Key: "dependency_down",
		Eval: func(ctx context.Context) *core.Alert {
			h := health(ctx)
			if h.Healthy() {
				return nil
			}
			return &core.Alert{
				Title:    "altune dependency down",
				Message:  dependencyDownMessage(h),
				Severity: core.SeverityWatch,
			}
		},
	}
}

func dependencyDownMessage(h core.DependencyHealth) string {
	msg := "dependencies down:"
	for _, dep := range []struct {
		name   string
		status core.DepStatus
	}{{"db", h.DB}, {"redis", h.Redis}, {"auth", h.Auth}} {
		if dep.status == core.DepDown {
			msg += " " + dep.name
		}
	}
	return msg
}

const cookieDropInCommand = "cd ~/altune/apps/api && bash deploy/ops/cookie-jar-dir.sh <export>"

func youTubeCookiesCondition(sessions ports.SourceSessions) core.Condition {
	return core.Condition{
		Key: "youtube_cookies_signed_out",
		Eval: func(ctx context.Context) *core.Alert {
			since, signedOut := sessions.YouTubeSignedOutSince(ctx)
			if !signedOut {
				return nil
			}
			return &core.Alert{
				Title: "altune YouTube cookies expired",
				Message: fmt.Sprintf("YouTube has asked yt-dlp to sign in since %s, so YouTube downloads fail. "+
					"Export cookies.txt from a browser signed in to YouTube, copy it to the VM and run: %s",
					since.UTC().Format(time.RFC3339), cookieDropInCommand),
				Severity: core.SeverityWatch,
			}
		},
	}
}

const (
	coverageWindow                 = 24 * time.Hour
	coverageZeroResultThreshold    = 25
	coverageQueryFailureEscalation = 3
)

type coverageCheck struct {
	events   ports.CoverageEvents
	clock    clock.Func
	failures int
	last     *core.Alert
}

func coverageConditions(events ports.CoverageEvents, clk clock.Func) (gap, queryFailing core.Condition) {
	c := &coverageCheck{events: events, clock: clk}
	gap = core.Condition{Key: "coverage_zero_result", Eval: c.evalGap}
	queryFailing = core.Condition{Key: "coverage_query_failing", Eval: c.evalQueryFailing}
	return gap, queryFailing
}

func (c *coverageCheck) evalGap(ctx context.Context) *core.Alert {
	since := c.clock.UTC().Add(-coverageWindow)
	total, err := c.events.ZeroResultTotal(ctx, since)
	if err != nil {
		c.failures++
		slog.WarnContext(ctx, "coverage alert query failed", logging.KeyError, err, "consecutive_failures", c.failures)
		return c.last
	}
	c.failures = 0
	c.last = c.gapVerdict(ctx, since, total)
	return c.last
}

func (c *coverageCheck) gapVerdict(ctx context.Context, since time.Time, total int) *core.Alert {
	if total < coverageZeroResultThreshold {
		return nil
	}
	msg := fmt.Sprintf("zero-result searches in %dh: %d (threshold %d)", int(coverageWindow.Hours()), total, coverageZeroResultThreshold)
	if hits, found := c.events.TopNoResultQueryHits(ctx, since); found {
		msg += fmt.Sprintf("; top query hit %d times", hits)
	}
	return &core.Alert{
		Title:    "altune discovery coverage gap",
		Message:  msg,
		Severity: core.SeverityWatch,
	}
}

func (c *coverageCheck) evalQueryFailing(context.Context) *core.Alert {
	if c.failures < coverageQueryFailureEscalation {
		return nil
	}
	return &core.Alert{
		Title:    "altune coverage alert check failing",
		Message:  fmt.Sprintf("coverage-gap query failed %d consecutive times; gap status unknown", c.failures),
		Severity: core.SeverityWatch,
	}
}

const jobFailureEscalation = 3

func jobCondition(name string, jobs ports.JobHealthReader) core.Condition {
	return core.Condition{
		Key: "job_failing:" + name,
		Eval: func(context.Context) *core.Alert {
			state := jobs.State(name)
			if state.Disabled || state.ConsecutiveFailures < jobFailureEscalation {
				return nil
			}
			return &core.Alert{
				Title:    "altune background job failing",
				Message:  fmt.Sprintf("job %q failed %d consecutive runs", name, state.ConsecutiveFailures),
				Severity: core.SeverityWatch,
			}
		},
	}
}
