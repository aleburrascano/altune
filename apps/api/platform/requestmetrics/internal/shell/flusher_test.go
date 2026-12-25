package shell_test

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func recordSeen(reg *shell.Recorder, seen core.Seen) {
	reg.Record(core.ParseRequest(seen))
}

func noRejectedRequestCarriedAToken(string) bool { return false }

func moduleOver(now func() time.Time, store ports.OutcomeStore) *requestmetrics.Module {
	return wiring.Build(wiring.Parts{Now: now, Store: store, Metrics: telemetry.NewRegistry(), CarriedToken: noRejectedRequestCarriedAToken})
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
	store := memory.NewOutcomeStore()
	m := moduleOver(fixedNow, store)
	recordOutcome(t, m, httpserver.Outcome{Method: http.MethodPost, Route: "/auth/v1/token", Status: 200})
	recordOutcome(t, m, httpserver.Outcome{Method: http.MethodPost, Route: "/auth/v1/token", Status: 429})

	for range 2 {
		if err := m.Flush(t.Context()); err != nil {
			t.Fatalf("Flush: %v", err)
		}
	}

	if got := countsOf(t, store, "POST /auth/v1/token"); got.Total() != 2 || got.Bad() != 1 {
		t.Errorf("counts after two flushes = %+v, want 2 total and 1 throttled, counted once", got)
	}
}

type countingAdds struct {
	*memory.OutcomeStore
	adds int
}

func (s *countingAdds) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	s.adds++
	if err := s.OutcomeStore.Add(ctx, deltas); err != nil {
		return fmt.Errorf("the counted add: %w", err)
	}
	return nil
}

func TestFlusher_AFlushWithNoRowToWriteAndNothingDroppedAsksTheStoreNothing(t *testing.T) {
	store := &countingAdds{OutcomeStore: memory.NewOutcomeStore()}
	m := moduleOver(fixedNow, store)

	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if want := 0; store.adds != want {
		t.Errorf("a flush with nothing recorded and nothing dropped called the store's Add %d times, want %d: with no row to write the store is not asked", store.adds, want)
	}
}

