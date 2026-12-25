package shell_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

var flushAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return flushAt }

func carriedRows() *telemetry.Gauge {
	return telemetry.NewRegistry().Gauge(shell.CarriedRowsVar)
}

func newFlusher(t *testing.T, reg *shell.Recorder, store *memory.OutcomeStore) *shell.Flusher {
	t.Helper()
	f, err := shell.NewFlusher(reg, store, carriedRows())
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	return f
}

func countsOf(t *testing.T, store *memory.OutcomeStore, route core.RowName) core.OutcomeCounts {
	t.Helper()
	got, err := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: route, Bad: core.BadStatus(429), Since: flushAt.Truncate(time.Hour), Until: flushAt.Truncate(time.Hour).Add(time.Hour)}))
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got
}

func TestFlusher_WritesWhatWasObservedIntoTheCurrentHourOnce(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	recordSeen(reg, core.Seen{Method: "POST", Route: "/auth/v1/token", Status: 200})
	recordSeen(reg, core.Seen{Method: "POST", Route: "/auth/v1/token", Status: 429})
	f := newFlusher(t, reg, store)

	for range 2 {
		if err := f.Flush(t.Context()); err != nil {
			t.Fatalf("Flush: %v", err)
		}
	}

	if got := countsOf(t, store, "POST /auth/v1/token"); got.Total() != 2 || got.Bad() != 1 {
		t.Errorf("counts after two flushes = %+v, want 2 total and 1 throttled, counted once", got)
	}
}

func TestFlusher_AFailedWriteKeepsTheCountsForTheNextFlush(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
	f := newFlusher(t, reg, store)
	boom := errors.New("database down")
	store.FailWith(boom)

	if err := f.Flush(t.Context()); !errors.Is(err, boom) {
		t.Fatalf("Flush error = %v, want the store's error", err)
	}
	store.FailWith(nil)
	if err := f.Flush(t.Context()); err != nil {
		t.Fatalf("Flush after recovery: %v", err)
	}

	if got := countsOf(t, store, "GET /r"); got.Total() != 1 {
		t.Errorf("total after a failed then a good flush = %d, want the one request kept", got.Total())
	}
}

func totalIn(t *testing.T, store *memory.OutcomeStore, route core.RowName, hour time.Time) uint64 {
	t.Helper()
	got, err := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: route, Bad: core.BadStatus(429), Since: hour, Until: hour.Add(time.Hour)}))
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got.Total()
}

func flushWithTheStoreDown(t *testing.T, f *shell.Flusher, store *memory.OutcomeStore) {
	t.Helper()
	store.FailWith(errors.New("database down"))
	defer store.FailWith(nil)
	if err := f.Flush(t.Context()); err == nil {
		t.Fatal("Flush with the store down = nil, want its error")
	}
}

func TestFlusher_WritesEachCountIntoTheHourItWasRecordedIn(t *testing.T) {
	ten := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	eleven := ten.Add(time.Hour)
	cases := map[string]struct {
		recordedAt    []time.Time
		failedFlushAt time.Time
		flushAt       time.Time
		wantTen       uint64
		wantEleven    uint64
	}{
		"recorded in the last instant of an hour and flushed in the next": {
			recordedAt: []time.Time{eleven.Add(-time.Nanosecond)}, flushAt: eleven.Add(30 * time.Second), wantTen: 1, wantEleven: 0,
		},
		"carried through a failed flush into the next hour": {
			recordedAt: []time.Time{ten.Add(30 * time.Minute)}, failedFlushAt: ten.Add(31 * time.Minute), flushAt: eleven.Add(time.Minute), wantTen: 1, wantEleven: 0,
		},
		"recorded on both sides of the hour and flushed once": {
			recordedAt: []time.Time{eleven.Add(-time.Second), eleven}, flushAt: eleven.Add(time.Second), wantTen: 1, wantEleven: 1,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var now time.Time
			reg := shell.New(func() time.Time { return now })
			store := memory.NewOutcomeStore()
			f := newFlusher(t, reg, store)
			for _, at := range c.recordedAt {
				now = at
				recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
			}
			if !c.failedFlushAt.IsZero() {
				now = c.failedFlushAt
				flushWithTheStoreDown(t, f, store)
			}

			now = c.flushAt
			if err := f.Flush(t.Context()); err != nil {
				t.Fatalf("Flush: %v", err)
			}

			gotTen, gotEleven := totalIn(t, store, "GET /r", ten), totalIn(t, store, "GET /r", eleven)
			if gotTen != c.wantTen || gotEleven != c.wantEleven {
				t.Errorf("totals of 10:00 and 11:00 = %d and %d, want %d and %d: each count in the hour it was recorded in", gotTen, gotEleven, c.wantTen, c.wantEleven)
			}
		})
	}
}

