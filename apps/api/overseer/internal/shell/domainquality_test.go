package shell_test

import (
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

type reader interface {
	AdminEval(ctx context.Context) (core.EvalStatus, error)
	AdminAcquisition(ctx context.Context) (core.AcquisitionStatus, error)
}

func domainQualityNewBucket(r reader) *shell.DomainQualityBucket {
	return shell.NewDomainQualityBucket(shell.DomainQualityDeps{Now: clock.Now, Reader: r})
}

func bucketAt(r reader, now time.Time) *shell.DomainQualityBucket {
	return shell.NewDomainQualityBucket(shell.DomainQualityDeps{Reader: r, Now: func() time.Time { return now }})
}

type domainQualityFakeReader struct {
	eval    core.EvalStatus
	evalErr error
	acq     core.AcquisitionStatus
	acqErr  error
}

func (f domainQualityFakeReader) AdminEval(context.Context) (core.EvalStatus, error) {
	return f.eval, f.evalErr
}

func (f domainQualityFakeReader) AdminAcquisition(context.Context) (core.AcquisitionStatus, error) {
	return f.acq, f.acqErr
}

func ptr(f float64) *float64 { return &f }

func scoredEval() core.EvalStatus {
	return core.EvalStatus{
		Enabled: true, State: "ok", Score: ptr(0.81), Baseline: ptr(0.75),
		Queries: []core.EvalQuery{{Query: "miles davis", Passed: true}},
	}
}

func healthyAcq() core.AcquisitionStatus {
	return core.AcquisitionStatus{Succeeded: 19, Failed: 1, InFlight: 2, QueueDepth: 4, QueueCapacity: 64}
}

func domainQualitySnapData(t *testing.T, snap core.Snapshot) shell.DomainQualityData {
	t.Helper()
	var d shell.DomainQualityData
	if err := assignData(snap.Data, &d); err != nil {
		t.Fatalf("unmarshal data: %v (%s)", err, snap.Data)
	}
	return d
}

func TestSnapshotScoreAndRate(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()
	if snap.State != core.StateLive {
		t.Errorf("state = %q, want live", snap.State)
	}
	d := domainQualitySnapData(t, snap)
	if d.Eval == nil || d.Eval.Score == nil || *d.Eval.Score != 0.81 {
		t.Fatalf("eval score not carried: %+v", d.Eval)
	}
	if d.Acquisition == nil || d.Acquisition.Succeeded != 19 || d.Acquisition.Failed != 1 {
		t.Fatalf("acquisition counters not carried: %+v", d.Acquisition)
	}
}

func TestDegradeToSourceDownPreservesLastKnown(t *testing.T) {
	reader := &togglingReader{domainQualityFakeReader: domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()}}
	b := domainQualityNewBucket(reader)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("first Collect: %v", err)
	}

	reader.down = true
	if _, err := b.Collect(t.Context()); !errors.Is(err, shell.ErrDomainQualityBothDown) {
		t.Fatalf("second Collect err = %v, want domainquality.ErrBothDown", err)
	}

	snap := b.Snapshot()
	if snap.State != core.StateSourceDown {
		t.Errorf("state = %q, want source_down", snap.State)
	}
	d := domainQualitySnapData(t, snap)
	if !d.EvalStale || !d.AcqStale {
		t.Fatalf("both sides not stale: eval=%v acq=%v", d.EvalStale, d.AcqStale)
	}
	if d.Eval == nil || d.Acquisition == nil {
		t.Fatalf("last-known values dropped under stale: %+v", d)
	}
}

func TestIndependentDegrade(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{
		evalErr: &core.SourceDownError{Op: "GET /observe/eval", Err: errors.New("boom")},
		acq:     healthyAcq(),
	})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect errored though acquisition was live: %v", err)
	}

	d := domainQualitySnapData(t, b.Snapshot())
	if !d.EvalStale {
		t.Fatal("eval side not flagged stale")
	}
	if d.Eval != nil {
		t.Fatalf("never-mirrored eval side carried a value: %+v", d.Eval)
	}
	if d.AcqStale {
		t.Fatal("acquisition wrongly flagged stale while live")
	}
	if d.Acquisition == nil || d.Acquisition.Succeeded != 19 {
		t.Fatalf("live acquisition missing: %+v", d.Acquisition)
	}
}

