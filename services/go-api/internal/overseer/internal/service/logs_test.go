package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"context"
	"strings"
	"testing"
	"time"
)

type logsFakeSource struct {
	ch     chan domain.LogRecord
	status domain.Status
}

func logsNewFakeSource(status domain.Status, buffer int) *logsFakeSource {
	return &logsFakeSource{ch: make(chan domain.LogRecord, buffer), status: status}
}

func (f *logsFakeSource) Run(ctx context.Context) error    { <-ctx.Done(); return ctx.Err() }
func (f *logsFakeSource) Records() <-chan domain.LogRecord { return f.ch }
func (f *logsFakeSource) Status() domain.Status            { return f.status }

const logCapacity = 200

const redacted = "[REDACTED]"

func drive(t *testing.T, b *service.LogsBucket) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signals, _ := b.Collect(ctx)
	b.Store(context.Background(), signals)
}

func logsSnapData(t *testing.T, snap domain.Snapshot) service.LogsData {
	t.Helper()
	var d service.LogsData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

type logsPumpSource struct {
	ch      chan domain.LogRecord
	stopped chan struct{}
}

func logsNewPumpSource() *logsPumpSource {
	return &logsPumpSource{ch: make(chan domain.LogRecord, 64), stopped: make(chan struct{})}
}

func (p *logsPumpSource) Run(ctx context.Context) error {
	defer close(p.stopped)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			select {
			case p.ch <- domain.LogRecord{Level: "INFO", Message: "tick"}:
			default:
			}
		}
	}
}

func (p *logsPumpSource) Records() <-chan domain.LogRecord { return p.ch }
func (p *logsPumpSource) Status() domain.Status            { return domain.StatusUp }

func TestLogsStartKeepsPumpFeedingPastFirstTick(t *testing.T) {
	src := logsNewPumpSource()
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	appCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	b.Start(appCtx)

	firstCtx, firstCancel := context.WithCancel(context.Background())
	first, _ := b.Collect(firstCtx)
	b.Store(context.Background(), first)
	firstCancel()

	seen := len(first)
	deadline := time.After(2 * time.Second)
	for seen < len(first)+logCapacity {
		select {
		case <-deadline:
			t.Fatalf("pump delivered %d records then froze after the first tick's ctx was cancelled — the #1812 regression", seen)
		default:
		}
		s, _ := b.Collect(context.Background())
		b.Store(context.Background(), s)
		seen += len(s)
	}

	cancel()
	select {
	case <-src.stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("pump goroutine did not exit after app ctx cancel — leaked past shutdown")
	}
}

func TestCollectStoreSnapshotRoundTrip(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 8)
	src.ch <- domain.LogRecord{Time: clock.Now().UTC(), Level: "INFO", Message: "queue resumed", Fields: map[string]string{"queue": "q1"}}
	src.ch <- domain.LogRecord{Time: clock.Now().UTC(), Level: "ERROR", Message: "boom", Fields: map[string]string{"err": "x"}}
	b := service.NewLogsBucket(service.LogsDeps{Source: src})

	drive(t, b)

	snap := b.Snapshot()
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := logsSnapData(t, snap)
	if len(d.Records) != 2 {
		t.Fatalf("records = %d, want 2", len(d.Records))
	}
	if d.Records[0].Message != "queue resumed" || d.Records[0].Fields["queue"] != "q1" {
		t.Fatalf("first record not carried: %+v", d.Records[0])
	}
	if d.Records[1].Level != "ERROR" || d.Records[1].Message != "boom" {
		t.Fatalf("second record not carried: %+v", d.Records[1])
	}
}

func feed(src *logsFakeSource, records ...domain.LogRecord) {
	for _, rec := range records {
		src.ch <- rec
	}
}

func lines(n int) []domain.LogRecord {
	records := make([]domain.LogRecord, 0, n)
	for i := 0; i < n; i++ {
		records = append(records, domain.LogRecord{Level: "INFO", Message: "x"})
	}
	return records
}

func TestRingStaysCapped(t *testing.T) {
	over := logCapacity + 50
	src := logsNewFakeSource(domain.StatusUp, over)
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	feed(src, lines(over)...)

	drive(t, b)

	if got := len(logsSnapData(t, b.Snapshot()).Records); got != logCapacity {
		t.Fatalf("ring retained %d records, want cap %d", got, logCapacity)
	}
}

func TestLogsSnapshotSurfacesDroppedCount(t *testing.T) {
	const overflow = 25
	src := logsNewFakeSource(domain.StatusUp, logCapacity+overflow)
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	feed(src, lines(logCapacity+overflow)...)

	drive(t, b)

	if got := logsSnapData(t, b.Snapshot()).Dropped; got != overflow {
		t.Fatalf("snapshot dropped = %d, want %d (records beyond cap)", got, overflow)
	}
}

