package catalog_test

import (
	"altune/api/playback/internal/adapters/catalog"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/playbacktest"
	sharedclock "altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const gaugeRaceAttempts = 5000

type breakerGauge struct {
	recordingMetrics
	gaugeMu  sync.Mutex
	degraded bool
}

func (g *breakerGauge) EnrichmentBreakerOpened() {
	g.recordingMetrics.EnrichmentBreakerOpened()
	g.write(true)
}

func (g *breakerGauge) EnrichmentBreakerClosed() {
	g.recordingMetrics.EnrichmentBreakerClosed()
	g.write(false)
}

func (g *breakerGauge) write(degraded bool) {
	g.gaugeMu.Lock()
	defer g.gaugeMu.Unlock()
	g.degraded = degraded
}

func (g *breakerGauge) readsDegraded() bool {
	g.gaugeMu.Lock()
	defer g.gaugeMu.Unlock()
	return g.degraded
}

var (
	succeedingTrack = ids.Real().String()
	failingTrack    = ids.Real().String()
	inspectingTrack = ids.Real().String()
)

type trackScript struct{}

func (trackScript) NowPlayingTrack(_ context.Context, _ ids.UserId, id ids.TrackId) (*ports.NowPlayingTrack, error) {
	switch id.String() {
	case succeedingTrack:
		return &ports.NowPlayingTrack{}, nil
	case failingTrack:
		return nil, domain.ErrTrackSourceUnavailable
	default:
		return nil, errors.New("row error: leaves the breaker as it is")
	}
}

type scriptedGuard struct {
	t     *testing.T
	guard *catalog.GuardedSource
	gauge *breakerGauge
	user  ids.UserId
}

func newScriptedGuard(t *testing.T, clock func() time.Time) *scriptedGuard {
	gauge := &breakerGauge{}
	return &scriptedGuard{
		t:     t,
		guard: newGuard(t, trackScript{}, gauge, clock, defaultLookupTimeout),
		gauge: gauge,
		user:  playbacktest.NewUser(),
	}
}

func (s *scriptedGuard) look(trackId string) error {
	id, err := ids.ParseTrackId(trackId)
	if err != nil {
		s.t.Fatalf("scripted track id %q: %v", trackId, err)
	}
	_, err = s.guard.NowPlayingTrack(s.t.Context(), s.user, id)
	return errtest.Surface(err)
}

func (s *scriptedGuard) failEnoughToTrip() {
	for range enrichmentFailureThreshold {
		_ = s.look(failingTrack)
	}
}

func (s *scriptedGuard) degraded() bool {
	before := s.gauge.read(&s.gauge.breakerRejected)
	_ = s.look(inspectingTrack)
	return s.gauge.read(&s.gauge.breakerRejected) > before
}

func (s *scriptedGuard) awaitDegraded(t *testing.T) {
	t.Helper()
	deadline := sharedclock.Now().Add(time.Second)
	for !s.degraded() {
		if sharedclock.Now().After(deadline) {
			t.Error("breaker never tripped on a full run of dependency failures")
			return
		}
		runtime.Gosched()
	}
}

func (s *scriptedGuard) assertGaugeMatchesState(t *testing.T, attempt int) {
	t.Helper()
	if gauge, state := s.gauge.readsDegraded(), s.degraded(); gauge != state {
		t.Fatalf("attempt %d: gauge reads degraded=%v while the breaker is degraded=%v", attempt, gauge, state)
	}
}

func TestBreaker_GaugeMatchesStateWhenASuccessRacesTheTrippingFailure(t *testing.T) {
	playbacktest.CaptureLogs(t)

	for attempt := 0; attempt < gaugeRaceAttempts; attempt++ {
		s := newScriptedGuard(t, sharedclock.Now)

		wg := timingtest.NewGroup(t)
		wg.Go(t.Context(), func() {
			_ = s.look(succeedingTrack)
		})

		wg.Go(t.Context(), func() {
			s.failEnoughToTrip()
		})

		wg.Wait()

		s.assertGaugeMatchesState(t, attempt)
	}
}

func TestBreaker_GaugeMatchesStateWhenARecoverySuccessFollowsTheTrip(t *testing.T) {
	playbacktest.CaptureLogs(t)

	for attempt := 0; attempt < gaugeRaceAttempts; attempt++ {
		clock := newTestClock()
		s := newScriptedGuard(t, clock.read)

		wg := timingtest.NewGroup(t)
		wg.Go(t.Context(), func() {
			s.failEnoughToTrip()
		})

		wg.Go(t.Context(), func() {
			s.awaitDegraded(t)
			clock.advance(enrichmentOpenDuration + time.Second)
			closedBefore := s.gauge.read(&s.gauge.breakerClosed)
			if err := s.look(succeedingTrack); err != nil || s.gauge.read(&s.gauge.breakerClosed) != closedBefore+1 {
				t.Errorf("attempt %d: expected a half-open probe to close the breaker, got err=%v", attempt, err)
			}
			clock.advance(-(enrichmentOpenDuration + time.Second))
		})

		wg.Wait()

		s.assertGaugeMatchesState(t, attempt)
	}
}

func captureBreakerLogs(t *testing.T) *logging.Capture {
	t.Helper()
	return logging.CaptureText(t, slog.LevelDebug)
}

func logLines(buf *logging.Capture) []string {
	var lines []string
	for _, l := range strings.Split(buf.String(), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func assertLogs(t *testing.T, buf *logging.Capture, want ...[2]string) {
	t.Helper()
	lines := logLines(buf)
	if len(lines) != len(want) {
		t.Fatalf("want %d log records, got %d: %q", len(want), len(lines), lines)
	}
	for i, w := range want {
		if !strings.Contains(lines[i], "level="+w[0]) || !strings.Contains(lines[i], `msg="`+w[1]+`"`) {
			t.Fatalf("log %d = %q, want level %s msg %q", i, lines[i], w[0], w[1])
		}
	}
	buf.Reset()
}

func TestEnrichmentBreaker_LogsTransitions(t *testing.T) {
	buf := captureBreakerLogs(t)
	clock := &testClock{now: time.Unix(1_700_000_000, 0)}
	s := newScriptedGuard(t, clock.read)

	for range enrichmentFailureThreshold - 1 {
		_ = s.look(failingTrack)
	}
	if lines := logLines(buf); len(lines) != 0 {
		t.Fatalf("failures below the threshold must log nothing, got %q", lines)
	}

	_ = s.look(failingTrack)
	if !strings.Contains(buf.String(), "failures=5") {
		t.Fatalf("open record must carry failures=5, got %q", buf.String())
	}
	assertLogs(t, buf, [2]string{"WARN", "now-playing enrichment breaker opened (catalog failing)"})

	_ = s.look(failingTrack)
	if lines := logLines(buf); len(lines) != 0 {
		t.Fatalf("a call rejected while open must log nothing, got %q", lines)
	}

	clock.advance(enrichmentOpenDuration + time.Second)
	if err := s.look(succeedingTrack); err != nil {
		t.Fatalf("the probe after the open window must be admitted, got %v", err)
	}
	assertLogs(t, buf,
		[2]string{"WARN", "now-playing enrichment breaker half-open (probing catalog recovery)"},
		[2]string{"INFO", "now-playing enrichment breaker closed (catalog recovered)"})
}

func TestEnrichmentBreaker_AFailedProbeReopensAtOnce(t *testing.T) {
	clock := newTestClock()
	s := newScriptedGuard(t, clock.read)
	s.failEnoughToTrip()

	clock.advance(enrichmentOpenDuration + time.Second)
	if err := s.look(failingTrack); !errors.Is(err, domain.ErrTrackSourceUnavailable) {
		t.Fatalf("the probe after the open window must reach the source, got %v", err)
	}

	if !s.degraded() {
		t.Error("a failed probe must reopen the breaker without waiting for another run of failures")
	}
	if opened := s.gauge.read(&s.gauge.breakerOpened); opened != 2 {
		t.Errorf("EnrichmentBreakerOpened = %d, want 2: the failed probe reopens it", opened)
	}
}

func TestEnrichmentBreaker_AFailureRecordedWhileOpenLogsNothing(t *testing.T) {
	buf := captureBreakerLogs(t)
	held, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	guard := newGuard(t, sourceFunc(func(context.Context) (*ports.NowPlayingTrack, error) {
		if calls.Add(1) == 1 {
			close(held)
			<-release
		}
		return nil, domain.ErrTrackSourceUnavailable
	}), noopEnrichmentMetrics{}, sharedclock.Now, defaultLookupTimeout)
	user := playbacktest.NewUser()
	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		_, _ = lookup(t.Context(), guard, user)
	}()
	<-held

	for range enrichmentFailureThreshold {
		_, _ = lookup(t.Context(), guard, user)
	}
	assertLogs(t, buf, [2]string{"WARN", "now-playing enrichment breaker opened (catalog failing)"})

	close(release)
	<-firstDone
	if lines := logLines(buf); len(lines) != 0 {
		t.Fatalf("a failure recorded while open must log nothing, got %q", lines)
	}
}
