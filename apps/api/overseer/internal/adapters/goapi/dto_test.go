package goapi_test

import (
	"altune/api/overseer/internal/adapters/goapi"
	"altune/api/overseer/internal/domain"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func recordedClient(t *testing.T, name string) *goapi.Client {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "recorded", name))
	if err != nil {
		t.Fatalf("read recorded response %s: %v", name, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c, err := goapi.New(srv.URL, domain.StaticTokenSource(testToken), goapi.ClientSettings{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestRecordedAcquisitionKeepsQueueJobsAndTools(t *testing.T) {
	got, err := recordedClient(t, "acquisition_busy.json").AdminAcquisition(t.Context())
	if err != nil {
		t.Fatalf("AdminAcquisition: %v", err)
	}

	if !got.QueueDepthKnown || got.OldestPendingAge != 4*time.Minute {
		t.Errorf("queue known = %v, oldest pending = %v, want true and 4m", got.QueueDepthKnown, got.OldestPendingAge)
	}
	if want := (domain.AcquisitionTools{YtDlp: true, Ffmpeg: true, Ffprobe: true, Fpcalc: false}); got.Tools != want {
		t.Errorf("tools = %+v, want %+v", got.Tools, want)
	}
	if len(got.Jobs) != 2 || len(got.Recent) != 1 {
		t.Fatalf("jobs = %d, recent = %d, want 2 and 1", len(got.Jobs), len(got.Recent))
	}
	running := got.Jobs[0]
	want := domain.AcquisitionJob{
		Track: "trk_001", Title: "Teardrop", Artist: "Massive Attack", Album: "Mezzanine",
		Source: "youtube", SourceURL: "https://www.youtube.com/watch?v=abc123", Provenance: "user-request",
		Stage: "download", State: "running",
		ScheduledAt: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC), Elapsed: 95 * time.Second,
	}
	if running != want {
		t.Errorf("running job = %+v, want %+v", running, want)
	}
	if failed := got.Recent[0]; failed.State != "failed" || failed.Reason != "no match" || failed.Elapsed != 61*time.Second {
		t.Errorf("recent job = %+v, want the failed no-match job after 61s", failed)
	}
}

func TestRecordedEvalKeepsTheErroredCount(t *testing.T) {
	got, err := recordedClient(t, "eval_errored.json").AdminEval(t.Context())
	if err != nil {
		t.Fatalf("AdminEval: %v", err)
	}
	if got.Errored != 3 {
		t.Errorf("Errored = %d, want 3", got.Errored)
	}
}

func TestRecordedSLOsKeepCadenceAndEvaluationTimes(t *testing.T) {
	got, err := recordedClient(t, "slos_lowered.json").AdminSLOs(t.Context())
	if err != nil {
		t.Fatalf("AdminSLOs: %v", err)
	}

	want := domain.SLOCadence{
		LastLive:         time.UnixMilli(1796205600000).UTC(),
		Lowered:          true,
		LiveInterval:     5 * time.Minute,
		SlowestQuery:     "q084",
		SlowestQueryTook: 4200 * time.Millisecond,
	}
	if !got.Cadence.LastLive.Equal(want.LastLive) || !got.Cadence.LastRollup.IsZero() || got.Cadence.Lowered != want.Lowered ||
		got.Cadence.LiveInterval != want.LiveInterval || got.Cadence.SlowestQuery != want.SlowestQuery ||
		got.Cadence.SlowestQueryTook != want.SlowestQueryTook {
		t.Errorf("cadence = %+v, want %+v with no rollup yet", got.Cadence, want)
	}
	if len(got.Statuses) != 1 || !got.Statuses[0].EvaluatedAt.Equal(time.UnixMilli(1796205540000).UTC()) {
		t.Errorf("statuses = %+v, want one evaluated at 1796205540000", got.Statuses)
	}
}
