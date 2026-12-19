package shell

import (
	"altune/api/overseer/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/parallel"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const discoTrendCapacity = 120

const (
	domainQualityBucketID  = "domainquality"
	seriesDiscoSuccessRate = "disco_success_rate"
	seriesEvalScore        = "eval_score"
	seriesAcquisitionRate  = "acquisition_rate"
)

const (
	warnSuspectRate     = 0.2
	criticalSuspectRate = 0.5
	warnAcqRate         = 0.9
	criticalAcqRate     = 0.7
)

const evalFreshness = 12 * time.Hour

const liveMissedIntervals = 3

const (
	perReadTimeoutFallback = 7 * time.Second
	perReadTimeoutMargin   = 500 * time.Millisecond
)

const (
	acqWindow         = 10 * time.Minute
	acqSampleCapacity = 300
)

const domainQualitySources = 4

var errDomainQualityUnconfigured = errors.New("domainquality: go-api not configured")

var ErrDomainQualityBothDown = errors.New("domainquality: eval and acquisition both unreachable")

type reader interface {
	AdminEval(ctx context.Context) (core.EvalStatus, error)
	AdminAcquisition(ctx context.Context) (core.AcquisitionStatus, error)
	AdminDiscographyQuality(ctx context.Context) (core.DiscographyQuality, error)
}

type sloReader interface {
	AdminSLOs(ctx context.Context) (core.SLOReport, error)
}

type DomainQualityBucket struct {
	core.Inert
	reader     reader
	sloReader  sloReader
	readsSLOs  bool
	discoTrend core.Store
	series     core.Series

	now clock.Func

	mu          sync.RWMutex
	lastEval    *core.EvalStatus
	evalStale   bool
	evalReason  string
	lastAcq     *core.AcquisitionStatus
	acqStale    bool
	acqReason   string
	acqSamples  []acqSample
	lastDisco   *core.DiscographyQuality
	discoStale  bool
	discoReason string
	lastSLOs    *core.SLOReport
	sloStale    bool
	sloReason   string
	updated     time.Time
}

type DomainQualityDeps struct {
	Reader reader
	SLOs   sloReader
	Now    clock.Func
}

func NewDomainQualityBucket(deps DomainQualityDeps) *DomainQualityBucket {
	var rd reader = domainQualityNullReader{}
	if deps.Reader != nil {
		rd = deps.Reader
	}
	return &DomainQualityBucket{
		reader:     rd,
		sloReader:  deps.SLOs,
		readsSLOs:  deps.SLOs != nil,
		discoTrend: core.NewRingStore(discoTrendCapacity),
		series:     core.DiscardSeries{},
		now:        deps.Now,
	}
}

type acqSample struct {
	at        time.Time
	succeeded uint64
	failed    uint64
}

func (b *DomainQualityBucket) Meta() core.Meta {
	return core.Meta{ID: domainQualityBucketID, Title: "Domain quality"}
}

func (b *DomainQualityBucket) UseSeries(s core.Series) {
	b.series = s
}

func (b *DomainQualityBucket) KeySeries() string {
	return seriesDiscoSuccessRate
}

func (b *DomainQualityBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	var evalErr, acqErr error

	group := parallel.New("domainquality: a source read panicked past its recovery", domainQualitySources)
	group.Go(ctx, func() {
		evalErr = b.guarded(ctx, "eval", "GET /observe/eval", b.markEvalStale, func() error { return b.collectEval(ctx) })
	})
	group.Go(ctx, func() {
		acqErr = b.guarded(ctx, "acquisition", "GET /observe/acquisition", b.markAcqStale, func() error { return b.collectAcq(ctx) })
	})
	group.Go(ctx, func() {
		_ = b.guarded(ctx, "discography", "GET /observe/quality/discography", b.markDiscoStale, func() error {
			b.collectDisco(ctx)
			return nil
		})
	})
	group.Go(ctx, func() {
		_ = b.guarded(ctx, "slos", "GET /observe/slos", b.markSLOsStale, func() error {
			b.collectSLOs(ctx)
			return nil
		})
	})
	if err := group.Wait(); err != nil {
		slog.ErrorContext(ctx, "domainquality: a source read panicked past its recovery", logging.KeyError, err)
	}

	if evalErr != nil && acqErr != nil {
		return nil, fmt.Errorf("%w: eval=%s acquisition=%s", ErrDomainQualityBothDown, evalErr.Error(), acqErr.Error())
	}
	return nil, nil
}

func (b *DomainQualityBucket) guarded(ctx context.Context, source, op string, mark func(error) bool, read func() error) error {
	var readErr error
	perr := background.SafeRun(ctx, "domainquality: source read panicked", func() { readErr = read() }, "source", source)
	if perr == nil {
		return readErr
	}
	err := fmt.Errorf("%s: recovered panic: %v", source, panicValue(perr))
	everMirrored := mark(err)
	b.logSourceUnreachable(ctx, source, op, everMirrored, err)
	return err
}

func (b *DomainQualityBucket) collectEval(ctx context.Context) error {
	readCtx, cancel := context.WithTimeout(ctx, perReadTimeout(ctx, b.now))
	defer cancel()
	eval, err := b.reader.AdminEval(readCtx)
	if err != nil {
		everMirrored := b.markEvalStale(err)
		b.logSourceUnreachable(ctx, "eval", "GET /observe/eval", everMirrored, err)
		return fmt.Errorf("service collect eval: %w", err)
	}
	b.recordEval(ctx, eval)
	return nil
}

func (b *DomainQualityBucket) collectAcq(ctx context.Context) error {
	readCtx, cancel := context.WithTimeout(ctx, perReadTimeout(ctx, b.now))
	defer cancel()
	acq, err := b.reader.AdminAcquisition(readCtx)
	if err != nil {
		everMirrored := b.markAcqStale(err)
		b.logSourceUnreachable(ctx, "acquisition", "GET /observe/acquisition", everMirrored, err)
		return fmt.Errorf("service collect acq: %w", err)
	}
	b.recordAcq(ctx, acq)
	return nil
}

func (b *DomainQualityBucket) collectDisco(ctx context.Context) {
	readCtx, cancel := context.WithTimeout(ctx, perReadTimeout(ctx, b.now))
	defer cancel()
	disco, err := b.reader.AdminDiscographyQuality(readCtx)
	if err != nil {
		everMirrored := b.markDiscoStale(err)
		b.logSourceUnreachable(ctx, "discography", "GET /observe/quality/discography", everMirrored, err)
		return
	}
	b.recordDisco(disco)
	b.recordDiscoTrend(ctx, disco)
}

func (b *DomainQualityBucket) collectSLOs(ctx context.Context) {
	if !b.readsSLOs {
		return
	}
	readCtx, cancel := context.WithTimeout(ctx, perReadTimeout(ctx, b.now))
	defer cancel()
	report, err := b.sloReader.AdminSLOs(readCtx)
	if err != nil {
		everMirrored := b.markSLOsStale(err)
		b.logSourceUnreachable(ctx, "slos", "GET /observe/slos", everMirrored, err)
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastSLOs = &report
	b.sloStale = false
	b.sloReason = ""
}

func (b *DomainQualityBucket) markSLOsStale(err error) (everMirrored bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sloStale = true
	b.sloReason = core.Classify(err)
	return b.lastSLOs != nil
}

func perReadTimeout(ctx context.Context, now clock.Func) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return perReadTimeoutFallback
	}
	remaining := deadline.Sub(now())
	if remaining <= perReadTimeoutMargin {
		return remaining
	}
	return remaining - perReadTimeoutMargin
}

