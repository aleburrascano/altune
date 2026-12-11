package handler_test

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type fakeAcquisitionReader struct {
	status ports.DownloadStatusReport
}

func (f fakeAcquisitionReader) Status(_ context.Context) ports.DownloadStatusReport {
	return f.status
}

type fakeDiscographyReader struct {
	gotSince    time.Time
	gotGroupBy  ports.DiscographyGroupBy
	gotLimit    int
	gotDeadline time.Time
	cases       []ports.DiscographyCase
	suspect     ports.DiscographySuspectRate
}

func (f *fakeDiscographyReader) DiscographyQuality(ctx context.Context, since time.Time, groupBy ports.DiscographyGroupBy, limit int) ([]ports.DiscographyCase, error) {
	f.gotSince = since
	f.gotGroupBy = groupBy
	f.gotLimit = limit
	if deadline, ok := ctx.Deadline(); ok {
		f.gotDeadline = deadline
	}
	return f.cases, nil
}

func (f *fakeDiscographyReader) SuspectRate(_ context.Context, _ time.Time) (ports.DiscographySuspectRate, error) {
	return f.suspect, nil
}

const (
	qualityLatestN           = 200
	qualityQueryBudget       = 5 * time.Second
	defaultQualityWindowDays = 30
	maxQualityWindowDays     = 365
)

type acquisitionJob struct {
	TrackID   string `json:"track_id"`
	SourceURL string `json:"source_url"`
}

type acquisitionStatus struct {
	InFlight      int              `json:"in_flight"`
	Succeeded     uint64           `json:"succeeded"`
	QueueCapacity int              `json:"queue_capacity"`
	ActiveJobs    []acquisitionJob `json:"jobs"`
	Recent        []acquisitionJob `json:"recent"`
}

type discographyCase struct {
	ArtistRef      string         `json:"artist_ref"`
	ProviderCounts map[string]int `json:"provider_counts"`
}

type discographyQuality struct {
	WindowDays  int               `json:"window_days"`
	GroupBy     string            `json:"group_by"`
	Cases       []discographyCase `json:"cases"`
	SuspectRate float64           `json:"suspect_rate"`
}

type evalStatus struct {
	Enabled bool   `json:"enabled"`
	State   string `json:"state"`
}