func TestNewFlusher_RefusesAMissingCollaborator(t *testing.T) {
	cases := map[string]struct {
		source  ports.OutcomeSource
		store   ports.OutcomeStore
		carried *telemetry.Gauge
		missing string
	}{
		"no source": {store: memory.NewOutcomeStore(), carried: carriedRows(), missing: "the outcome source is missing"},
		"no store":  {source: shell.New(fixedNow), carried: carriedRows(), missing: "the outcome store is missing"},
		"no gauge":  {source: shell.New(fixedNow), store: memory.NewOutcomeStore(), missing: "the carried rows gauge is missing"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := shell.NewFlusher(c.source, c.store, c.carried)

			if !errors.Is(err, core.ErrFlusherConfig) || err == nil || !strings.Contains(err.Error(), c.missing) {
				t.Errorf("NewFlusher with %s = %v, want ErrFlusherConfig that says %q", name, err, c.missing)
			}
		})
	}
}

func TestFlusher_TheCarriedRowsGaugeHoldsTheRowsTheLastFlushKeptForTheNext(t *testing.T) {
	reg := shell.New(fixedNow)
	answer := &answers{}
	carried := carriedRows()
	f, err := shell.NewFlusher(reg, answer, carried)
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	flushAnswered := func(storeErr error) int64 {
		answer.err = storeErr
		_ = f.Flush(t.Context())
		return carried.Value()
	}

	recordSeen(reg, core.Seen{Method: "GET", Route: "/a", Status: 200})
	recordSeen(reg, core.Seen{Method: "GET", Route: "/b", Status: 200})
	held := []int64{flushAnswered(core.ErrOutcomeStoreUnavailable), flushAnswered(core.ErrOutcomeRefused)}
	recordSeen(reg, core.Seen{Method: "GET", Route: "/c", Status: 200})
	held = append(held, flushAnswered(core.ErrOutcomeStoreUnavailable), flushAnswered(nil))

	if want := []int64{2, 0, 1, 0}; !slices.Equal(held, want) {
		t.Errorf("carried rows after an outage, a refusal, an outage and a write = %v, want %v", held, want)
	}
}

func TestFlusher_AFailedWriteSaysHowManyRowsOfWhichHoursItKept(t *testing.T) {
	var now time.Time
	reg := shell.New(func() time.Time { return now })
	store := memory.NewOutcomeStore()
	f := newFlusher(t, reg, store)
	for _, at := range []time.Time{flushAt, flushAt.Add(time.Hour)} {
		now = at
		recordSeen(reg, core.Seen{Method: "GET", Route: "/a", Status: 200})
		recordSeen(reg, core.Seen{Method: "GET", Route: "/b", Status: 200})
	}
	store.FailWith(errors.New("database down"))

	err := f.Flush(t.Context())

	want := "flush 4 route outcome rows of the hours 2026-12-11T10:00:00Z to 2026-12-11T11:00:00Z, kept for the next flush: database down"
	if err == nil || err.Error() != want {
		t.Errorf("Flush error = %v, want %q", err, want)
	}
}