func TestAFailedAcquisitionReadNamesItsReasonWhileEvalIsHealthy(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{
		eval:   scoredEval(),
		acqErr: &core.SourceDownError{Op: "GET /observe/acquisition", Err: errors.New("boom")},
	})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect errored though eval was live: %v", err)
	}

	if got := b.Snapshot().Reason; got != core.ReasonDown {
		t.Errorf("reason = %q, want %q from the acquisition read", got, core.ReasonDown)
	}
}

func TestNeverSucceededSourceIsLogged(t *testing.T) {
	var logBuf bytes.Buffer
	t.Cleanup(logging.Swap(slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))))

	b := domainQualityNewBucket(domainQualityFakeReader{
		eval:   scoredEval(),
		acqErr: &core.SourceDownError{Op: "GET /observe/acquisition", Err: errors.New("404")},
	})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect errored though eval was live: %v", err)
	}

	d := domainQualitySnapData(t, b.Snapshot())
	if !d.AcqStale || d.Acquisition != nil {
		t.Fatalf("never-mirrored acquisition should be stale with no value: %+v", d)
	}
	logs := logBuf.String()
	if !strings.Contains(logs, "domainquality.source.unreachable") ||
		!strings.Contains(logs, `"source":"acquisition"`) ||
		!strings.Contains(logs, `"never_mirrored":true`) {
		t.Fatalf("expected a never-mirrored operator log for acquisition, got:\n%s", logs)
	}
}

func TestDomainQualitySnapshotCarriesRawText(t *testing.T) {
	evil := core.EvalStatus{
		Enabled: true, State: "ok", Score: ptr(0.5), Baseline: ptr(0.5),
		Error:   `<script>alert('err')</script>`,
		Queries: []core.EvalQuery{{Query: `<img src=x onerror=alert(1)>`, Passed: false}},
	}
	b := domainQualityNewBucket(domainQualityFakeReader{eval: evil, acq: healthyAcq()})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	d := domainQualitySnapData(t, b.Snapshot())
	if d.Eval == nil || d.Eval.Error != `<script>alert('err')</script>` {
		t.Fatalf("eval error not carried verbatim: %+v", d.Eval)
	}
	if len(d.Eval.Queries) != 1 || d.Eval.Queries[0].Query != `<img src=x onerror=alert(1)>` {
		t.Fatalf("eval query not carried verbatim: %+v", d.Eval)
	}
}

func TestMetaIsStable(t *testing.T) {
	m := shell.NewDomainQualityBucket(shell.DomainQualityDeps{Now: clock.Now}).Meta()
	if m.ID != "domainquality" || m.Title != "Domain quality" {
		t.Fatalf("Meta = %+v, want id=domainquality title=Domain quality", m)
	}
}

func TestUnconfiguredDegradesNotCrash(t *testing.T) {
	b := shell.NewDomainQualityBucket(shell.DomainQualityDeps{Now: clock.Now})
	if _, err := b.Collect(t.Context()); !errors.Is(err, shell.ErrDomainQualityBothDown) {
		t.Fatalf("unconfigured Collect err = %v, want domainquality.ErrBothDown", err)
	}
	snap := b.Snapshot()
	if snap.Title != "Domain quality" || snap.State != core.StateSourceDown {
		t.Fatalf("snapshot = %+v, want title 'Domain quality' state source_down", snap)
	}
}

func TestSeverityCriticalWhenAcquisitionFailing(t *testing.T) {
	reader := &steppingAcqReader{
		domainQualityFakeReader: domainQualityFakeReader{eval: scoredEval()},
		acqs: []core.AcquisitionStatus{
			{Succeeded: 500, Failed: 20},
			{Succeeded: 503, Failed: 37},
		},
	}
	b := domainQualityNewBucket(reader)
	collectN(t, b, 2)

	snap := b.Snapshot()

	if snap.Severity != core.SeverityCritical {
		t.Errorf("severity = %q, want critical", snap.Severity)
	}
	if snap.Headline != "acquisition success 15%" {
		t.Errorf("headline = %q, want the recent-window acquisition rate that drove the grade", snap.Headline)
	}
}