func serveRead(t *testing.T, deps handler.Deps, path string) *httptest.ResponseRecorder {
	t.Helper()
	r := chi.NewRouter()
	observe(deps).Register(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return rec
}

type fakeSLOReport struct{ report domain.SLOReport }

func (f fakeSLOReport) SLOReport() domain.SLOReport { return f.report }

func sloReportFixture() domain.SLOReport {
	evaluated := time.UnixMilli(1796205600000).UTC()
	return domain.SLOReport{
		Evaluating: true, LiveInterval: time.Minute, SlowestQuery: "q084", SlowestQueryTook: 12 * time.Millisecond,
		LastLiveAt: evaluated, LastRollupAt: evaluated.Add(-30 * time.Minute),
		Statuses: []domain.SLOStatus{
			{
				Spec:   domain.SLOSpec{Name: "account-signin-1s", Feature: "account", Tier: "headline", Target: 0.95, WindowDays: 28},
				Counts: domain.WindowCounts{Good: 90, Total: 100}, Burn1h: 3, Burn24h: 1.5, State: domain.SLOStateBurning, EvaluatedAt: evaluated,
			},
			{
				Spec:  domain.SLOSpec{Name: "offline-save-eventually-ready", Feature: "offline", Tier: "headline", Target: 0.99, WindowDays: 28},
				State: domain.SLOStatePendingEvents,
			},
		},
	}
}

func TestContract_SLOsMatchesFixture(t *testing.T) {
	rec := serveRead(t, handler.Deps{SLOs: fakeSLOReport{report: sloReportFixture()}}, "/slos")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	assertMatchesFixture(t, "observe_slos.json", rec.Body.Bytes())
}

func decodeSLOs(t *testing.T, rec *httptest.ResponseRecorder) (evaluating bool, byName map[string]map[string]any) {
	t.Helper()
	var body struct {
		Evaluating bool             `json:"evaluating"`
		SLOs       []map[string]any `json:"slos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	byName = map[string]map[string]any{}
	for _, s := range body.SLOs {
		byName[s["name"].(string)] = s
	}
	return body.Evaluating, byName
}

func TestSLOs_WithTheFlagOffEverySLOIsListedAsNotEvaluatingOrPendingAndNothingRuns(t *testing.T) {
	rec := serveRead(t, handler.Deps{}, "/slos")

	evaluating, byName := decodeSLOs(t, rec)

	if rec.Code != http.StatusOK || evaluating {
		t.Fatalf("status = %d evaluating = %v, want 200 and not evaluating", rec.Code, evaluating)
	}
	if len(byName) != len(domain.SLOSpecs()) {
		t.Errorf("%d SLOs listed, want all %d generated ones", len(byName), len(domain.SLOSpecs()))
	}
	for name, s := range byName {
		if status := s["status"]; status != "not-evaluating" && status != "pending-events" {
			t.Errorf("%s status = %v, want not-evaluating or pending-events", name, status)
		}
		if s["attainment"] != nil || s["budget_remaining"] != nil {
			t.Errorf("%s reports an attainment without any count", name)
		}
	}
}

func TestSLOs_AStaleSLOIsReportedStaleWithItsLastCounts(t *testing.T) {
	report := sloReportFixture()
	report.Statuses[0].State = domain.SLOStateStale

	rec := serveRead(t, handler.Deps{SLOs: fakeSLOReport{report: report}}, "/slos")

	_, byName := decodeSLOs(t, rec)
	got := byName["account-signin-1s"]
	if got["status"] != "stale" || got["good"] != float64(90) || got["total"] != float64(100) {
		t.Errorf("status = %+v, want stale with 90 of 100 kept", got)
	}
	if got["attainment"] != 0.9 {
		t.Errorf("attainment = %v, want 0.9", got["attainment"])
	}
}

func TestReadsMetricsLive_ServesTheSource(t *testing.T) {
	rec := serveRead(t, handler.Deps{LiveMetrics: func() handler.LiveMetrics {
		return handler.LiveMetrics{"latency": map[string]any{"routes": map[string]any{}}}
	}}, "/metrics/live")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := got["latency"]; !ok {
		t.Errorf("body %s lacks latency", rec.Body.String())
	}
}

func TestReadsMetricsLive_NilSourceAnswersEmptyObject(t *testing.T) {
	rec := serveRead(t, handler.Deps{}, "/metrics/live")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "{}\n" && got != "{}" {
		t.Errorf("body = %q, want an empty object", got)
	}
}

func TestReadsEval_ServesTheMeterStatus(t *testing.T) {
	meter, err := service.NewEvalMeter(clock.Now, func(context.Context) (service.EvalMeterResult, error) {
		return service.EvalMeterResult{}, nil
	}, func() bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	rec := serveRead(t, handler.Deps{Eval: meter}, "/eval")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got evalStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.Enabled {
		t.Errorf("enabled = false, want true")
	}
}

func TestReadsEval_NilMeterAnswersDisabled(t *testing.T) {
	rec := serveRead(t, handler.Deps{}, "/eval")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got evalStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Enabled || got.State != "disabled" {
		t.Errorf("status = %+v, want disabled", got)
	}
}

func TestReadsAcquisition_ServesTheReaderStatus(t *testing.T) {
	scheduledAt := time.Date(2026, 9, 7, 12, 0, 0, 0, time.UTC)
	reader := fakeAcquisitionReader{status: ports.DownloadStatusReport{
		InFlight:      2,
		Succeeded:     10,
		Failed:        3,
		Rejected:      7,
		QueueDepth:    5,
		QueueCapacity: 16,
		Tools:         ports.AcquisitionTools{Ffprobe: true, YtDlp: true},
		ActiveJobs: []ports.AcquisitionJob{{
			TrackID:     "trk-1",
			Title:       "Title One",
			State:       "running",
			ScheduledAt: scheduledAt,
		}},
	}}

	rec := serveRead(t, handler.Deps{Acquisition: reader}, "/acquisition")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got acquisitionStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.InFlight != 2 || got.Succeeded != 10 || got.QueueCapacity != 16 {
		t.Errorf("status = %+v, want the reader's counters", got)
	}
	if len(got.ActiveJobs) != 1 || got.ActiveJobs[0].TrackID != "trk-1" {
		t.Errorf("active jobs = %+v, want the one job", got.ActiveJobs)
	}
}

func TestReadsAcquisition_ServesOldestPendingAgeAndDepthKnown(t *testing.T) {
	reader := fakeAcquisitionReader{status: ports.DownloadStatusReport{
		QueueDepth:       5,
		OldestPendingAge: 90 * time.Second,
		QueueDepthKnown:  true,
	}}

	rec := serveRead(t, handler.Deps{Acquisition: reader}, "/acquisition")

	body := decodeObject(t, rec.Body.Bytes())
	if got := string(body["oldest_pending_age_ms"]); got != "90000" {
		t.Errorf("oldest_pending_age_ms = %s, want 90000", got)
	}
	if got := string(body["queue_depth_known"]); got != "true" {
		t.Errorf("queue_depth_known = %s, want true", got)
	}
	if got := string(body["queue_depth"]); got != "5" {
		t.Errorf("queue_depth = %s, want 5", got)
	}
}

func TestReadsAcquisition_NilReaderAnswers200WithEmptyStatus(t *testing.T) {
	rec := serveRead(t, handler.Deps{}, "/acquisition")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got acquisitionStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.ActiveJobs == nil || len(got.ActiveJobs) != 0 {
		t.Errorf("active jobs = %+v, want an empty (non-nil) slice", got.ActiveJobs)
	}
	if got.Recent == nil || len(got.Recent) != 0 {
		t.Errorf("recent = %+v, want an empty (non-nil) slice", got.Recent)
	}
	if !strings.Contains(rec.Body.String(), `"jobs":[]`) || !strings.Contains(rec.Body.String(), `"recent":[]`) {
		t.Errorf("body = %s, want empty jobs/recent arrays, not null", rec.Body.String())
	}
}

func TestReadsQuality_AnUnknownGroupingIsABadRequestAndNeverReachesTheReader(t *testing.T) {
	reader := &fakeDiscographyReader{}

	rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography?by=genre")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "observe.invalid_group_by") {
		t.Errorf("body = %s, want the observe.invalid_group_by code", rec.Body.String())
	}
	if reader.gotLimit != 0 {
		t.Errorf("the reader was asked for %d cases, want no call for a grouping nobody defined", reader.gotLimit)
	}
}

func TestReadsQuality_NoGroupingMeansByArtist(t *testing.T) {
	reader := &fakeDiscographyReader{}

	rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography")

	if rec.Code != http.StatusOK || reader.gotGroupBy != ports.GroupByArtist {
		t.Fatalf("status = %d, grouping = %q, want 200 and %q", rec.Code, reader.gotGroupBy, ports.GroupByArtist)
	}
}

func TestReadsQuality_ServesTheWindowedCases(t *testing.T) {
	seen := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	reader := &fakeDiscographyReader{
		cases: []ports.DiscographyCase{{
			ArtistRef:      "spotify:artist",
			Releases:       4,
			SingleProvider: 1,
			ProviderCounts: map[string]int{"spotify": 4},
			LastSeen:       seen,
		}},
		suspect: ports.DiscographySuspectRate{Rate: 0.5, LastSample: seen},
	}

	rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography?window_days=7&by=provider")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got discographyQuality
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.WindowDays != 7 || got.GroupBy != string(ports.GroupByProvider) {
		t.Errorf("window_days/group_by = %d/%q, want 7/provider", got.WindowDays, got.GroupBy)
	}
	if len(got.Cases) != 1 || got.Cases[0].ArtistRef != "spotify:artist" {
		t.Errorf("cases = %+v, want the one case", got.Cases)
	}
	if got.SuspectRate != 0.5 {
		t.Errorf("suspect_rate = %v, want 0.5", got.SuspectRate)
	}
	if reader.gotLimit != qualityLatestN {
		t.Errorf("limit = %d, want %d", reader.gotLimit, qualityLatestN)
	}
	if got.Cases[0].ProviderCounts["spotify"] != 4 {
		t.Errorf("provider_counts = %v, want spotify: 4", got.Cases[0].ProviderCounts)
	}
	if d := clock.Now().Sub(reader.gotSince); d < 6*24*time.Hour || d > 8*24*time.Hour {
		t.Errorf("store window since = %v (%v ago), want ~7 days", reader.gotSince, d)
	}
}

func TestReadsQuality_QueryDeadlineIsFiveSeconds(t *testing.T) {
	reader := &fakeDiscographyReader{}
	before := clock.Now()
	rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography")
	after := clock.Now()

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if reader.gotDeadline.IsZero() {
		t.Fatal("query ran with no deadline, want a bounded context")
	}
	minDeadline := before.Add(qualityQueryBudget)
	maxDeadline := after.Add(qualityQueryBudget)
	if reader.gotDeadline.Before(minDeadline) || reader.gotDeadline.After(maxDeadline) {
		t.Errorf("deadline = %v, want ~%v after the call", reader.gotDeadline, qualityQueryBudget)
	}
}

func TestReadsQuality_NilProviderCountsBecomesAnEmptyObject(t *testing.T) {
	reader := &fakeDiscographyReader{cases: []ports.DiscographyCase{{ArtistRef: "spotify:artist"}}}
	rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	body := decodeObject(t, rec.Body.Bytes())
	var cases []json.RawMessage
	if err := json.Unmarshal(body["cases"], &cases); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	if len(cases) != 1 {
		t.Fatalf("cases = %d, want 1", len(cases))
	}
	case0 := decodeObject(t, cases[0])
	if string(case0["provider_counts"]) != "{}" {
		t.Errorf("provider_counts = %s, want an empty object, never null", case0["provider_counts"])
	}
}

func TestReadsQuality_NilReaderAnswersEmptyCases(t *testing.T) {
	rec := serveRead(t, handler.Deps{}, "/quality/discography")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got discographyQuality
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Cases) != 0 || got.WindowDays != defaultQualityWindowDays {
		t.Errorf("body = %+v, want empty cases and the default window", got)
	}
}

func TestReadsQuality_ABadWindowDaysIsA400ProblemNotADefault(t *testing.T) {
	for _, raw := range []string{"-5", "0", "not-a-number", "1.5", "%20"} {
		t.Run(raw, func(t *testing.T) {
			reader := &fakeDiscographyReader{}
			rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography?window_days="+raw)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"observe.invalid_window_days"`) {
				t.Errorf("body = %s, want code observe.invalid_window_days", rec.Body.String())
			}
			if !reader.gotSince.IsZero() {
				t.Errorf("reader was queried since %v, want no query for a rejected request", reader.gotSince)
			}
		})
	}
}

