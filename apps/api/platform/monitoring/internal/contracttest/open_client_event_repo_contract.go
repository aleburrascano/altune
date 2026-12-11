package contracttest

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"testing"
	"time"

	"github.com/google/uuid"
)

type OpenClientEventRepoUnderTest interface {
	ports.OpenClientEventStore
	Count(t *testing.T) int
}

func OpenClientEventRepoContract(t *testing.T, newRepo func(t *testing.T) OpenClientEventRepoUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, OpenClientEventRepoUnderTest){
		"a repeated event id is stored once":               contractOpenRepeatedEventIDIsStoredOnce,
		"prune removes only rows older than the retention": contractOpenPruneKeepsRowsInsideTheRetention,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRepo(t)) })
	}
}

func openEvent(at time.Time) domain.OpenClientEvent {
	return domain.OpenClientEvent{
		Type:       domain.OpenEventSigninSubmitted,
		EventId:    domain.ClientEventID(uuid.NewString()),
		OccurredAt: at,
		Platform:   "web",
		AppVersion: "1.2.3",
		Payload:    domain.Payload{},
	}
}

func contractOpenRepeatedEventIDIsStoredOnce(t *testing.T, r OpenClientEventRepoUnderTest) {
	event := openEvent(clock.Now())
	for range 2 {
		if err := r.Append(t.Context(), event); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	if got := r.Count(t); got != 1 {
		t.Fatalf("rows after a repeated event id = %d, want 1", got)
	}
}

func contractOpenPruneKeepsRowsInsideTheRetention(t *testing.T, r OpenClientEventRepoUnderTest) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{now.Add(-domain.OpenEventRetention - time.Minute), now.Add(-domain.OpenEventRetention + time.Minute)} {
		if err := r.Append(t.Context(), openEvent(at)); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}
	pruned, err := r.Prune(t.Context(), now)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}
	if got := r.Count(t); got != 1 || pruned != 1 {
		t.Errorf("rows = %d pruned = %d, want 1 and 1", got, pruned)
	}
}
