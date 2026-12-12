package handler_test

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

type fakeCoverage struct {
	gotSince, gotUntil time.Time
	gotDeadline        bool
	report             domain.CoverageReport
	err                error
}

func (f *fakeCoverage) Coverage(ctx context.Context, since, until time.Time) (domain.CoverageReport, error) {
	f.gotSince, f.gotUntil = since, until
	_, f.gotDeadline = ctx.Deadline()
	if f.err != nil {
		return domain.CoverageReport{}, f.err
	}
	report := f.report
	if report.Platforms == nil {
		report = domain.EmptyCoverage(since, until)
	}
	return report, nil
}

type coveragePlatformBody struct {
	Platform string `json:"platform"`
	Channels []struct {
		Channel    string `json:"channel"`
		Events     int64  `json:"events"`
		EventTypes int64  `json:"event_types"`
	} `json:"channels"`
	EventsTotal   int64            `json:"events_total"`
	RefusalsTotal int64            `json:"refusals_total"`
	Refusals      map[string]int64 `json:"refusals"`
}

type coverageBody struct {
	WindowHours int                    `json:"window_hours"`
	Since       time.Time              `json:"since"`
	Until       time.Time              `json:"until"`
	QueryMs     int64                  `json:"query_ms"`
	Platforms   []coveragePlatformBody `json:"platforms"`
}

func decodeCoverage(t *testing.T, body []byte) coverageBody {
	t.Helper()
	var got coverageBody
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return got
}

func TestCoverage_WithNoReaderAnswersTheFullShapeOfZeros(t *testing.T) {
	rec := serveRead(t, handler.Deps{}, "/telemetry/coverage")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	got := decodeCoverage(t, rec.Body.Bytes())
	if got.WindowHours != 24 {
		t.Errorf("window_hours = %d, want the default 24", got.WindowHours)
	}
	var order []string
	for _, p := range got.Platforms {
		order = append(order, p.Platform)
		if len(p.Channels) != 3 || len(p.Refusals) != 6 {
			t.Errorf("platform %s has %d channels and %d refusal keys, want 3 and 6", p.Platform, len(p.Channels), len(p.Refusals))
		}
		if p.EventsTotal != 0 || p.RefusalsTotal != 0 {
			t.Errorf("platform %s counts %d events and %d refusals with no reader, want 0 and 0", p.Platform, p.EventsTotal, p.RefusalsTotal)
		}
	}
	if want := []string{"web", "ios", "synthetic", "server", "other"}; len(order) != 5 || order[0] != want[0] || order[1] != want[1] || order[2] != want[2] || order[3] != want[3] || order[4] != want[4] {
		t.Errorf("platforms = %v, want %v", order, want)
	}
}

func TestCoverage_ReadsTheRequestedWindowUnderADeadlineAndReportsWhatTheReaderCounted(t *testing.T) {
	report := domain.EmptyCoverage(time.Time{}, time.Time{})
	report.QueryMs = 7
	report.AddEvents(domain.RefusalPlatformIOS, domain.RefusalChannelClient, 12, 4)
	report.AddRefusals(domain.RefusalPlatformIOS, domain.RefusalRateLimited, 3)
	reader := &fakeCoverage{report: report}

	rec := serveRead(t, handler.Deps{Coverage: reader}, "/telemetry/coverage?window_hours=6")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if got := reader.gotUntil.Sub(reader.gotSince); got != 6*time.Hour {
		t.Errorf("the reader was given a window of %v, want 6h", got)
	}
	if !reader.gotDeadline {
		t.Error("the reader's context carries no deadline")
	}
	got := decodeCoverage(t, rec.Body.Bytes())
	ios := got.Platforms[1]
	if got.WindowHours != 6 || got.QueryMs != 7 || ios.Platform != "ios" {
		t.Fatalf("response = %+v, want window 6, query_ms 7 and ios second", got)
	}
	if ios.EventsTotal != 12 || ios.RefusalsTotal != 3 || ios.Refusals["rate_limited"] != 3 {
		t.Errorf("ios = %+v, want 12 events and 3 rate_limited refusals", ios)
	}
	if client := ios.Channels[0]; client.Channel != "client_events" || client.Events != 12 || client.EventTypes != 4 {
		t.Errorf("ios first channel = %+v, want client_events with 12 events of 4 types", client)
	}
}

func TestCoverage_RefusesAWindowOutsideOneToOneHundredSixtyEightHours(t *testing.T) {
	for _, query := range []string{"window_hours=0", "window_hours=169", "window_hours=-1", "window_hours=abc"} {
		rec := serveRead(t, handler.Deps{Coverage: &fakeCoverage{}}, "/telemetry/coverage?"+query)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s answered %d, want 400", query, rec.Code)
		}
	}
	for _, query := range []string{"window_hours=1", "window_hours=168"} {
		rec := serveRead(t, handler.Deps{Coverage: &fakeCoverage{}}, "/telemetry/coverage?"+query)
		if rec.Code != http.StatusOK {
			t.Errorf("%s answered %d, want 200", query, rec.Code)
		}
	}
}

func TestCoverage_AFailingReaderIsAnErrorNotAnEmptyReport(t *testing.T) {
	rec := serveRead(t, handler.Deps{Coverage: &fakeCoverage{err: errors.New("db down")}}, "/telemetry/coverage")

	if rec.Code < http.StatusInternalServerError {
		t.Fatalf("status = %d, want a 5xx", rec.Code)
	}
}

func TestCoverage_ADeadlineIsReportedAsATimeout(t *testing.T) {
	rec := serveRead(t, handler.Deps{Coverage: &fakeCoverage{err: context.DeadlineExceeded}}, "/telemetry/coverage")

	if rec.Code == http.StatusOK || rec.Code == http.StatusInternalServerError {
		t.Fatalf("status = %d, want the timeout status", rec.Code)
	}
}
