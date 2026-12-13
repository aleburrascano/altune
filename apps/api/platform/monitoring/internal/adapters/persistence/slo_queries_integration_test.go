package persistence_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/dbtest"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type synthEvent struct {
	Table         string         `json:"table"`
	EventType     string         `json:"event_type"`
	CorrelationID string         `json:"correlation_id"`
	SearchID      string         `json:"search_id"`
	OffsetMs      int            `json:"offset_ms"`
	Payload       map[string]any `json:"payload"`
	Platform      string         `json:"platform"`
}

func (e synthEvent) platformOrWeb() string {
	if e.Platform == "" {
		return "web"
	}
	return e.Platform
}

func searchIDColumn(e synthEvent) string {
	if e.SearchID == "" {
		return ""
	}
	return ", search_id"
}

func searchIDValue(e synthEvent) string {
	if e.SearchID == "" {
		return ""
	}
	return ", $8::uuid"
}

type synthJourneys struct {
	Name string       `json:"name"`
	Good []synthEvent `json:"good"`
	Bad  []synthEvent `json:"bad"`
}

const (
	synthUser = "00000000-0000-4000-8000-000000000a11"
	openTable = "open_client_events"
)

var (
	synthBase  = time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC)
	synthSince = synthBase.Add(-time.Hour)
	synthUntil = synthBase.Add(48 * time.Hour)
)

func readSynth(t *testing.T) map[string]synthJourneys {
	t.Helper()
	raw, err := os.ReadFile("testdata/slo_synth.generated.json")
	if err != nil {
		t.Fatalf("read the generated journeys: %v", err)
	}
	var file struct {
		SLOs []synthJourneys `json:"slos"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode the generated journeys: %v", err)
	}
	byName := make(map[string]synthJourneys, len(file.SLOs))
	for _, journeys := range file.SLOs {
		byName[journeys.Name] = journeys
	}
	return byName
}

func seedJourney(t *testing.T, tx pgx.Tx, events []synthEvent, syncedFromProd bool) {
	t.Helper()
	kept := slices.DeleteFunc(slices.Clone(events), func(event synthEvent) bool {
		return syncedFromProd && event.Table == openTable
	})
	for _, event := range kept {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			t.Fatalf("encode payload: %v", err)
		}
		if event.Table == openTable {
			seedOpenEvent(t, tx, event)
			continue
		}
		args := []any{
			synthUser, event.EventType, event.CorrelationID, string(payload),
			synthBase.Add(time.Duration(event.OffsetMs) * time.Millisecond), syncedFromProd, event.platformOrWeb(),
		}
		if event.SearchID != "" {
			args = append(args, event.SearchID)
		}
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO `+event.Table+` (user_id, event_type, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod`+searchIDColumn(event)+`)
			 VALUES ($1, $2, $3, $4::jsonb, $5, $7, '1.0', $6`+searchIDValue(event)+`)`,
			args...); err != nil {
			t.Fatalf("seed %s %s: %v", event.Table, event.EventType, err)
		}
	}
}