func TestReadsQuality_WindowDaysPastTheMaximumIsRejected(t *testing.T) {
	for _, raw := range []string{"999999999", "366"} {
		t.Run(raw, func(t *testing.T) {
			reader := &fakeDiscographyReader{}
			rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography?window_days="+raw)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"observe.invalid_window_days"`) {
				t.Errorf("body = %s, want code observe.invalid_window_days", rec.Body.String())
			}
			if !reader.gotSince.IsZero() {
				t.Errorf("reader was queried since %v, want no query for a rejected request", reader.gotSince)
			}
		})
	}
}

func TestReadsQuality_WindowDaysWithinTheBoundsIsUsed(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{raw: "1", want: 1},
		{raw: "365", want: 365},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			reader := &fakeDiscographyReader{}
			rec := serveRead(t, handler.Deps{Discography: reader}, "/quality/discography?window_days="+tc.raw)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
			}
			var got discographyQuality
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.WindowDays != tc.want {
				t.Errorf("window_days = %d, want %d", got.WindowDays, tc.want)
			}
		})
	}
}

func TestReadsRoutes_NoPostRoute(t *testing.T) {
	r := chi.NewRouter()
	observe(handler.Deps{}).Register(r)

	for _, path := range []string{"/metrics/live", "/eval", "/acquisition", "/quality/discography"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: status = %d, want 405", path, rec.Code)
		}
	}
}

