package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/core/history"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

const historyPath = "/search/history"

const secretSearchText = "very private query 7f3a"

func historyEntry(query string, at time.Time) *history.SearchHistoryEntry {
	return &history.SearchHistoryEntry{ID: ids.NewEntityId(), UserId: discTestUserId, Query: query, QueryNorm: strings.ToLower(query), ExecutedAt: at}
}

func listedHistory(t *testing.T, p searchPaths, query string) httpserver.List[handler.SearchHistoryItemDTO] {
	t.Helper()
	rec := discServe(t, p.router, http.MethodGet, historyPath+query, nil)
	discAssertStatus(t, rec, http.StatusOK)
	var resp httpserver.List[handler.SearchHistoryItemDTO]
	discDecodeJSON(t, rec, &resp)
	return resp
}

func TestHistory_ListsTheSeededEntriesWithTheirTotal(t *testing.T) {
	for _, seeded := range []int{3, 0} {
		p := newSearchPaths(t)
		for range seeded {
			p.history.entries = append(p.history.entries, historyEntry("test query", clock.Now().UTC()))
		}

		resp := listedHistory(t, p, "?limit=10")

		if len(resp.Items) != seeded || resp.Total != seeded {
			t.Errorf("seeded %d: listed %d items with total %d", seeded, len(resp.Items), resp.Total)
		}
	}
}

func TestHistory_TheTimeIsSentInUTCWithMilliseconds(t *testing.T) {
	p := newSearchPaths(t)
	p.history.entries = []*history.SearchHistoryEntry{historyEntry("Radiohead", time.Date(2026, 7, 24, 15, 30, 45, 123_000_000, time.FixedZone("CEST", 2*3600)))}

	resp := listedHistory(t, p, "?limit=10")

	if len(resp.Items) != 1 || resp.Items[0].ExecutedAt != "2026-07-24T13:30:45.123Z" {
		t.Errorf("listed %+v, want one entry at 2026-07-24T13:30:45.123Z", resp.Items)
	}
}

func TestHistory_TheLimitDefaultsPassesThroughAndIsCapped(t *testing.T) {
	for query, want := range map[string]int{"": 10, "?limit=7": 7, "?limit=100": 100, "?limit=0": 10} {
		t.Run(query, func(t *testing.T) {
			p := newSearchPaths(t)

			listedHistory(t, p, query)

			if p.history.lastLimit != want {
				t.Errorf("repo limit = %d, want %d", p.history.lastLimit, want)
			}
		})
	}
	for _, query := range []string{"?limit=101", "?limit=abc"} {
		t.Run(query, func(t *testing.T) {
			p := newSearchPaths(t)

			rec := discServe(t, p.router, http.MethodGet, historyPath+query, nil)

			assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_param")
			if p.history.lastLimit != 0 {
				t.Errorf("repo limit = %d, want the repository untouched", p.history.lastLimit)
			}
		})
	}
}

func TestHistory_AClearEmptiesTheList(t *testing.T) {
	p := newSearchPaths(t)
	for range 3 {
		p.history.entries = append(p.history.entries, historyEntry("test query", clock.Now().UTC()))
	}

	discAssertStatus(t, discServe(t, p.router, http.MethodDelete, historyPath, nil), http.StatusNoContent)

	if resp := listedHistory(t, p, "?limit=10"); len(resp.Items) != 0 {
		t.Errorf("listed %d items after the clear, want none", len(resp.Items))
	}
}

func TestHistory_ASubmittedQueryIsSavedTrimmedOnce(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodPost, historyPath, discJsonBody(t, map[string]string{"query": "  Radiohead "}))

	discAssertStatus(t, rec, http.StatusNoContent)
	if len(p.history.entries) != 1 || p.history.entries[0].Query != "Radiohead" || p.history.entries[0].QueryNorm != "radiohead" {
		t.Fatalf("saved %+v, want Radiohead once", p.history.entries)
	}
}

func TestHistory_ABadSubmissionIsRefusedAndNothingSaved(t *testing.T) {
	for name, body := range map[string]any{
		"blank query":               map[string]string{"query": "   "},
		"missing query":             map[string]string{},
		"query over the length cap": map[string]string{"query": strings.Repeat("a", 201)},
		"body is not an object":     "radiohead",
	} {
		t.Run(name, func(t *testing.T) {
			p := newSearchPaths(t)

			discAssertStatus(t, discServe(t, p.router, http.MethodPost, historyPath, discJsonBody(t, body)), http.StatusBadRequest)
			if len(p.history.entries) != 0 {
				t.Errorf("saved %d entries, want 0", len(p.history.entries))
			}
		})
	}
}

