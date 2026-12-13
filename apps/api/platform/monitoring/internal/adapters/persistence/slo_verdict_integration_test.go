package persistence_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/dbtest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const verdictSLO = "search-top-result-right"

type searchRow struct {
	search    string
	eventType string
	payload   string
	offset    time.Duration
}

func seedSearchRows(t *testing.T, tx pgx.Tx, rows []searchRow) {
	t.Helper()
	for _, row := range rows {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO search_events (user_id, event_type, search_id, payload, occurred_at, platform, app_version)
			 VALUES ($1, $2, $3::uuid, $4::jsonb, $5, 'web', '1.0')`,
			synthUser, row.eventType, row.search, row.payload, synthBase.Add(row.offset)); err != nil {
			t.Fatalf("seed %s: %v", row.eventType, err)
		}
	}
}

func verdictSpec(t *testing.T) domain.SLOSpec {
	t.Helper()
	for _, spec := range domain.SLOSpecs() {
		if spec.Name == verdictSLO {
			return spec
		}
	}
	t.Fatalf("%s is not a defined SLO", verdictSLO)
	return domain.SLOSpec{}
}

func TestSLOQueries_TopResultRightCountsOneVerdictPerSearch(t *testing.T) {
	dbtest.RequireIntegration(t)
	const (
		firstThenSecond = "00000000-0000-4000-8000-0000000000f1"
		lowerPick       = "00000000-0000-4000-8000-0000000000f2"
		refined         = "00000000-0000-4000-8000-0000000000f3"
		left            = "00000000-0000-4000-8000-0000000000f4"
	)
	tx := inTx(t, dbtest.Pool(t))
	seedSearchRows(t, tx, []searchRow{
		{firstThenSecond, "result_picked", `{"position":0}`, time.Second},
		{firstThenSecond, "result_picked", `{"position":3}`, 5 * time.Second},
		{firstThenSecond, "search_ended", `{"no_pick":false}`, 6 * time.Second},
		{lowerPick, "result_picked", `{"position":2}`, time.Second},
		{refined, "search_ended", `{"no_pick":true,"refined_ms":4000}`, time.Second},
		{left, "search_ended", `{"no_pick":true}`, time.Second},
	})
	spec := verdictSpec(t)

	good, total := runQuery(t, tx, queriesByID()[spec.Query], spec.Column)

	if good != 1 || total != 3 {
		t.Errorf("%s counted good=%d total=%d, want good=1 total=3", verdictSLO, good, total)
	}
}

func TestSLOQueries_TopResultRightJudgesTheFirstPickByTimeNotByInsertOrder(t *testing.T) {
	dbtest.RequireIntegration(t)
	const search = "00000000-0000-4000-8000-0000000000f5"
	tx := inTx(t, dbtest.Pool(t))
	seedSearchRows(t, tx, []searchRow{
		{search, "result_picked", `{"position":4}`, 5 * time.Second},
		{search, "result_picked", `{"position":0}`, time.Second},
	})
	spec := verdictSpec(t)

	good, total := runQuery(t, tx, queriesByID()[spec.Query], spec.Column)

	if good != 1 || total != 1 {
		t.Errorf("%s counted good=%d total=%d, want good=1 total=1", verdictSLO, good, total)
	}
}

func TestSLOQueries_TopResultRightCountsAPickBeforeARefineOnce(t *testing.T) {
	dbtest.RequireIntegration(t)
	const search = "00000000-0000-4000-8000-0000000000f6"
	tx := inTx(t, dbtest.Pool(t))
	seedSearchRows(t, tx, []searchRow{
		{search, "result_picked", `{"position":2}`, time.Second},
		{search, "search_ended", `{"no_pick":true,"refined_ms":900}`, 2 * time.Second},
	})
	spec := verdictSpec(t)

	good, total := runQuery(t, tx, queriesByID()[spec.Query], spec.Column)

	if good != 0 || total != 1 {
		t.Errorf("%s counted good=%d total=%d, want good=0 total=1", verdictSLO, good, total)
	}
}

func TestSLOQueries_TheThreeTopResultSLOsJudgeTheSameSearches(t *testing.T) {
	dbtest.RequireIntegration(t)
	const (
		first   = "00000000-0000-4000-8000-0000000000d1"
		third   = "00000000-0000-4000-8000-0000000000d2"
		fifth   = "00000000-0000-4000-8000-0000000000d3"
		refined = "00000000-0000-4000-8000-0000000000d4"
	)
	tx := inTx(t, dbtest.Pool(t))
	seedSearchRows(t, tx, []searchRow{
		{first, "result_picked", `{"position":0}`, time.Second},
		{third, "result_picked", `{"position":2}`, time.Second},
		{third, "result_picked", `{"position":0}`, 2 * time.Second},
		{fifth, "result_picked", `{"position":4}`, time.Second},
		{refined, "search_ended", `{"no_pick":true,"refined_ms":4000}`, time.Second},
	})
	want := map[string]int64{
		"search-top-result-right":        1,
		"search-top-result-aspirational": 1,
		"search-top-three":               2,
	}
	queries := queriesByID()

	for _, spec := range domain.SLOSpecs() {
		wantGood, judged := want[spec.Name]
		if !judged {
			continue
		}
		good, total := runQuery(t, tx, queries[spec.Query], spec.Column)
		if good != wantGood || total != 4 {
			t.Errorf("%s counted good=%d total=%d, want good=%d total=4", spec.Name, good, total, wantGood)
		}
		delete(want, spec.Name)
	}
	for name := range want {
		t.Errorf("%s is not a defined SLO", name)
	}
}

func verdictOverWindow(t *testing.T, tx pgx.Tx, from, to time.Time) (good, total int64) {
	t.Helper()
	spec := verdictSpec(t)
	rows, err := tx.Query(t.Context(), queriesByID()[spec.Query], from, to)
	if err != nil {
		t.Fatalf("run the query: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowToMap)
	if err != nil {
		t.Fatalf("read the query result: %v", err)
	}
	for _, row := range got {
		good += row[spec.Column].(int64)
		total += row["total"].(int64)
	}
	return good, total
}

func TestSLOQueries_TopResultRightCountsASearchThatCrossesMidnightInTheDayOfItsFirstVerdictRow(t *testing.T) {
	dbtest.RequireIntegration(t)
	const (
		crossing  = "00000000-0000-4000-8000-0000000000e1"
		notJudged = "00000000-0000-4000-8000-0000000000e2"
	)
	boundary := synthSince.Add(24 * time.Hour)
	before := boundary.Sub(synthBase)
	tx := inTx(t, dbtest.Pool(t))
	seedSearchRows(t, tx, []searchRow{
		{crossing, "result_picked", `{"position":3}`, before - 10*time.Second},
		{crossing, "result_picked", `{"position":0}`, before + 10*time.Second},
		{notJudged, "search_ended", `{"no_pick":false}`, before - 10*time.Second},
		{notJudged, "result_picked", `{"position":0}`, before + 10*time.Second},
	})

	dayOneGood, dayOneTotal := verdictOverWindow(t, tx, synthSince, boundary)
	dayTwoGood, dayTwoTotal := verdictOverWindow(t, tx, boundary, boundary.Add(24*time.Hour))

	if dayOneGood != 0 || dayOneTotal != 1 {
		t.Errorf("day one counted good=%d total=%d, want good=0 total=1", dayOneGood, dayOneTotal)
	}
	if dayTwoGood != 1 || dayTwoTotal != 1 {
		t.Errorf("day two counted good=%d total=%d, want good=1 total=1 (only the search with no earlier verdict row)", dayTwoGood, dayTwoTotal)
	}
}