func (b *DomainQualityBucket) Store(context.Context, []core.Signal) {}

type DomainQualityData struct {
	Eval         *core.EvalStatus
	EvalStale    bool
	EvalAgeStale bool
	Acquisition  *core.AcquisitionStatus
	AcqStale     bool
	AcqWindow    *AcqWindow
	Discography  *core.DiscographyQuality
	DiscoStale   bool
	DiscoTrend   []core.Signal
	SLOs         []core.SLOStatus
	SLOStale     bool
	SLOEvaluated bool
	SLOCadence   *core.SLOCadence
	SLOLiveStale bool
}

type AcqWindow struct {
	Rate      float64
	Completed uint64
}

func (b *DomainQualityBucket) Snapshot() core.Snapshot {
	now := b.now()
	b.mu.RLock()
	eval, evalStale, evalReason := b.lastEval, b.evalStale, b.evalReason
	acq, acqStale, acqReason := b.lastAcq, b.acqStale, b.acqReason
	disco, discoStale, discoReason := b.lastDisco, b.discoStale, b.discoReason
	sloReport, sloStale, sloReason := b.lastSLOs, b.sloStale, b.sloReason
	updated := b.updated
	acqWindow := b.acqWindowRate(now)
	b.mu.RUnlock()

	evalAgeStale := eval != nil && eval.StaleByAge(now, evalFreshness)
	severity, headline := domainHealth(eval, acqWindow, disco)
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domainState(eval, evalStale, acq, acqStale),
		Reason:    firstNonEmptyReason(evalReason, acqReason, discoReason, sloReason),
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data: DomainQualityData{
			Eval:         eval,
			EvalStale:    evalStale,
			EvalAgeStale: evalAgeStale,
			Acquisition:  acq,
			AcqStale:     acqStale,
			AcqWindow:    acqWindow,
			Discography:  disco,
			DiscoStale:   discoStale,
			DiscoTrend:   b.discoTrend.Snapshot(),
			SLOs:         sloStatuses(sloReport),
			SLOStale:     sloStale,
			SLOEvaluated: sloReport != nil && sloReport.Evaluating,
			SLOCadence:   sloCadence(sloReport),
			SLOLiveStale: sloReport != nil && sloReport.Cadence.LiveStale(now, liveMissedIntervals),
		},
	}
}

