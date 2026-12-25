package monitoringfromrequestmetrics_test

import (
	"altune/api/app/internal/adapters/monitoringfromrequestmetrics"
	"altune/api/platform/requestmetrics"
	"encoding/json"
	"testing"
)

type fixedStoreHealth struct{ health requestmetrics.StoreHealth }

func (f fixedStoreHealth) StoreHealth() requestmetrics.StoreHealth { return f.health }

func TestStoreHealth_ServesEachStoreHealthFieldUnderItsLiveMetricsKey(t *testing.T) {
	source := fixedStoreHealth{health: requestmetrics.StoreHealth{
		StoreCalls: map[string]int64{"add.ok": 3, "counts.unavailable": 1},
		StoreAdd: requestmetrics.StoreCallTimes{Count: 3, SumMs: 42, Buckets: []requestmetrics.BucketCount{
			{LeMs: "5", Count: 2}, {LeMs: "+Inf", Count: 1},
		}},
		StoreCounts: requestmetrics.StoreCallTimes{Count: 1, SumMs: 7, Buckets: []requestmetrics.BucketCount{{LeMs: "10", Count: 1}}},
		CarriedRows: 9,
	}}

	served, err := json.Marshal(monitoringfromrequestmetrics.NewStoreHealth(source).Snapshot())
	if err != nil {
		t.Fatalf("marshal the store health snapshot: %v", err)
	}

	want := `{"store_calls_total":{"add.ok":3,"counts.unavailable":1},` +
		`"store_add_ms":{"count":3,"sum_ms":42,"buckets":[{"le_ms":"5","count":2},{"le_ms":"+Inf","count":1}]},` +
		`"store_counts_ms":{"count":1,"sum_ms":7,"buckets":[{"le_ms":"10","count":1}]},` +
		`"flush_carried_rows":9}`
	if string(served) != want {
		t.Errorf("served store health = %s, want %s", served, want)
	}
}