func TestHistory_AStoreFailureKeepsItsTypedCode(t *testing.T) {
	classified := apierror.NewError(apierror.CodeServiceUnavailable, "history store unavailable")
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		for name, tc := range map[string]struct {
			err      error
			status   int
			wantCode string
		}{
			"classified":   {classified, http.StatusServiceUnavailable, "service.unavailable"},
			"unclassified": {errors.New("boom"), http.StatusInternalServerError, "internal"},
		} {
			t.Run(method+" "+name, func(t *testing.T) {
				p := newSearchPaths(t)
				p.history.err = tc.err

				assertErrorCode(t, discServe(t, p.router, method, historyPath, nil), tc.status, tc.wantCode)
			})
		}
	}
}

func assertRingHasNoSearchText(t *testing.T, records []logging.CapturedRecord) {
	t.Helper()
	for _, r := range records {
		if strings.Contains(r.Message, secretSearchText) {
			t.Fatalf("log message leaks search text: %q", r.Message)
		}
		for k, v := range r.Attrs {
			if strings.Contains(v, secretSearchText) {
				t.Fatalf("log attr %s leaks search text: %q", k, v)
			}
		}
	}
}

func TestHistory_AClearIsAuditedWithoutTheSearchText(t *testing.T) {
	ring := captureLogs(t)
	p := newSearchPaths(t)
	p.history.entries = []*history.SearchHistoryEntry{historyEntry(secretSearchText, clock.Now().UTC())}
	before := clock.Now().UTC()

	discAssertStatus(t, discServe(t, p.router, http.MethodDelete, historyPath, nil), http.StatusNoContent)

	r, ok := findRecord(ring, "discovery.search_history_cleared")
	if !ok {
		t.Fatalf("no discovery.search_history_cleared audit record; logs: %v", ring.Snapshot())
	}
	if r.Level != "INFO" || r.Attrs["user_id"] != discTestUserId.String() || r.Attrs["action"] != "clear_search_history" {
		t.Errorf("audit record = %+v, want INFO for the user with action clear_search_history", r)
	}
	at, err := time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", r.Attrs["at"])
	if err != nil {
		t.Fatalf("at = %q is not a timestamp: %v", r.Attrs["at"], err)
	}
	if at.Before(before.Add(-time.Second)) || at.After(clock.Now().UTC().Add(time.Second)) {
		t.Errorf("at = %v, want around request time %v", at, before)
	}
	assertRingHasNoSearchText(t, ring.Snapshot())
}

func TestHistory_AFailedClearIsAWarningWithoutItsCauseAndOneBoundaryRecord(t *testing.T) {
	ring := captureLogs(t)
	p := newSearchPaths(t)
	p.history.entries = []*history.SearchHistoryEntry{historyEntry(secretSearchText, clock.Now().UTC())}
	p.history.err = errors.New("db unavailable")

	discAssertStatus(t, discServe(t, p.router, http.MethodDelete, historyPath, nil), http.StatusInternalServerError)

	r, ok := findRecord(ring, "clear search history failed")
	if !ok {
		t.Fatalf("no clear search history failed record; logs: %v", ring.Snapshot())
	}
	if r.Level != "WARN" || r.Attrs["user_id"] != discTestUserId.String() || r.Attrs["action"] != "clear_search_history" {
		t.Errorf("audit record = %+v, want WARN for the user with action clear_search_history", r)
	}
	if cause, logged := r.Attrs["error"]; logged {
		t.Errorf("audit record carries the cause %q, which belongs to the boundary's record", cause)
	}
	if failed, ok := findRecord(ring, "request.failed"); !ok || !strings.Contains(failed.Attrs["error"], "db unavailable") {
		t.Errorf("want one request.failed record holding the cause; logs: %v", ring.Snapshot())
	}
	if _, ok := findRecord(ring, "discovery.search_history_cleared"); ok {
		t.Error("success audit record emitted for a failed clear")
	}
	assertRingHasNoSearchText(t, ring.Snapshot())
}