func TestFlusher_AFailedWriteKeepsTheCountsForTheNextFlush(t *testing.T) {
	store := memory.NewOutcomeStore()
	m := moduleOver(fixedNow, store)
	record(t, m, "/r", 0, 200)
	boom := errors.New("database down")
	store.FailWith(boom)

	if err := m.Flush(t.Context()); !errors.Is(err, boom) {
		t.Fatalf("Flush error = %v, want the store's error", err)
	}
	store.FailWith(nil)
	if err := m.Flush(t.Context()); err != nil {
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

func flushWithTheStoreDown(t *testing.T, m *requestmetrics.Module, store *memory.OutcomeStore) {
	t.Helper()
	store.FailWith(errors.New("database down"))
	defer store.FailWith(nil)
	if err := m.Flush(t.Context()); err == nil {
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
			store := memory.NewOutcomeStore()
			m := moduleOver(func() time.Time { return now }, store)
			for _, at := range c.recordedAt {
				now = at
				record(t, m, "/r", 0, 200)
			}
			if !c.failedFlushAt.IsZero() {
				now = c.failedFlushAt
				flushWithTheStoreDown(t, m, store)
			}

			now = c.flushAt
			if err := m.Flush(t.Context()); err != nil {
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
	store := memory.NewOutcomeStore()
	m := moduleOver(func() time.Time { return now }, store)
	for _, at := range []time.Time{flushAt, flushAt.Add(time.Hour)} {
		now = at
		record(t, m, "/a", 0, 200)
		record(t, m, "/b", 0, 200)
	}
	store.FailWith(errors.New("database down"))

	err := m.Flush(t.Context())

	want := "requestmetrics: flush 4 route outcome rows of the hours 2026-12-11T10:00:00Z to 2026-12-11T11:00:00Z, kept for the next flush: database down"
	if err == nil || err.Error() != want {
		t.Errorf("Flush error = %v, want %q", err, want)
	}
}

func TestFlusher_SaysWhatItDroppedWhenAnOutageOutlastsTheHoursTheLedgerKeeps(t *testing.T) {
	ten := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	var now time.Time
	store := memory.NewOutcomeStore()
	m := moduleOver(func() time.Time { return now }, store)
	store.FailWith(errors.New("database down"))
	var atTheFirstDrop error
	for h := range 39 {
		now = ten.Add(time.Duration(h) * time.Hour)
		record(t, m, "/r", 0, 200)
		atTheFirstDrop = m.Flush(t.Context())
	}
	store.FailWith(nil)

	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush once the store is back: %v", err)
	}

	want := "dropped 1 route outcome rows of the hours 2026-12-11T10:00:00Z to 2026-12-11T10:00:00Z, since the ledger keeps at most 38 hours"
	if !errors.Is(atTheFirstDrop, core.ErrOutcomesDropped) || !strings.Contains(atTheFirstDrop.Error(), want) {
		t.Errorf("Flush in the 39th hour of an outage = %q, want ErrOutcomesDropped that says %q", atTheFirstDrop, want)
	}
	if lost, kept := totalIn(t, store, "GET /r", ten), totalIn(t, store, "GET /r", ten.Add(time.Hour)); lost != 0 || kept != 1 {
		t.Errorf("written for 10:00 and 11:00 = %d and %d, want 0 and 1: the oldest hour is the one dropped", lost, kept)
	}
}

func TestFlusher_SaysWhatTheLedgerDroppedWhateverTheStoreAnswers(t *testing.T) {
	ten := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	answers := map[string]struct {
		store error
		also  error
	}{
		"the store writes the rest":  {},
		"the store is down":          {store: errors.New("database down"), also: errors.New("database down")},
		"the store refuses the rest": {store: fmt.Errorf("a count past a bigint: %w", core.ErrOutcomeRefused), also: core.ErrOutcomeRefused},
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			var now time.Time
			store := memory.NewOutcomeStore()
			m := moduleOver(func() time.Time { return now }, &firstAddThen{OutcomeStore: store, first: func(context.Context, []core.OutcomeDelta) error { return answer.store }})
			for h := range 39 {
				now = ten.Add(time.Duration(h) * time.Hour)
				record(t, m, "/r", 0, 200)
			}

			err := m.Flush(t.Context())

			said := "dropped 1 route outcome rows of the hours 2026-12-11T10:00:00Z to 2026-12-11T10:00:00Z"
			if !errors.Is(err, core.ErrOutcomesDropped) || !strings.Contains(fmt.Sprint(err), said) || (answer.also != nil && !strings.Contains(err.Error(), answer.also.Error())) {
				t.Errorf("Flush after 39 hours with no flush = %v, want ErrOutcomesDropped that says %q, beside the store's own answer %v", err, said, answer.also)
			}
		})
	}
}

type firstAddThen struct {
	*memory.OutcomeStore
	first func(ctx context.Context, deltas []core.OutcomeDelta) error
	done  bool
}

func (s *firstAddThen) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	if !s.done {
		s.done = true
		return s.first(ctx, deltas)
	}
	if err := s.OutcomeStore.Add(ctx, deltas); err != nil {
		return fmt.Errorf("the add after the first: %w", err)
	}
	return nil
}

func TestFlusher_AWriteThatTimesOutAfterItCommittedIsCountedTwice(t *testing.T) {
	store := memory.NewOutcomeStore()
	late := &firstAddThen{OutcomeStore: store, first: func(ctx context.Context, deltas []core.OutcomeDelta) error {
		if err := store.Add(ctx, deltas); err != nil {
			return fmt.Errorf("the write before the late answer: %w", err)
		}
		return context.DeadlineExceeded
	}}
	m := moduleOver(fixedNow, late)
	record(t, m, "/r", 0, 200)
	if err := m.Flush(t.Context()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Flush with a late answer = %v, want its deadline error", err)
	}

	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if got := countsOf(t, store, "GET /r").Total(); got != 2 {
		t.Errorf("total of one request whose write committed and then timed out = %d, want 2: a flush counts at least once, and this case twice", got)
	}
}