func TestReadsAcquisition_StripsCredentialsAndQueryFromSourceURL(t *testing.T) {
	scheduledAt := time.Date(2026, 9, 7, 12, 0, 0, 0, time.UTC)
	job := ports.AcquisitionJob{TrackID: "trk-1", State: "running", ScheduledAt: scheduledAt, SourceURL: "https://u:p@host.example/a/b?token=abc#f"}
	malformed := ports.AcquisitionJob{TrackID: "trk-2", State: "failed", ScheduledAt: scheduledAt, SourceURL: "http://[::1"}
	reader := fakeAcquisitionReader{status: ports.DownloadStatusReport{
		ActiveJobs: []ports.AcquisitionJob{job},
		Recent:     []ports.AcquisitionJob{job, malformed},
	}}

	rec := serveRead(t, handler.Deps{Acquisition: reader}, "/acquisition")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var got acquisitionStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	const want = "https://host.example/a/b"
	if got.ActiveJobs[0].SourceURL != want || got.Recent[0].SourceURL != want {
		t.Errorf("source_url = %q / %q, want %q in jobs and recent", got.ActiveJobs[0].SourceURL, got.Recent[0].SourceURL, want)
	}
	if got.Recent[1].SourceURL != "" {
		t.Errorf("malformed source_url = %q, want empty", got.Recent[1].SourceURL)
	}
	if strings.Contains(rec.Body.String(), "token") || strings.Contains(rec.Body.String(), "u:p") {
		t.Errorf("body leaks credentials: %s", rec.Body.String())
	}
}
