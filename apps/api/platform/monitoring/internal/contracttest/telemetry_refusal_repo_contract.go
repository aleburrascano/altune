package contracttest

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"testing"
	"time"
)

type RefusalRepoUnderTest interface {
	ports.RefusalStore
	Totals(t *testing.T) (rows, total int64)
}

func RefusalRepoContract(t *testing.T, newRepo func(t *testing.T) RefusalRepoUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, RefusalRepoUnderTest){
		"the same hour, platform and reason adds up in one row": contractRefusalsAddUpInOneRow,
		"prune removes only hours older than the retention":     contractRefusalsPruneKeepsTheRetention,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRepo(t)) })
	}
}

const refusalContractDay = 24 * time.Hour

var refusalContractHour = time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)

func refusalContractDelta(hour time.Time, platform domain.RefusalPlatform, count uint64) domain.RefusalDelta {
	return domain.RefusalDelta{
		Key:   domain.RefusalKey{Hour: hour, Channel: domain.RefusalChannelClient, Platform: platform, Reason: domain.RefusalRateLimited},
		Count: count,
	}
}

func contractRefusalsAddUpInOneRow(t *testing.T, r RefusalRepoUnderTest) {
	batch := []domain.RefusalDelta{
		refusalContractDelta(refusalContractHour, domain.RefusalPlatformWeb, 40),
		refusalContractDelta(refusalContractHour, domain.RefusalPlatformIOS, 2),
	}
	for range 3 {
		if err := r.Add(t.Context(), batch); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if rows, total := r.Totals(t); rows != 2 || total != 126 {
		t.Fatalf("rows = %d and total = %d, want 2 rows adding up to 126", rows, total)
	}
}

func contractRefusalsPruneKeepsTheRetention(t *testing.T, r RefusalRepoUnderTest) {
	now := refusalContractHour.Add(refusalContractDay)
	if err := r.Add(t.Context(), []domain.RefusalDelta{
		refusalContractDelta(now.Add(-domain.RefusalRetention-time.Hour), domain.RefusalPlatformWeb, 1),
		refusalContractDelta(now.Add(-domain.RefusalRetention+time.Hour), domain.RefusalPlatformWeb, 1),
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	pruned, err := r.Prune(t.Context(), now)
	if err != nil || pruned != 1 {
		t.Fatalf("Prune = %d, %v, want 1 row pruned", pruned, err)
	}
	if rows, _ := r.Totals(t); rows != 1 {
		t.Fatalf("rows after prune = %d, want the fresh one", rows)
	}
}
