package goapi_test

import (
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/domain"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func loadContractFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "contract", name))
	if err != nil {
		t.Fatalf("read contract fixture %s: %v", name, err)
	}
	return data
}

func TestContract_HealthFixtureDecodesIntoOperatorHealth(t *testing.T) {
	got, err := fixtureClient(t, "observe_health.json").AdminHealth(context.Background())
	if err != nil {
		t.Fatalf("AdminHealth: %v", err)
	}
	if got.DB != "down" {
		t.Errorf("DB = %q, want down", got.DB)
	}
	if got.Detail.DBError != "db refused" {
		t.Errorf("Detail.DBError = %q, want db refused", got.Detail.DBError)
	}
	if got.Detail.CheckedAt.IsZero() {
		t.Error("Detail.CheckedAt is zero")
	}
	if got.Healthy() {
		t.Error("Healthy() = true, want false")
	}
}

func TestContract_MetricsLiveFixtureDecodes(t *testing.T) {
	c := fixtureClient(t, "observe_metrics_live.json")
	live, err := c.AdminMetricsLive(context.Background())
	if err != nil {
		t.Fatalf("AdminMetricsLive: %v", err)
	}
	if got := live.Latency.Routes["/v1/tracks/{trackId}"].Count; got < 1 {
		t.Errorf("track route count = %d, want >= 1", got)
	}
	usage, err := c.AdminProviderUsage(context.Background())
	if err != nil {
		t.Fatalf("AdminProviderUsage: %v", err)
	}
	if len(usage) == 0 {
		t.Error("Providers is empty")
	}
}

func fixtureClient(t *testing.T, name string) *goapi.Client {
	t.Helper()
	body := loadContractFixture(t, name)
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

func frameServer(t *testing.T, frame string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, frame)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestContract_EvalFixtureDecodes(t *testing.T) {
	got, err := fixtureClient(t, "observe_eval.json").AdminEval(context.Background())
	if err != nil {
		t.Fatalf("AdminEval: %v", err)
	}
	if !got.Scored() {
		t.Error("Scored() = false, want true")
	}
	if got.Baseline == nil {
		t.Error("Baseline is nil")
	}
	if got.LastRun == nil {
		t.Error("LastRun is nil")
	}
	if len(got.Queries) != 1 {
		t.Errorf("len(Queries) = %d, want 1", len(got.Queries))
	}
}

func TestContract_AcquisitionFixtureDecodes(t *testing.T) {
	got, err := fixtureClient(t, "observe_acquisition.json").AdminAcquisition(context.Background())
	if err != nil {
		t.Fatalf("AdminAcquisition: %v", err)
	}
	if got.InFlight == 0 || got.Succeeded == 0 || got.Failed == 0 || got.Rejected == 0 ||
		got.QueueDepth == 0 || got.QueueCapacity == 0 {
		t.Errorf("a counter is zero: %+v", got)
	}
}

func TestContract_QualityFixtureDecodes(t *testing.T) {
	got, err := fixtureClient(t, "observe_quality_discography.json").AdminDiscographyQuality(context.Background())
	if err != nil {
		t.Fatalf("AdminDiscographyQuality: %v", err)
	}
	if len(got.Cases) != 1 {
		t.Fatalf("len(Cases) = %d, want 1", len(got.Cases))
	}
	if len(got.Cases[0].ProviderCounts) == 0 {
		t.Error("ProviderCounts is empty")
	}
}

func TestContract_PostgresHealthFixtureDecodes(t *testing.T) {
	got, err := fixtureClient(t, "observe_postgres.json").AdminPgHealth(context.Background())
	if err != nil {
		t.Fatalf("AdminPgHealth: %v", err)
	}

	want := domain.PostgresHealth{
		Enabled:         true,
		CheckedAt:       time.UnixMilli(1796205600000).UTC(),
		WALBytes:        637534208,
		ArchiveReady:    5,
		ArchiverFailing: true,
		Limits:          domain.PostgresLimits{WALBytes: 536870912, ArchiveReady: 3},
		Breaches:        []string{"wal_size", "archive_backlog", "archiver_failing"},
	}
	if got.Enabled != want.Enabled || !got.CheckedAt.Equal(want.CheckedAt) || got.WALBytes != want.WALBytes || got.ArchiveReady != want.ArchiveReady ||
		got.ArchiverFailing != want.ArchiverFailing || got.Limits != want.Limits || !slices.Equal(got.Breaches, want.Breaches) {
		t.Errorf("health = %+v, want %+v", got, want)
	}
}

func TestContract_ClientSLIFixtureDecodesAndTheRequestCarriesTheWindow(t *testing.T) {
	body := loadContractFixture(t, "observe_slis_client.json")
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c, err := goapi.New(srv.URL, domain.StaticTokenSource(testToken), goapi.ClientSettings{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	since := time.UnixMilli(1796205600000)

	got, err := c.AdminClientSLI(context.Background(), since, since.Add(time.Minute))
	if err != nil {
		t.Fatalf("AdminClientSLI: %v", err)
	}

	want := domain.ClientSLICounts{PlayAttempt: 40, PlayOK: 38, SignInOK: 12, AuthFailed: 3}
	if got != want {
		t.Errorf("counts = %+v, want %+v", got, want)
	}
	if gotPath != "/observe/slis/client" || gotQuery != "since_ms=1796205600000&until_ms=1796205660000" {
		t.Errorf("request = %s?%s, want the observe route with the window in milliseconds", gotPath, gotQuery)
	}
}

func sseFrame(t *testing.T, name string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := json.Compact(&buf, loadContractFixture(t, name)); err != nil {
		t.Fatalf("compact %s: %v", name, err)
	}
	return "data: " + buf.String() + "\n\n"
}

func TestContract_EventFrameFixtureDecodes(t *testing.T) {
	c, _ := newConsumer(t, frameServer(t, sseFrame(t, "observe_events_frame.json")))
	ctx, cancel := context.WithCancel(context.Background())
	done := runConsumer(t, c, ctx)
	defer func() { cancel(); <-done }()
	viaSSE := recv(t, c.Events())
	assertEventFields(t, viaSSE)
}

func assertEventFields(t *testing.T, ev domain.Event) {
	t.Helper()
	if ev.Type == "" {
		t.Error("Type is empty")
	}
	if ev.Timestamp.IsZero() {
		t.Error("Timestamp is zero")
	}
	if ev.CorrID != "contract-corr" {
		t.Errorf("CorrID = %q, want contract-corr", ev.CorrID)
	}
}

func assertLogFields(t *testing.T, rec domain.LogRecord) {
	t.Helper()
	if rec.Level != "INFO" {
		t.Errorf("Level = %q, want INFO", rec.Level)
	}
	if rec.Message == "" {
		t.Error("Message is empty")
	}
	if rec.Fields["stage"] != "resolve" {
		t.Errorf("Fields[stage] = %q, want resolve", rec.Fields["stage"])
	}
}

func TestContract_LogFrameFixtureDecodes(t *testing.T) {
	c, _ := newLogsConsumer(t, frameServer(t, sseFrame(t, "observe_logs_frame.json")))
	ctx, cancel := context.WithCancel(context.Background())
	done := runLogsConsumer(t, c, ctx)
	defer func() { cancel(); <-done }()
	var viaSSE domain.LogRecord
	select {
	case viaSSE = <-c.Records():
	case <-time.After(2 * time.Second):
		t.Fatal("no log record streamed from the fixture frame")
	}
	assertLogFields(t, viaSSE)
}