func TestAcquisitionRateReflectsRecentWindow(t *testing.T) {
	reader := &steppingAcqReader{
		domainQualityFakeReader: domainQualityFakeReader{eval: scoredEval()},
		acqs: []core.AcquisitionStatus{
			{Succeeded: 990, Failed: 10},
			{Succeeded: 990, Failed: 110},
		},
	}
	b := domainQualityNewBucket(reader)
	collectN(t, b, 2)

	snap := b.Snapshot()
	if snap.Severity != core.SeverityCritical {
		t.Errorf("severity = %q, want critical — the recent window is all failures", snap.Severity)
	}
	d := domainQualitySnapData(t, snap)
	if d.AcqWindow == nil {
		t.Fatal("AcqWindow absent though two samples spanned 100 recent completions")
	}
	if *d.AcqWindow != (shell.AcqWindow{Rate: 0, Completed: 100}) {
		t.Fatalf("AcqWindow = %+v, want rate 0 over 100 recent completions", d.AcqWindow)
	}
}

func TestAcquisitionGradeWarnsBelowNinetyAndIsCriticalBelowSeventyPercent(t *testing.T) {
	for _, tt := range []struct {
		succeeded uint64
		want      core.Severity
	}{
		{succeeded: 90, want: core.SeverityOK},
		{succeeded: 89, want: core.SeverityWarn},
		{succeeded: 70, want: core.SeverityWarn},
		{succeeded: 69, want: core.SeverityCritical},
	} {
		reader := &steppingAcqReader{
			domainQualityFakeReader: domainQualityFakeReader{eval: scoredEval()},
			acqs: []core.AcquisitionStatus{
				{Succeeded: 1000, Failed: 0},
				{Succeeded: 1000 + tt.succeeded, Failed: 100 - tt.succeeded},
			},
		}
		b := domainQualityNewBucket(reader)
		collectN(t, b, 2)

		if got := b.Snapshot().Severity; got != tt.want {
			t.Errorf("%d of 100 recent acquisitions succeeded: severity = %q, want %q", tt.succeeded, got, tt.want)
		}
	}
}

func TestAcquisitionWindowUndefinedOnFirstCollect(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	d := domainQualitySnapData(t, b.Snapshot())
	if d.AcqWindow != nil {
		t.Fatalf("AcqWindow present after a single collect: %+v", d.AcqWindow)
	}
}

func TestEvalScoreFlaggedStaleByAge(t *testing.T) {
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	ranLongAgo := now.Add(-5 * 24 * time.Hour)
	stale := scoredEval()
	stale.LastRun = &ranLongAgo

	b := bucketAt(domainQualityFakeReader{eval: stale, acq: healthyAcq()}, now)
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	d := domainQualitySnapData(t, b.Snapshot())
	if !d.EvalAgeStale {
		t.Fatal("a 5-day-old eval score was not flagged stale by age")
	}
	if d.EvalStale {
		t.Fatal("age-staleness must not set the read-reachability stale flag")
	}
}

func TestFreshEvalScoreNotFlaggedStaleByAge(t *testing.T) {
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	ranJustNow := now.Add(-2 * time.Hour)
	fresh := scoredEval()
	fresh.LastRun = &ranJustNow

	b := bucketAt(domainQualityFakeReader{eval: fresh, acq: healthyAcq()}, now)
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if domainQualitySnapData(t, b.Snapshot()).EvalAgeStale {
		t.Fatal("a 2h-old eval score was wrongly flagged stale by age")
	}
}

func TestSeverityWarnsWhenEvalBelowBaseline(t *testing.T) {
	regressed := scoredEval()
	regressed.Score = ptr(0.61)
	b := domainQualityNewBucket(domainQualityFakeReader{
		eval: regressed,
		acq:  healthyAcq(),
	})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != core.SeverityWarn {
		t.Errorf("severity = %q, want warn", snap.Severity)
	}
	if snap.Headline != "eval 0.61 vs baseline 0.75" {
		t.Errorf("headline = %q, want the eval score against its baseline", snap.Headline)
	}
}