type committedThenTimedOut struct {
	*memory.OutcomeStore
}

func (s committedThenTimedOut) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	if err := s.OutcomeStore.Add(ctx, deltas); err != nil {
		return fmt.Errorf("the write before the late answer: %w", err)
	}
	return context.DeadlineExceeded
}

func TestFlusher_AWriteThatTimesOutAfterItCommittedIsCountedTwice(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
	late, err := shell.NewFlusher(reg, committedThenTimedOut{store}, carriedRows())
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	if err := late.Flush(t.Context()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Flush with a late answer = %v, want its deadline error", err)
	}

	if err := newFlusher(t, reg, store).Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if got := countsOf(t, store, "GET /r").Total(); got != 2 {
		t.Errorf("total of one request whose write committed and then timed out = %d, want 2: a flush counts at least once, and this case twice", got)
	}
}

type refusing struct {
	*memory.OutcomeStore
}

func (refusing) Add(context.Context, []core.OutcomeDelta) error {
	return fmt.Errorf("add route outcomes: a count past the range of a bigint: %w", core.ErrOutcomeRefused)
}

func TestFlusher_DropsABatchTheStoreRefusesInsteadOfRetryingItEveryMinute(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
	refused, err := shell.NewFlusher(reg, refusing{store}, carriedRows())
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}

	err = refused.Flush(t.Context())

	if !errors.Is(err, core.ErrOutcomeRefused) || !strings.Contains(err.Error(), "dropped") {
		t.Errorf("Flush of a refused batch = %v, want ErrOutcomeRefused that says the rows were dropped", err)
	}
	if again := reg.Drain(); len(again) != 0 {
		t.Errorf("rows kept after a refused flush = %d, want 0: a refusal fails the same way on every retry", len(again))
	}
}

type neverAnswers struct {
	*memory.OutcomeStore
}

func (neverAnswers) Add(ctx context.Context, _ []core.OutcomeDelta) error {
	<-ctx.Done()
	return fmt.Errorf("add route outcomes: %w", ctx.Err())
}

func TestFlusher_AStoreThatNeverAnswersEndsAtTheDeadlineAndKeepsTheCounts(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
	hung, err := shell.NewFlusher(reg, neverAnswers{store}, carriedRows())
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	ended := make(chan error, 1)
	wg := timingtest.NewGroup(t)
	wg.Go(t.Context(), func() { ended <- hung.Flush(ctx) })

	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Flush against a store that never answers = %v, want it to end with the context", err)
		}
	case <-timingtest.After(5 * time.Second):
		t.Fatalf("Flush against a store that never answers had not ended 5 s after its context was cancelled")
	}
	wg.Wait()

	if err := newFlusher(t, reg, store).Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if got := countsOf(t, store, "GET /r").Total(); got != 1 {
		t.Errorf("total after a flush that hung until its deadline = %d, want the one request kept", got)
	}
}

type recordsWhileFailing struct {
	*memory.OutcomeStore
	during func()
}

func (s recordsWhileFailing) Add(context.Context, []core.OutcomeDelta) error {
	s.during()
	return errors.New("database down")
}

func TestFlusher_ARequestRecordedWhileAWriteFailsIsCountedOnce(t *testing.T) {
	reg := shell.New(fixedNow)
	store := memory.NewOutcomeStore()
	recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
	failing, err := shell.NewFlusher(reg, recordsWhileFailing{OutcomeStore: store, during: func() {
		recordSeen(reg, core.Seen{Method: "GET", Route: "/r", Status: 200})
	}}, carriedRows())
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	if err := failing.Flush(t.Context()); err == nil {
		t.Fatal("Flush with the store down = nil, want its error")
	}

	if err := newFlusher(t, reg, store).Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if got := countsOf(t, store, "GET /r").Total(); got != 2 {
		t.Errorf("total of a request restored and one recorded while the write failed = %d, want 2, each once", got)
	}
}