func everyLevel() []domain.LogRecord {
	return []domain.LogRecord{
		{Level: "DEBUG", Message: "d"},
		{Level: "INFO", Message: "i"},
		{Level: "WARN", Message: "w"},
		{Level: "ERROR", Message: "e"},
	}
}

func tailAt(t *testing.T, minLevel string) []domain.LogRecord {
	t.Helper()
	src := logsNewFakeSource(domain.StatusUp, 4)
	feed(src, everyLevel()...)
	b := service.NewLogsBucket(service.LogsDeps{Source: src, MinLevel: minLevel})
	drive(t, b)
	return logsSnapData(t, b.Snapshot()).Records
}

func TestLevelFilter(t *testing.T) {
	got := tailAt(t, "WARN")
	if len(got) != 2 {
		t.Fatalf("≥WARN kept %d records, want 2: %+v", len(got), got)
	}
	for _, r := range got {
		if r.Level == "INFO" || r.Level == "DEBUG" {
			t.Fatalf("≥WARN leaked a %s line", r.Level)
		}
	}
	if all := tailAt(t, ""); len(all) != 4 {
		t.Fatalf("empty min kept %d records, want all 4", len(all))
	}
	if trimmed := tailAt(t, " WARN "); len(trimmed) != 2 {
		t.Fatalf("a padded \" WARN \" min kept %d records, want 2", len(trimmed))
	}
}

func TestSnapshotFiltersByConfiguredLevel(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 4)
	src.ch <- domain.LogRecord{Level: "INFO", Message: "info-line"}
	src.ch <- domain.LogRecord{Level: "ERROR", Message: "error-line"}
	b := service.NewLogsBucket(service.LogsDeps{Source: src, MinLevel: "ERROR"})

	drive(t, b)

	d := logsSnapData(t, b.Snapshot())
	if d.MinLevel != "ERROR" {
		t.Errorf("minLevel = %q, want ERROR", d.MinLevel)
	}
	if len(d.Records) != 1 || d.Records[0].Message != "error-line" {
		t.Fatalf("≥ERROR tail = %+v, want only error-line", d.Records)
	}
}

func TestDegradeToSourceDown(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 1)
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	feed(src, domain.LogRecord{Level: "INFO", Message: "last known"})
	drive(t, b)
	src.status = domain.StatusDown

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := b.Collect(ctx); err == nil || !strings.Contains(err.Error(), "log source unreachable") {
		t.Fatalf("Collect with down source returned %v, want the log-source-unreachable error", err)
	}
	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown {
		t.Errorf("state = %q, want source_down", snap.State)
	}
	d := logsSnapData(t, snap)
	if len(d.Records) != 1 || d.Records[0].Message != "last known" {
		t.Fatalf("stale snapshot dropped the last-known tail: %+v", d.Records)
	}
}

func TestSeverityCriticalWhenTheTailHoldsAnError(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 4)
	src.ch <- domain.LogRecord{Time: clock.Now().UTC(), Level: "INFO", Message: "started"}
	src.ch <- domain.LogRecord{Time: clock.Now().UTC(), Level: "ERROR", Message: "boom"}
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	drive(t, b)

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical", snap.Severity)
	}
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live — an error line is not a stale source", snap.State)
	}
	if snap.Headline != "1 errors · 0 warnings · 2 lines" {
		t.Errorf("headline = %q, want the per-level counts", snap.Headline)
	}
}

func TestSeverityWarnsWhenTheTailHoldsOnlyWarnings(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 4)
	src.ch <- domain.LogRecord{Time: clock.Now().UTC(), Level: "WARN", Message: "retrying"}
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	drive(t, b)

	if got := b.Snapshot().Severity; got != domain.SeverityWarn {
		t.Errorf("severity = %q, want warn", got)
	}
}

func TestSeverityOKWhenTheTailIsClean(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 4)
	src.ch <- domain.LogRecord{Time: clock.Now().UTC(), Level: "INFO", Message: "started"}
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	drive(t, b)

	snap := b.Snapshot()

	if snap.Severity != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "0 errors · 0 warnings · 1 lines" {
		t.Errorf("headline = %q, want the per-level counts", snap.Headline)
	}
}

func stored(t *testing.T, rec domain.LogRecord) domain.LogRecord {
	t.Helper()
	src := logsNewFakeSource(domain.StatusUp, 1)
	feed(src, rec)
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	drive(t, b)
	records := logsSnapData(t, b.Snapshot()).Records
	if len(records) != 1 {
		t.Fatalf("records = %d, want the 1 fed", len(records))
	}
	return records[0]
}