func TestSeverityOKWhenEveryMeasureHealthy(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{
		eval: scoredEval(),
		acq:  healthyAcq(),
	})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()

	if snap.Severity != core.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "eval 0.81 vs baseline 0.75" {
		t.Errorf("headline = %q, want the eval score against its baseline", snap.Headline)
	}
}

func TestSeverityIgnoresUnrateableMeasures(t *testing.T) {
	snap := domainQualityNewBucket(domainQualityFakeReader{}).Snapshot()

	if snap.Severity != core.SeverityOK {
		t.Errorf("severity = %q, want ok", snap.Severity)
	}
	if snap.Headline != "no quality signal yet" {
		t.Errorf("headline = %q, want the no-signal marker", snap.Headline)
	}
}

type togglingReader struct {
	domainQualityFakeReader
	down bool
}

func (r *togglingReader) AdminEval(ctx context.Context) (core.EvalStatus, error) {
	if r.down {
		return core.EvalStatus{}, &core.SourceDownError{Op: "GET /observe/eval", Err: errors.New("down")}
	}
	return r.domainQualityFakeReader.AdminEval(ctx)
}

func (r *togglingReader) AdminAcquisition(ctx context.Context) (core.AcquisitionStatus, error) {
	if r.down {
		return core.AcquisitionStatus{}, &core.SourceDownError{Op: "GET /observe/acquisition", Err: errors.New("down")}
	}
	return r.domainQualityFakeReader.AdminAcquisition(ctx)
}

type fakeSLOReader struct {
	report core.SLOReport
	err    error
	calls  int
}

func (f *fakeSLOReader) AdminSLOs(context.Context) (core.SLOReport, error) {
	f.calls++
	return f.report, f.err
}

func sloBucket(slos *fakeSLOReader) *shell.DomainQualityBucket {
	return shell.NewDomainQualityBucket(shell.DomainQualityDeps{
		Now:    clock.Now,
		Reader: domainQualityFakeReader{eval: scoredEval()},
		SLOs:   slos,
	})
}

func twoSLOReport() core.SLOReport {
	attained := 0.9
	return core.SLOReport{
		Evaluating: true,
		Statuses: []core.SLOStatus{
			{Name: "account-signin-1s", Feature: "account", Tier: "headline", Target: 0.95, WindowDays: 28, Good: 90, Total: 100, Attainment: &attained, State: "burning"},
			{Name: "offline-save-eventually-ready", Feature: "offline", Tier: "headline", Target: 0.99, WindowDays: 28, State: "pending-events"},
		},
	}
}

func TestSLOsFromGoAPIReachTheSnapshotAsServed(t *testing.T) {
	b := sloBucket(&fakeSLOReader{report: twoSLOReport()})

	collectN(t, b, 1)
	d := domainQualitySnapData(t, b.Snapshot())

	if len(d.SLOs) != 2 || d.SLOs[0].Name != "account-signin-1s" || d.SLOs[0].State != "burning" || d.SLOs[1].Attainment != nil {
		t.Fatalf("SLOs = %+v, want the two served statuses unchanged", d.SLOs)
	}
	if !d.SLOEvaluated || d.SLOStale {
		t.Errorf("evaluated = %v stale = %v, want evaluated and fresh", d.SLOEvaluated, d.SLOStale)
	}
}

func TestSLOsKeepTheLastReportAndGoStaleWhenTheReadFails(t *testing.T) {
	slos := &fakeSLOReader{report: twoSLOReport()}
	b := sloBucket(slos)
	collectN(t, b, 1)

	slos.err = &core.SourceDownError{Op: "GET /observe/slos", Err: errors.New("down")}
	collectN(t, b, 1)
	d := domainQualitySnapData(t, b.Snapshot())

	if len(d.SLOs) != 2 || !d.SLOStale {
		t.Fatalf("SLOs = %d stale = %v, want the last two statuses kept and marked stale", len(d.SLOs), d.SLOStale)
	}

	slos.err = nil
	collectN(t, b, 1)
	if domainQualitySnapData(t, b.Snapshot()).SLOStale {
		t.Error("SLOs still stale after a good read")
	}
}

