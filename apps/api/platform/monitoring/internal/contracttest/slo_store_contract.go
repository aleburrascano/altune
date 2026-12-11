package contracttest

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"testing"
	"time"
)

const ContractSLOPrefix = "contract-slo"

var (
	contractDay1 = time.Date(2001, 3, 1, 0, 0, 0, 0, time.UTC)
	contractDay2 = contractDay1.AddDate(0, 0, 1)
	contractDay3 = contractDay1.AddDate(0, 0, 2)
)

func SLOStoreContract(t *testing.T, newStore func(t *testing.T) ports.SLOStore) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.SLOStore){
		"an upsert of the same day twice leaves one set of counts":     contractUpsertIsIdempotent,
		"a later upsert replaces the counts instead of adding to them": contractUpsertReplaces,
		"totals sum platforms and versions over days since to until":   contractTotalsSumTheRange,
		"totals of an empty range are empty":                           contractTotalsOfNothing,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newStore(t)) })
	}
}

func upsertOrFail(t *testing.T, s ports.SLOStore, day time.Time, rows ...domain.SLODailyRow) {
	t.Helper()
	if err := s.UpsertDaily(t.Context(), day, rows); err != nil {
		t.Fatalf("UpsertDaily: %v", err)
	}
}

func totalOf(t *testing.T, s ports.SLOStore, slo string, since, until time.Time) domain.SLODailyTotal {
	t.Helper()
	totals, err := s.DailyTotals(t.Context(), since, until)
	if err != nil {
		t.Fatalf("DailyTotals: %v", err)
	}
	for _, total := range totals {
		if total.SLO == slo {
			return total
		}
	}
	return domain.SLODailyTotal{SLO: slo}
}

func contractUpsertIsIdempotent(t *testing.T, s ports.SLOStore) {
	row := domain.SLODailyRow{SLO: ContractSLOPrefix + "-a", Platform: "web", AppVersion: "1.0", Good: 8, Total: 10}
	upsertOrFail(t, s, contractDay1, row)
	upsertOrFail(t, s, contractDay1, row)

	got := totalOf(t, s, row.SLO, contractDay1, contractDay2)

	if got.Good != 8 || got.Total != 10 {
		t.Errorf("after two identical upserts = %+v, want 8 of 10", got)
	}
}

func contractUpsertReplaces(t *testing.T, s ports.SLOStore) {
	slo := ContractSLOPrefix + "-b"
	upsertOrFail(t, s, contractDay1, domain.SLODailyRow{SLO: slo, Platform: "web", AppVersion: "1.0", Good: 8, Total: 10})
	upsertOrFail(t, s, contractDay1, domain.SLODailyRow{SLO: slo, Platform: "web", AppVersion: "1.0", Good: 9, Total: 12})

	got := totalOf(t, s, slo, contractDay1, contractDay2)

	if got.Good != 9 || got.Total != 12 {
		t.Errorf("after a recompute = %+v, want 9 of 12", got)
	}
}

func contractTotalsSumTheRange(t *testing.T, s ports.SLOStore) {
	slo := ContractSLOPrefix + "-c"
	upsertOrFail(t, s, contractDay1,
		domain.SLODailyRow{SLO: slo, Platform: "web", AppVersion: "1.0", Good: 1, Total: 2},
		domain.SLODailyRow{SLO: slo, Platform: "ios", AppVersion: "2.0", Good: 3, Total: 4})
	upsertOrFail(t, s, contractDay2, domain.SLODailyRow{SLO: slo, Platform: "web", AppVersion: "1.0", Good: 5, Total: 6})
	upsertOrFail(t, s, contractDay3, domain.SLODailyRow{SLO: slo, Platform: "web", AppVersion: "1.0", Good: 100, Total: 100})

	got := totalOf(t, s, slo, contractDay1, contractDay3)

	if got.Good != 9 || got.Total != 12 {
		t.Errorf("totals = %+v, want 9 of 12 (the day equal to until is excluded)", got)
	}
}

func contractTotalsOfNothing(t *testing.T, s ports.SLOStore) {
	got := totalOf(t, s, ContractSLOPrefix+"-none", contractDay1, contractDay1)

	if got.Total != 0 || got.Good != 0 {
		t.Errorf("totals = %+v, want none", got)
	}
}