func runQuery(t *testing.T, tx pgx.Tx, sql, column string) (good, total int64) {
	t.Helper()
	rows, err := tx.Query(t.Context(), sql, synthSince, synthUntil)
	if err != nil {
		t.Fatalf("run the query: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowToMap)
	if err != nil {
		t.Fatalf("read the query result: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("the query returned %d rows, want 1 (one platform and version)", len(got))
	}
	return got[0][column].(int64), got[0]["total"].(int64)
}

func queriesByID() map[domain.SLOQueryID]string {
	byID := make(map[domain.SLOQueryID]string)
	for _, q := range domain.SLOQueries() {
		byID[q.ID] = q.SQL
	}
	return byID
}

func inTx(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	return dbtest.TxOn(t.Context(), t, pool)
}

func TestSLOQueries_EverySLOCountsOneGoodAndOneBadJourneyOnTheRealSchema(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	journeys := readSynth(t)
	queries := queriesByID()
	tablesCovered := map[string]bool{}
	for _, spec := range domain.SLOSpecs() {
		if spec.Shape == "route" {
			continue
		}
		t.Run(spec.Name, func(t *testing.T) {
			pair, ok := journeys[spec.Name]
			if !ok {
				t.Fatalf("the generated journeys hold none for %s", spec.Name)
			}
			markTables(tablesCovered, pair)
			checkPair(t, inTx(t, pool), spec, pair, queries[spec.Query])
		})
	}
	for _, table := range []string{"client_events", "search_events", openTable} {
		if !tablesCovered[table] {
			t.Errorf("no SLO journey was seeded in %s, so its channel is unproven", table)
		}
	}
}

func markTables(covered map[string]bool, pair synthJourneys) {
	for _, event := range append(append([]synthEvent(nil), pair.Good...), pair.Bad...) {
		covered[event.Table] = true
	}
}

func checkPair(t *testing.T, tx pgx.Tx, spec domain.SLOSpec, pair synthJourneys, sql string) {
	t.Helper()
	seedJourney(t, tx, pair.Good, false)
	seedJourney(t, tx, pair.Bad, false)

	good, total := runQuery(t, tx, sql, spec.Column)

	if good != 1 || total != 2 {
		t.Errorf("%s counted good=%d total=%d, want good=1 total=2", spec.Name, good, total)
	}
}

func TestSLOQueries_RowsCopiedFromProdDoNotMoveTheCounts(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	journeys := readSynth(t)
	queries := queriesByID()
	for _, spec := range domain.SLOSpecs() {
		if spec.Shape == "route" {
			continue
		}
		t.Run(spec.Name, func(t *testing.T) {
			pair := journeys[spec.Name]
			tx := inTx(t, pool)
			seedJourney(t, tx, pair.Bad, false)
			before, beforeTotal := runQuery(t, tx, queries[spec.Query], spec.Column)

			seedJourney(t, tx, answersEarly(pair.Good, pair.Bad[0].CorrelationID), true)
			seedJourney(t, tx, withCorrelation(pair.Bad, "00000000-0000-4000-8000-0000000000e1"), true)
			after, afterTotal := runQuery(t, tx, queries[spec.Query], spec.Column)

			if after != before || afterTotal != beforeTotal {
				t.Errorf("copied rows moved the counts from good=%d total=%d to good=%d total=%d", before, beforeTotal, after, afterTotal)
			}
		})
	}
}

func seedOpenEvent(t *testing.T, tx pgx.Tx, event synthEvent) {
	t.Helper()
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	if _, err := tx.Exec(t.Context(),
		`INSERT INTO open_client_events (event_type, event_id, correlation_id, payload, occurred_at, platform, app_version)
		 VALUES ($1, gen_random_uuid(), $2, $3::jsonb, $4, $5, '1.0')`,
		event.EventType, event.CorrelationID, string(payload), synthBase.Add(time.Duration(event.OffsetMs)*time.Millisecond), event.platformOrWeb()); err != nil {
		t.Fatalf("seed the open %s: %v", event.EventType, err)
	}
}

func TestSLOQueries_ASignedOutStartJoinsItsSignedInEndByCorrelationIdAlone(t *testing.T) {
	dbtest.RequireIntegration(t)
	const slo = "account-signin-1s"
	const correlation = "00000000-0000-4000-8000-0000000000c1"
	pair := readSynth(t)[slo]
	var spec domain.SLOSpec
	for _, candidate := range domain.SLOSpecs() {
		if candidate.Name == slo {
			spec = candidate
		}
	}
	journey := withCorrelation(pair.Good, correlation)
	if journey[0].Table != openTable || journey[len(journey)-1].Table == openTable {
		t.Fatalf("%s must start in %s and end in a signed-in table, got %s then %s", slo, openTable, journey[0].Table, journey[len(journey)-1].Table)
	}
	tx := inTx(t, dbtest.Pool(t))
	seedJourney(t, tx, journey, false)

	good, total := runQuery(t, tx, queriesByID()[spec.Query], spec.Column)

	if good != 1 || total != 1 {
		t.Errorf("%s counted good=%d total=%d, want good=1 total=1", slo, good, total)
	}
}

func TestSLOQueries_AnIOSOnlySLODoesNotCountAWebStart(t *testing.T) {
	dbtest.RequireIntegration(t)
	const slo = "offline-open-1s"
	pair := readSynth(t)[slo]
	var spec domain.SLOSpec
	for _, candidate := range domain.SLOSpecs() {
		if candidate.Name == slo {
			spec = candidate
		}
	}
	web := withCorrelation(pair.Bad, "00000000-0000-4000-8000-0000000000d1")
	for i := range web {
		web[i].Platform = "web"
	}
	tx := inTx(t, dbtest.Pool(t))
	seedJourney(t, tx, pair.Good, false)
	seedJourney(t, tx, web, false)

	good, total := runQuery(t, tx, queriesByID()[spec.Query], spec.Column)

	if good != 1 || total != 1 {
		t.Errorf("%s counted good=%d total=%d with a web open beside an iOS one, want good=1 total=1", slo, good, total)
	}
}

func withCorrelation(events []synthEvent, correlation string) []synthEvent {
	out := make([]synthEvent, len(events))
	for i, event := range events {
		event.CorrelationID = correlation
		if event.SearchID != "" {
			event.SearchID = correlation
		}
		out[i] = event
	}
	return out
}

func answersEarly(events []synthEvent, correlation string) []synthEvent {
	out := withCorrelation(events, correlation)
	for i := range out {
		if i > 0 {
			out[i].OffsetMs = 1
		}
	}
	return out
}