func TestSLOsAreEmptyAndStaleWhenTheFirstReadFails(t *testing.T) {
	b := sloBucket(&fakeSLOReader{err: &core.SourceDownError{Op: "GET /observe/slos", Err: errors.New("down")}})

	collectN(t, b, 1)
	d := domainQualitySnapData(t, b.Snapshot())

	if len(d.SLOs) != 0 || !d.SLOStale || d.SLOEvaluated {
		t.Fatalf("SLOs = %+v stale = %v evaluated = %v, want none, stale, not evaluated", d.SLOs, d.SLOStale, d.SLOEvaluated)
	}
}

func TestSLOsAreAbsentWithoutAnSLOReader(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{eval: scoredEval()})

	collectN(t, b, 1)
	d := domainQualitySnapData(t, b.Snapshot())

	if len(d.SLOs) != 0 || d.SLOStale || d.SLOEvaluated {
		t.Fatalf("SLOs = %+v stale = %v evaluated = %v, want nothing", d.SLOs, d.SLOStale, d.SLOEvaluated)
	}
}

func cadenceReport(lastLive time.Time) core.SLOReport {
	report := twoSLOReport()
	report.Cadence = core.SLOCadence{
		LastLive: lastLive, LastRollup: lastLive.Add(-time.Hour), Lowered: true, LiveInterval: time.Minute,
		SlowestQuery: "q084", SlowestQueryTook: 4 * time.Second,
	}
	return report
}

func sloBucketAt(now time.Time, report core.SLOReport) *shell.DomainQualityBucket {
	return shell.NewDomainQualityBucket(shell.DomainQualityDeps{
		Now:    func() time.Time { return now },
		Reader: domainQualityFakeReader{eval: scoredEval()},
		SLOs:   &fakeSLOReader{report: report},
	})
}

func TestSLOCadenceReachesTheSnapshotAndIsFreshWithinThreeIntervals(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	b := sloBucketAt(now, cadenceReport(now.Add(-2*time.Minute)))

	collectN(t, b, 1)
	d := domainQualitySnapData(t, b.Snapshot())

	if d.SLOCadence == nil || !d.SLOCadence.Lowered || d.SLOCadence.SlowestQuery != "q084" || d.SLOCadence.LiveInterval != time.Minute {
		t.Fatalf("cadence = %+v, want the served cadence", d.SLOCadence)
	}
	if d.SLOLiveStale {
		t.Error("live evaluation flagged stale at 2 intervals, want fresh")
	}
}

func TestSLOLiveEvaluationIsStaleAfterMoreThanThreeIntervals(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	b := sloBucketAt(now, cadenceReport(now.Add(-4*time.Minute)))

	collectN(t, b, 1)

	if !domainQualitySnapData(t, b.Snapshot()).SLOLiveStale {
		t.Error("live evaluation not flagged stale at 4 intervals")
	}
}

func TestSLOLiveEvaluationThatNeverRanIsNotCalledStale(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	b := sloBucketAt(now, cadenceReport(time.Time{}))

	collectN(t, b, 1)

	if domainQualitySnapData(t, b.Snapshot()).SLOLiveStale {
		t.Error("a never-run live evaluation was flagged stale, want unknown")
	}
}

func TestAnEvaluatorThatIsOffIsReportedAsNotEvaluating(t *testing.T) {
	report := twoSLOReport()
	report.Evaluating = false
	b := sloBucket(&fakeSLOReader{report: report})

	collectN(t, b, 1)
	d := domainQualitySnapData(t, b.Snapshot())

	if d.SLOEvaluated || len(d.SLOs) != 2 {
		t.Fatalf("evaluated = %v SLOs = %d, want not evaluated with the two statuses listed", d.SLOEvaluated, len(d.SLOs))
	}
}

type steppingAcqReader struct {
	domainQualityFakeReader
	acqs []core.AcquisitionStatus
	i    int
}