func sloStatuses(report *core.SLOReport) []core.SLOStatus {
	if report == nil {
		return nil
	}
	return report.Statuses
}

func sloCadence(report *core.SLOReport) *core.SLOCadence {
	if report == nil {
		return nil
	}
	return &report.Cadence
}

func (b *DomainQualityBucket) acqWindowRate(now time.Time) *AcqWindow {
	base, ok := b.earliestAcqSince(now.Add(-acqWindow))
	if !ok {
		return nil
	}
	latest := b.acqSamples[len(b.acqSamples)-1]
	curr := core.AcquisitionStatus{Succeeded: latest.succeeded, Failed: latest.failed}
	prev := core.AcquisitionStatus{Succeeded: base.succeeded, Failed: base.failed}
	rate, defined := curr.SuccessRateSince(prev)
	if !defined {
		return nil
	}
	completed := (latest.succeeded - base.succeeded) + (latest.failed - base.failed)
	return &AcqWindow{Rate: rate, Completed: completed}
}

func (b *DomainQualityBucket) earliestAcqSince(cutoff time.Time) (acqSample, bool) {
	for _, s := range b.acqSamples {
		if !s.at.Before(cutoff) {
			return s, true
		}
	}
	return acqSample{}, false
}

func domainState(eval *core.EvalStatus, evalStale bool, acq *core.AcquisitionStatus, acqStale bool) core.State {
	evalDown := evalStale || eval == nil
	acqDown := acqStale || acq == nil
	switch {
	case evalStale && acqStale:
		return core.StateSourceDown
	case evalDown || acqDown:
		return core.StateStale
	default:
		return core.StateLive
	}
}

func firstNonEmptyReason(reasons ...string) string {
	for _, r := range reasons {
		if r != "" {
			return r
		}
	}
	return ""
}

func domainHealth(eval *core.EvalStatus, acqWindow *AcqWindow, disco *core.DiscographyQuality) (core.Severity, string) {
	worst := worstGrade(suspectGrade(disco), acquisitionGrade(acqWindow), evalGrade(eval))
	return worst.severity, worst.headline
}

type grade struct {
	severity core.Severity
	headline string
}

func worstGrade(grades ...grade) grade {
	worst := grade{severity: core.SeverityOK, headline: "no quality signal yet"}
	taken := false
	for _, g := range grades {
		if g.headline == "" {
			continue
		}
		if !taken || g.severity.Worse(worst.severity) {
			worst, taken = g, true
		}
	}
	return worst
}

func suspectGrade(d *core.DiscographyQuality) grade {
	if d == nil {
		return grade{}
	}
	headline := fmt.Sprintf("suspect rate %.0f%%", d.SuspectRate*100)
	switch {
	case d.SuspectRate >= criticalSuspectRate:
		return grade{core.SeverityCritical, headline}
	case d.SuspectRate >= warnSuspectRate:
		return grade{core.SeverityWarn, headline}
	default:
		return grade{core.SeverityOK, headline}
	}
}

func acquisitionGrade(w *AcqWindow) grade {
	if w == nil {
		return grade{}
	}
	headline := fmt.Sprintf("acquisition success %.0f%%", w.Rate*100)
	switch {
	case w.Rate < criticalAcqRate:
		return grade{core.SeverityCritical, headline}
	case w.Rate < warnAcqRate:
		return grade{core.SeverityWarn, headline}
	default:
		return grade{core.SeverityOK, headline}
	}
}

func evalGrade(e *core.EvalStatus) grade {
	if e == nil || e.Score == nil || e.Baseline == nil {
		return grade{}
	}
	score, baseline := *e.Score, *e.Baseline
	headline := fmt.Sprintf("eval %.2f vs baseline %.2f", score, baseline)
	if score < baseline {
		return grade{core.SeverityWarn, headline}
	}
	return grade{core.SeverityOK, headline}
}