func TestFlusher_DropsABatchTheStoreRefusesInsteadOfRetryingItEveryMinute(t *testing.T) {
	store := memory.NewOutcomeStore()
	refusing := &firstAddThen{OutcomeStore: store, first: func(context.Context, []core.OutcomeDelta) error {
		return fmt.Errorf("add route outcomes: a count past the range of a bigint: %w", core.ErrOutcomeRefused)
	}}
	m := moduleOver(fixedNow, refusing)
	record(t, m, "/r", 0, 200)

	err := m.Flush(t.Context())

	if !errors.Is(err, core.ErrOutcomeRefused) || !strings.Contains(err.Error(), "dropped") {
		t.Errorf("Flush of a refused batch = %v, want ErrOutcomeRefused that says the rows were dropped", err)
	}
	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if kept := countsOf(t, store, "GET /r").Total(); kept != 0 {
		t.Errorf("requests written after a refused flush = %d, want 0: a refusal fails the same way on every retry", kept)
	}
}

func TestFlusher_AStoreThatNeverAnswersEndsAtTheDeadlineAndKeepsTheCounts(t *testing.T) {
	store := memory.NewOutcomeStore()
	hung := &firstAddThen{OutcomeStore: store, first: func(ctx context.Context, _ []core.OutcomeDelta) error {
		<-ctx.Done()
		return fmt.Errorf("add route outcomes: %w", ctx.Err())
	}}
	m := moduleOver(fixedNow, hung)
	record(t, m, "/r", 0, 200)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	ended := make(chan error, 1)
	wg := timingtest.NewGroup(t)
	wg.Go(t.Context(), func() { ended <- m.Flush(ctx) })

	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Flush against a store that never answers = %v, want it to end with the context", err)
		}
	case <-timingtest.After(5 * time.Second):
		t.Fatalf("Flush against a store that never answers had not ended 5 s after its context was cancelled")
	}
	wg.Wait()

	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if got := countsOf(t, store, "GET /r").Total(); got != 1 {
		t.Errorf("total after a flush that hung until its deadline = %d, want the one request kept", got)
	}
}

func TestFlusher_ARequestRecordedWhileAWriteFailsIsCountedOnce(t *testing.T) {
	store := memory.NewOutcomeStore()
	var m *requestmetrics.Module
	failing := &firstAddThen{OutcomeStore: store, first: func(ctx context.Context, _ []core.OutcomeDelta) error {
		_, done := m.Observe(httptest.NewRequestWithContext(ctx, http.MethodGet, "/r", http.NoBody))
		done(httpserver.Outcome{Method: http.MethodGet, Route: "/r", Status: 200})
		return errors.New("database down")
	}}
	m = moduleOver(fixedNow, failing)
	record(t, m, "/r", 0, 200)
	if err := m.Flush(t.Context()); err == nil {
		t.Fatal("Flush with the store down = nil, want its error")
	}

	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if got := countsOf(t, store, "GET /r").Total(); got != 2 {
		t.Errorf("total of a request restored and one recorded while the write failed = %d, want 2, each once", got)
	}
}

func TestFlusher_SaysWhenItWroteNoneOfItsRows(t *testing.T) {
	ten := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	answers := map[string]struct {
		store     error
		hours     int
		wroteNone bool
	}{
		"a store that is down wrote none":                          {store: errors.New("database down"), hours: 1, wroteNone: true},
		"a store that refuses them wrote none":                     {store: fmt.Errorf("a count past a bigint: %w", core.ErrOutcomeRefused), hours: 1, wroteNone: true},
		"a store that wrote them after the ledger dropped an hour": {hours: 39, wroteNone: false},
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			var now time.Time
			store := memory.NewOutcomeStore()
			m := moduleOver(func() time.Time { return now }, &firstAddThen{OutcomeStore: store, first: func(context.Context, []core.OutcomeDelta) error { return answer.store }})
			for h := range answer.hours {
				now = ten.Add(time.Duration(h) * time.Hour)
				record(t, m, "/r", 0, 200)
			}

			err := m.Flush(t.Context())

			if err == nil || errors.Is(err, core.ErrOutcomesNotWritten) != answer.wroteNone {
				t.Errorf("Flush of %d hours = %v, want an error that is ErrOutcomesNotWritten: %t", answer.hours, err, answer.wroteNone)
			}
		})
	}
}