func (r *steppingAcqReader) AdminAcquisition(context.Context) (core.AcquisitionStatus, error) {
	a := r.acqs[min(r.i, len(r.acqs)-1)]
	r.i++
	return a, nil
}

func collectN(t *testing.T, b *shell.DomainQualityBucket, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := b.Collect(t.Context()); err != nil {
			t.Fatalf("Collect #%d: %v", i, err)
		}
	}
}

type blockingSeries struct {
	target  string
	entered chan struct{}
	release chan struct{}
}

func newBlockingSeries(target string) *blockingSeries {
	return &blockingSeries{
		target:  target,
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
}

func (s *blockingSeries) Record(_ context.Context, _, series string, _ core.Point) {
	if series != s.target {
		return
	}
	select {
	case s.entered <- struct{}{}:
	default:
	}
	<-s.release
}

func (s *blockingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]core.Point, error) {
	return nil, nil
}

func assertSnapshotUnblocked(t *testing.T, b *shell.DomainQualityBucket, series *blockingSeries, collect func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- collect() }()

	select {
	case <-series.entered:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("series.Record was never entered")
	}

	snapshotDone := make(chan struct{})
	go func() {
		b.Snapshot()
		close(snapshotDone)
	}()

	select {
	case <-snapshotDone:
	case <-timingtest.After(200 * time.Millisecond):
		t.Fatal("Snapshot blocked behind an in-flight series.Record call")
	}

	close(series.release)
	if err := <-done; err != nil {
		t.Fatalf("collect: %v", err)
	}
}

func TestSnapshotDoesNotBlockOnInFlightEvalSeriesRecord(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()})
	series := newBlockingSeries("eval_score")
	b.UseSeries(series)

	assertSnapshotUnblocked(t, b, series, func() error {
		_, err := b.Collect(t.Context())
		return errtest.Surface(err)
	})
}

func TestSnapshotDoesNotBlockOnInFlightAcquisitionSeriesRecord(t *testing.T) {
	reader := &steppingAcqReader{
		domainQualityFakeReader: domainQualityFakeReader{eval: scoredEval()},
		acqs: []core.AcquisitionStatus{
			{Succeeded: 90, Failed: 10},
			{Succeeded: 180, Failed: 20},
		},
	}
	b := domainQualityNewBucket(reader)
	series := newBlockingSeries("acquisition_rate")
	b.UseSeries(series)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("seed collect: %v", err)
	}

	assertSnapshotUnblocked(t, b, series, func() error {
		_, err := b.Collect(t.Context())
		return errtest.Surface(err)
	})
}

type blockedEvalReader struct {
	acq core.AcquisitionStatus
}

func (blockedEvalReader) AdminEval(ctx context.Context) (core.EvalStatus, error) {
	<-ctx.Done()
	return core.EvalStatus{}, ctx.Err()
}

func (r blockedEvalReader) AdminAcquisition(ctx context.Context) (core.AcquisitionStatus, error) {
	if err := ctx.Err(); err != nil {
		return core.AcquisitionStatus{}, err
	}
	return r.acq, nil
}

type panicEvalReader struct {
	acq core.AcquisitionStatus
}

func (panicEvalReader) AdminEval(context.Context) (core.EvalStatus, error) {
	panic("boom: eval reader misbehaved")
}

func (r panicEvalReader) AdminAcquisition(context.Context) (core.AcquisitionStatus, error) {
	return r.acq, nil
}

func TestParallelReadPanicDoesNotCrashProcess(t *testing.T) {
	reader := panicEvalReader{
		acq: core.AcquisitionStatus{Succeeded: 19, Failed: 1, InFlight: 2, QueueDepth: 4, QueueCapacity: 64},
	}
	b := domainQualityNewBucket(reader)

	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect errored though acquisition was live: %v", err)
	}

	d := domainQualitySnapData(t, b.Snapshot())
	if !d.EvalStale || d.Eval != nil {
		t.Fatalf("panicking eval side not flagged stale: %+v", d)
	}
	if d.AcqStale || d.Acquisition == nil || d.Acquisition.Succeeded != 19 {
		t.Fatalf("acquisition not recorded fresh despite the panicking eval read: %+v", d)
	}
}