func TestToSignalRedactsDenylistedKeys(t *testing.T) {
	for _, key := range []string{"token", "authorization", "email", "password", "secret"} {
		rec := stored(t, domain.LogRecord{
			Level:   "INFO",
			Message: "auth attempt",
			Fields:  map[string]string{key: "s3cr3t-value", "queue": "q1"},
		})
		if rec.Fields[key] != redacted {
			t.Errorf("key %q stored as %q, want %q", key, rec.Fields[key], redacted)
		}
		if rec.Fields["queue"] != "q1" {
			t.Errorf("key %q redaction disturbed a benign attr: %q", key, rec.Fields["queue"])
		}
		if rec.Message != "auth attempt" {
			t.Errorf("key %q redaction disturbed the message: %q", key, rec.Message)
		}
	}
}

func TestToSignalRedactsKeyVariants(t *testing.T) {
	for _, key := range []string{"Authorization", "ACCESS TOKEN", "user.email", "api-key", "X-Auth-Token", "Api_Key", "Set-Cookie"} {
		rec := stored(t, domain.LogRecord{
			Level:  "INFO",
			Fields: map[string]string{key: "leak"},
		})
		if rec.Fields[key] != redacted {
			t.Errorf("variant %q stored as %q, want redacted", key, rec.Fields[key])
		}
	}
}

func TestSnapshotCarriesRawFields(t *testing.T) {
	src := logsNewFakeSource(domain.StatusUp, 1)
	src.ch <- domain.LogRecord{
		Level:   "INFO",
		Message: `<script>alert('msg')</script>`,
		Fields:  map[string]string{`<k>`: `<v>"&`},
	}
	b := service.NewLogsBucket(service.LogsDeps{Source: src})

	drive(t, b)

	d := logsSnapData(t, b.Snapshot())
	if len(d.Records) != 1 {
		t.Fatalf("records = %d, want 1", len(d.Records))
	}
	rec := d.Records[0]
	if rec.Message != `<script>alert('msg')</script>` {
		t.Fatalf("message not carried verbatim: %q", rec.Message)
	}
	if rec.Fields[`<k>`] != `<v>"&` {
		t.Fatalf("field key/value not carried verbatim: %+v", rec.Fields)
	}
}

func TestLogsReconnectingSourceReportsConnectingReason(t *testing.T) {
	cases := []struct {
		status     domain.Status
		wantState  domain.State
		wantReason string
	}{
		{domain.StatusConnecting, domain.StateStale, "connecting"},
		{domain.StatusUp, domain.StateLive, ""},
	}
	for _, tc := range cases {
		t.Run(tc.status.String(), func(t *testing.T) {
			snap := service.NewLogsBucket(service.LogsDeps{Source: logsNewFakeSource(tc.status, 0)}).Snapshot()

			if snap.State != tc.wantState || snap.Reason != tc.wantReason {
				t.Errorf("snapshot state %q reason %q, want %q/%q", snap.State, snap.Reason, tc.wantState, tc.wantReason)
			}
		})
	}
}

type logsDroppingSource struct {
	*logsFakeSource
	streamDrops int
}

func (d logsDroppingSource) Dropped() int { return d.streamDrops }

func TestLogsSnapshotDroppedCountsStreamDropsWithRingEvictions(t *testing.T) {
	const ringOverflow, streamDrops = 5, 7
	src := logsDroppingSource{logsFakeSource: logsNewFakeSource(domain.StatusUp, logCapacity+ringOverflow), streamDrops: streamDrops}
	b := service.NewLogsBucket(service.LogsDeps{Source: src})
	for range logCapacity + ringOverflow {
		src.ch <- domain.LogRecord{Level: "INFO", Message: "x"}
	}
	drive(t, b)

	if got := logsSnapData(t, b.Snapshot()).Dropped; got != ringOverflow+streamDrops {
		t.Fatalf("snapshot dropped = %d, want %d ring evictions + %d stream drops", got, ringOverflow, streamDrops)
	}
}

func (f *logsFakeSource) Health() (domain.Status, error) { return f.Status(), nil }

func (p *logsPumpSource) Health() (domain.Status, error) { return domain.StatusUp, nil }

func (l *logsFakeSource) Drain() []domain.LogRecord {
	var drained []domain.LogRecord
	for {
		select {
		case item := <-l.ch:
			drained = append(drained, item)
		default:
			return drained
		}
	}
}

func (l *logsFakeSource) Dropped() int { return 0 }

func (l *logsPumpSource) Drain() []domain.LogRecord {
	var drained []domain.LogRecord
	for {
		select {
		case item := <-l.ch:
			drained = append(drained, item)
		default:
			return drained
		}
	}
}

func (l *logsPumpSource) Dropped() int { return 0 }
