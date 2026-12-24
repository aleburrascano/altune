package contracttest

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"testing"
	"time"
)

const ContractRoutePrefix = "contract-route"

const (
	contractSecondAdd   = 10 * time.Minute
	contractTwoHours    = 2 * time.Hour
	contractWindowStart = 40 * time.Minute
	contractWindowEnd   = 90 * time.Minute
)

var contractHour = time.Date(2001, 3, 1, 10, 0, 0, 0, time.UTC)

func OutcomeStoreContract(t *testing.T, newStore func(t *testing.T) ports.OutcomeStore) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.OutcomeStore){
		"two adds to the same hour add up":                 contractAddsAdd,
		"counts cover the hours from since to until only":  contractCountsCoverTheRange,
		"a status and a reason are told apart":             contractBadByStatusAndReason,
		"a route nothing was added for counts zero":        contractUnknownRoute,
		"a window starting inside an hour reads that hour": contractSinceInsideAnHour,
		"every status class counts toward the total":       contractEveryClassCounts,
		"one add writes each delta into its own hour":      contractEachDeltaKeepsItsHour,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newStore(t)) })
	}
}

func delta(route string, ok, rejected uint64, reasons map[string]uint64) core.OutcomeDelta {
	return core.OutcomeDelta{
		Route: route, Count2xx: ok, Count4xx: rejected, SumMs: 5 * (ok + rejected),
		Buckets: map[string]uint64{"5": ok + rejected}, Reasons: reasons,
	}
}

func addOrFail(t *testing.T, s ports.OutcomeStore, hour time.Time, d core.OutcomeDelta) {
	t.Helper()
	d.Hour = hour
	if err := s.Add(t.Context(), []core.OutcomeDelta{d}); err != nil {
		t.Fatalf("Add: %v", err)
	}
}

func countsOrFail(t *testing.T, s ports.OutcomeStore, q core.OutcomeQuery) core.OutcomeCounts {
	t.Helper()
	got, err := s.Counts(t.Context(), q)
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}
	return got
}

func contractAddsAdd(t *testing.T, s ports.OutcomeStore) {
	route := ContractRoutePrefix + "-add"
	addOrFail(t, s, contractHour, delta(route, 8, 2, map[string]uint64{"expired": 2}))
	addOrFail(t, s, contractHour.Add(contractSecondAdd), delta(route, 4, 1, map[string]uint64{"expired": 1, "revoked": 0}))

	got := countsOrFail(t, s, core.OutcomeQuery{Route: route, NotReason: "expired", Since: contractHour, Until: contractHour.Add(time.Hour)})

	if got.Total != 15 || got.Bad != 3 {
		t.Errorf("counts after two adds = %+v, want 15 total and 3 bad", got)
	}
}

func contractCountsCoverTheRange(t *testing.T, s ports.OutcomeStore) {
	route := ContractRoutePrefix + "-range"
	for i := range 3 {
		addOrFail(t, s, contractHour.Add(time.Duration(i)*time.Hour), delta(route, 10, 0, nil))
	}

	got := countsOrFail(t, s, core.OutcomeQuery{Route: route, NotReason: "expired", Since: contractHour.Add(time.Hour), Until: contractHour.Add(contractTwoHours)})

	if got.Total != 10 {
		t.Errorf("total of the one hour asked for = %d, want 10", got.Total)
	}
}

func contractBadByStatusAndReason(t *testing.T, s ports.OutcomeStore) {
	route := ContractRoutePrefix + "-bad"
	addOrFail(t, s, contractHour, delta(route, 7, 3, map[string]uint64{"status_429": 2, "expired": 1}))
	window := core.OutcomeQuery{Route: route, Since: contractHour, Until: contractHour.Add(time.Hour)}

	byStatus := window
	byStatus.NotStatus = 429
	byReason := window
	byReason.NotReason = "expired"

	if got := countsOrFail(t, s, byStatus); got.Bad != 2 || got.Total != 10 {
		t.Errorf("not status 429 = %+v, want 2 bad of 10", got)
	}
	if got := countsOrFail(t, s, byReason); got.Bad != 1 || got.Total != 10 {
		t.Errorf("not reason expired = %+v, want 1 bad of 10", got)
	}
}

func contractUnknownRoute(t *testing.T, s ports.OutcomeStore) {
	got := countsOrFail(t, s, core.OutcomeQuery{Route: ContractRoutePrefix + "-none", NotStatus: 429, Since: contractHour, Until: contractHour.Add(time.Hour)})

	if got != (core.OutcomeCounts{}) {
		t.Errorf("counts of a route never added = %+v, want zero", got)
	}
}

func contractSinceInsideAnHour(t *testing.T, s ports.OutcomeStore) {
	route := ContractRoutePrefix + "-inside"
	addOrFail(t, s, contractHour, delta(route, 6, 0, nil))

	got := countsOrFail(t, s, core.OutcomeQuery{Route: route, NotStatus: 429, Since: contractHour.Add(contractWindowStart), Until: contractHour.Add(contractWindowEnd)})

	if got.Total != 6 {
		t.Errorf("total of a window that starts inside the hour = %d, want the whole hour's 6", got.Total)
	}
}

func contractEveryClassCounts(t *testing.T, s ports.OutcomeStore) {
	route := ContractRoutePrefix + "-classes"
	addOrFail(t, s, contractHour, core.OutcomeDelta{Route: route, Count2xx: 1, Count4xx: 2, Count5xx: 4})

	got := countsOrFail(t, s, core.OutcomeQuery{Route: route, NotStatus: 500, Since: contractHour, Until: contractHour.Add(time.Hour)})

	if got.Total != 7 {
		t.Errorf("total of one 2xx, two 4xx and four 5xx = %d, want 7", got.Total)
	}
}

func contractEachDeltaKeepsItsHour(t *testing.T, s ports.OutcomeStore) {
	route := ContractRoutePrefix + "-hours"
	early, late := delta(route, 3, 0, nil), delta(route, 5, 0, nil)
	early.Hour, late.Hour = contractHour, contractHour.Add(time.Hour)
	if err := s.Add(t.Context(), []core.OutcomeDelta{early, late}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	inEarly := countsOrFail(t, s, core.OutcomeQuery{Route: route, NotStatus: 429, Since: contractHour, Until: contractHour.Add(time.Hour)})
	inLate := countsOrFail(t, s, core.OutcomeQuery{Route: route, NotStatus: 429, Since: contractHour.Add(time.Hour), Until: contractHour.Add(contractTwoHours)})

	if inEarly.Total != 3 || inLate.Total != 5 {
		t.Errorf("totals of the two hours = %d and %d, want 3 and 5: each delta in its own hour", inEarly.Total, inLate.Total)
	}
}