func (b *DomainQualityBucket) recordEval(ctx context.Context, e core.EvalStatus) {
	b.mu.Lock()
	b.lastEval = &e
	b.evalStale = false
	b.evalReason = ""
	now := b.now()
	b.updated = now
	score := e.Score
	b.mu.Unlock()
	if score != nil {
		b.series.Record(ctx, domainQualityBucketID, seriesEvalScore, core.Point{At: now, Value: *score})
	}
}

func (b *DomainQualityBucket) recordAcq(ctx context.Context, a core.AcquisitionStatus) {
	b.mu.Lock()
	b.lastAcq = &a
	b.acqStale = false
	b.acqReason = ""
	now := b.now()
	b.updated = now
	b.appendAcqSample(a)
	w := b.acqWindowRate(now)
	b.mu.Unlock()
	if w != nil {
		b.series.Record(ctx, domainQualityBucketID, seriesAcquisitionRate, core.Point{At: now, Value: w.Rate})
	}
}

func (b *DomainQualityBucket) appendAcqSample(a core.AcquisitionStatus) {
	b.acqSamples = append(b.acqSamples, acqSample{at: b.now(), succeeded: a.Succeeded, failed: a.Failed})
	if len(b.acqSamples) > acqSampleCapacity {
		b.acqSamples = b.acqSamples[len(b.acqSamples)-acqSampleCapacity:]
	}
}

func (b *DomainQualityBucket) recordDisco(d core.DiscographyQuality) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastDisco = &d
	b.discoStale = false
	b.discoReason = ""
}

func (b *DomainQualityBucket) recordDiscoTrend(ctx context.Context, d core.DiscographyQuality) {
	if sig, ok := discoTrendSignal(d, b.now); ok {
		b.discoTrend.Add(sig)
	}
	b.series.Record(ctx, domainQualityBucketID, seriesDiscoSuccessRate, core.Point{At: b.now(), Value: 1 - d.SuspectRate})
}

func (b *DomainQualityBucket) markDiscoStale(err error) (everMirrored bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.discoStale = true
	b.discoReason = core.Classify(err)
	return b.lastDisco != nil
}

func (b *DomainQualityBucket) markEvalStale(err error) (everMirrored bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.evalStale = true
	b.evalReason = core.Classify(err)
	return b.lastEval != nil
}

func (b *DomainQualityBucket) markAcqStale(err error) (everMirrored bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.acqStale = true
	b.acqReason = core.Classify(err)
	return b.lastAcq != nil
}

func (b *DomainQualityBucket) logSourceUnreachable(ctx context.Context, source, op string, everMirrored bool, err error) {
	slog.WarnContext(ctx, "domainquality.source.unreachable",
		"source", source,
		"op", op,
		"never_mirrored", !everMirrored,
		logging.KeyError, err.Error(),
	)
}

func discoTrendSignal(d core.DiscographyQuality, now clock.Func) (core.Signal, bool) {
	var (
		best   core.DiscographyCase
		bestR  float64
		found  bool
		at     = now.UTC()
		latest time.Time
	)
	for _, c := range d.Cases {
		if c.Releases <= 0 {
			continue
		}
		ratio := float64(c.SingleProviderUnidentified) / float64(c.Releases)
		if !found || ratio > bestR {
			best, bestR, found = c, ratio, true
		}
		if c.LastSeen.After(latest) {
			latest = c.LastSeen
		}
	}
	if !found {
		return core.Signal{}, false
	}
	if !latest.IsZero() {
		at = latest
	}
	label := best.Artist
	if label == "" {
		label = best.ArtistRef
	}
	text := fmt.Sprintf("top no-id suspects %.0f%% — %s (%d/%d single-provider, %d without a shared id)",
		bestR*100, label, best.SingleProvider, best.Releases, best.SingleProviderUnidentified)
	return core.Signal{At: at, Kind: "discography", Text: text}, true
}

type domainQualityNullReader struct{}

func (domainQualityNullReader) AdminEval(context.Context) (core.EvalStatus, error) {
	return core.EvalStatus{}, &core.SourceDownError{Op: "GET /observe/eval", Err: errDomainQualityUnconfigured}
}

func (domainQualityNullReader) AdminAcquisition(context.Context) (core.AcquisitionStatus, error) {
	return core.AcquisitionStatus{}, &core.SourceDownError{Op: "GET /observe/acquisition", Err: errDomainQualityUnconfigured}
}

func (domainQualityNullReader) AdminDiscographyQuality(context.Context) (core.DiscographyQuality, error) {
	return core.DiscographyQuality{}, &core.SourceDownError{Op: "GET /observe/quality/discography", Err: errDomainQualityUnconfigured}
}

func (DomainQualityData) IsBucketData() {}
