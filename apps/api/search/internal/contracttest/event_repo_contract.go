package contracttest

import (
	eventcore "altune/api/search/internal/core/event"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
)

type EventRepoUnderTest interface {
	ports.EventStore
	NoResultSearches(ctx context.Context, since time.Time, limit int) ([]ports.QueryCount, error)
	NewUser(t *testing.T) ids.UserId
}

const eventQueryLimit = 1000

func EventRepoContract(t *testing.T, newRepo func(t *testing.T) EventRepoUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, EventRepoUnderTest){
		"no-result searches are counted per query, most frequent first": contractNoResultSearchesAreCounted,
		"a search that found results is not a no-result search":         contractFoundSearchIsNotNoResult,
		"a search older than the window is not counted":                 contractOldSearchIsOutsideTheWindow,
		"an event appended twice under one id is counted once":          contractEventIdIsIdempotent,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRepo(t)) })
	}
}

func uniqueQuery() string { return "contract-" + uuid.NewString() }

func appendEventOrFail(t *testing.T, r EventRepoUnderTest, event eventcore.InteractionEvent) {
	t.Helper()
	if err := r.Append(t.Context(), event); err != nil {
		t.Fatalf("Append: %v", err)
	}
}

func searchEvent(user ids.UserId, query string, zeroResult bool, at time.Time) eventcore.InteractionEvent {
	return eventcore.InteractionEvent{
		UserId:     user,
		Type:       eventcore.InteractionTypeSearchPerformed,
		QueryNorm:  query,
		SearchId:   eventcore.SearchID(uuid.NewString()),
		OccurredAt: at,
		Payload:    eventcore.EventPayload{eventcore.PayloadKeyZeroResult: json.RawMessage(strconv.FormatBool(zeroResult))},
	}
}

func countsFor(t *testing.T, counts []ports.QueryCount, err error, queries ...string) map[string]int {
	t.Helper()
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	mine := map[string]int{}
	for _, c := range counts {
		for _, q := range queries {
			if c.QueryNorm == q {
				mine[q] = c.Count
			}
		}
	}
	return mine
}

const eventWindowSpan = time.Hour

func eventWindow() time.Time { return clock.Now().Add(-eventWindowSpan) }

func contractNoResultSearchesAreCounted(t *testing.T, r EventRepoUnderTest) {
	user, now := r.NewUser(t), clock.Now()
	rare, common := uniqueQuery(), uniqueQuery()
	appendEventOrFail(t, r, searchEvent(user, rare, true, now))
	for range 2 {
		appendEventOrFail(t, r, searchEvent(user, common, true, now))
	}

	counts, err := r.NoResultSearches(t.Context(), eventWindow(), eventQueryLimit)

	if got := countsFor(t, counts, err, rare, common); got[common] != 2 || got[rare] != 1 {
		t.Errorf("counts = %v, want %s:2 and %s:1", got, common, rare)
	}
	if first, second := positionOf(counts, common), positionOf(counts, rare); first > second {
		t.Errorf("%s ranks after %s, want the more frequent query first", common, rare)
	}
}

func positionOf(counts []ports.QueryCount, query string) int {
	for i, c := range counts {
		if c.QueryNorm == query {
			return i
		}
	}
	return len(counts)
}

func contractFoundSearchIsNotNoResult(t *testing.T, r EventRepoUnderTest) {
	user, query := r.NewUser(t), uniqueQuery()
	appendEventOrFail(t, r, searchEvent(user, query, false, clock.Now()))

	counts, err := r.NoResultSearches(t.Context(), eventWindow(), eventQueryLimit)

	if got := countsFor(t, counts, err, query); len(got) != 0 {
		t.Errorf("counts = %v, want %s absent", got, query)
	}
}

func contractOldSearchIsOutsideTheWindow(t *testing.T, r EventRepoUnderTest) {
	user, query := r.NewUser(t), uniqueQuery()
	appendEventOrFail(t, r, searchEvent(user, query, true, clock.Now().Add(-2*eventWindowSpan)))

	counts, err := r.NoResultSearches(t.Context(), eventWindow(), eventQueryLimit)

	if got := countsFor(t, counts, err, query); len(got) != 0 {
		t.Errorf("counts = %v, want %s absent", got, query)
	}
}

func contractEventIdIsIdempotent(t *testing.T, r EventRepoUnderTest) {
	user, query := r.NewUser(t), uniqueQuery()
	event := searchEvent(user, query, true, clock.Now())
	event.EventId = eventcore.EventID(uuid.NewString())

	appendEventOrFail(t, r, event)
	appendEventOrFail(t, r, event)

	counts, err := r.NoResultSearches(t.Context(), eventWindow(), eventQueryLimit)
	if got := countsFor(t, counts, err, query); got[query] != 1 {
		t.Errorf("counts = %v, want %s counted once", got, query)
	}
}