func TestParallelReadsIsolateASlowOne(t *testing.T) {
	reader := blockedEvalReader{
		acq: core.AcquisitionStatus{Succeeded: 19, Failed: 1, InFlight: 2, QueueDepth: 4, QueueCapacity: 64},
	}
	b := domainQualityNewBucket(reader)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if _, err := b.Collect(ctx); err != nil {
		t.Fatalf("Collect errored though acquisition was live: %v", err)
	}

	d := domainQualitySnapData(t, b.Snapshot())
	if !d.EvalStale || d.Eval != nil {
		t.Fatalf("blocked eval side not flagged stale: %+v", d)
	}
	if d.AcqStale || d.Acquisition == nil || d.Acquisition.Succeeded != 19 {
		t.Fatalf("acquisition not recorded fresh despite the blocked eval read: %+v", d)
	}
}

type domainQualityRecordedPoint struct {
	bucket string
	series string
	point  core.Point
}

type domainQualityRecordingSeries struct {
	mu     sync.Mutex
	points []domainQualityRecordedPoint
}

func (r *domainQualityRecordingSeries) Record(_ context.Context, bucket, series string, p core.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, domainQualityRecordedPoint{bucket: bucket, series: series, point: p})
}

func (r *domainQualityRecordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]core.Point, error) {
	return nil, nil
}

func (r *domainQualityRecordingSeries) named(series string) []core.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []core.Point
	for _, p := range r.points {
		if p.bucket == "domainquality" && p.series == series {
			out = append(out, p.point)
		}
	}
	return out
}

func domainQualityBucketWithSeries(r reader) (*shell.DomainQualityBucket, *domainQualityRecordingSeries) {
	b := domainQualityNewBucket(r)
	series := &domainQualityRecordingSeries{}
	b.UseSeries(series)
	return b, series
}

func TestCollectRecordsEvalScoreSeries(t *testing.T) {
	b, series := domainQualityBucketWithSeries(domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	got := series.named("eval_score")
	if len(got) != 1 {
		t.Fatalf("eval_score recorded %d points, want 1: %+v", len(got), got)
	}
	if got[0].Value != 0.81 {
		t.Errorf("eval_score = %v, want 0.81", got[0].Value)
	}
}

func TestCollectRecordsAcquisitionRateOnceWindowed(t *testing.T) {
	reader := &steppingAcqReader{
		domainQualityFakeReader: domainQualityFakeReader{eval: scoredEval()},
		acqs: []core.AcquisitionStatus{
			{Succeeded: 90, Failed: 10},
			{Succeeded: 180, Failed: 20},
		},
	}
	b, series := domainQualityBucketWithSeries(reader)
	collectN(t, b, 2)

	got := series.named("acquisition_rate")
	if len(got) != 1 {
		t.Fatalf("acquisition_rate recorded %d points, want 1: %+v", len(got), got)
	}
	if got[0].Value != 0.9 {
		t.Errorf("acquisition_rate = %v, want 0.9", got[0].Value)
	}
}

func TestCollectRecordsNoAcquisitionRateOnFirstCollect(t *testing.T) {
	b, series := domainQualityBucketWithSeries(domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	if got := series.named("acquisition_rate"); len(got) != 0 {
		t.Fatalf("acquisition_rate recorded %d points on the first collect, want 0 (no window yet): %+v", len(got), got)
	}
}

func TestKeySeriesIsAcquisitionRate(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{})
	if got := b.KeySeries(); got != "acquisition_rate" {
		t.Errorf("KeySeries() = %q, want %q", got, "acquisition_rate")
	}
}

func TestDomainQualityCollectWithoutSeriesStillCollects(t *testing.T) {
	b := domainQualityNewBucket(domainQualityFakeReader{eval: scoredEval(), acq: healthyAcq()})
	if _, err := b.Collect(t.Context()); err != nil {
		t.Fatalf("Collect with no series wired: %v", err)
	}
}
