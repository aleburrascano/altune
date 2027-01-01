package history_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/history"
	shellhistory "altune/api/search/internal/shell/history"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewRecorder_RefusesAMissingRepository(t *testing.T) {
	if _, err := shellhistory.NewRecorder(nil, clock.Now, ids.Real); !errors.Is(err, core.ErrHistoryCollaboratorRequired) {
		t.Fatalf("err = %v, want history.ErrCollaboratorRequired", err)
	}
}

func TestRecorder_InsertFailureLogsUserAndSearchFingerprint(t *testing.T) {
	repo := &memory.FakeHistoryWriter{
		InsertFn: func(context.Context, *history.SearchHistoryEntry) error {
			return errors.New("db down")
		},
	}
	user := memory.NewUser()
	const raw = "zqxj private diagnosis clinic"
	ring := memory.CaptureDetachedLogs(t)

	shellhistory.MustNewRecorder(repo, clock.Now, ids.Real).Record(logging.ContextWithSubjectUser(t.Context(), user.String()), user, raw, raw, clock.Now())

	rec := memory.OnlyRecord(t, ring, "search.v2.history_persist_failed")
	if rec.Attrs["user_id"] != user.String() {
		t.Errorf("user_id = %q, want %q: the line must name whose history was lost", rec.Attrs["user_id"], user.String())
	}
	if rec.Attrs["search_text.fp"] == "" {
		t.Errorf("no search_text fingerprint to join the failure to the search, attrs = %v", rec.Attrs)
	}
	for _, form := range []string{raw, "diagnosis"} {
		if strings.Contains(rec.Attrs["search_text.fp"]+rec.Attrs["error"], form) {
			t.Errorf("failure line leaks search text %q: %v", form, rec.Attrs)
		}
	}
}

func TestRecorder_RecordSubmittedStampsTheEntryWithTheInjectedClockInUTC(t *testing.T) {
	at := time.Date(2026, 7, 8, 9, 10, 11, 0, time.FixedZone("plus2", 2*60*60))
	var got time.Time
	repo := &memory.FakeHistoryWriter{
		InsertFn: func(_ context.Context, e *history.SearchHistoryEntry) error {
			got = e.ExecutedAt
			return nil
		},
	}
	svc := shellhistory.MustNewRecorder(repo, clocktest.NewManual(at).Func(), ids.Real)

	if err := svc.RecordSubmitted(t.Context(), memory.NewUser(), "some query"); err != nil {
		t.Fatalf("RecordSubmitted: %v", err)
	}

	if !got.Equal(at) || got.Location() != time.UTC {
		t.Errorf("ExecutedAt = %v, want %v in UTC", got, at.UTC())
	}
}

func TestRecorder_RecordSubmittedKeepsTheTrimmedTextAndItsNormalizedForm(t *testing.T) {
	var stored *history.SearchHistoryEntry
	repo := &memory.FakeHistoryWriter{
		InsertFn: func(_ context.Context, e *history.SearchHistoryEntry) error {
			stored = e
			return nil
		},
	}

	if err := shellhistory.MustNewRecorder(repo, clock.Now, ids.Real).RecordSubmitted(t.Context(), memory.NewUser(), "  Bohemian  Rhapsody "); err != nil {
		t.Fatalf("RecordSubmitted: %v", err)
	}

	if stored == nil || stored.Query != "Bohemian  Rhapsody" || stored.QueryNorm != "bohemian rhapsody" {
		t.Errorf("stored = %+v, want the trimmed text and its normalized form", stored)
	}
}

func TestRecorder_RecordSubmittedStoresAQueryOfOnlyPunctuationAsItAlwaysHas(t *testing.T) {
	var stored []*history.SearchHistoryEntry
	repo := &memory.FakeHistoryWriter{
		InsertFn: func(_ context.Context, e *history.SearchHistoryEntry) error {
			stored = append(stored, e)
			return nil
		},
	}

	err := shellhistory.MustNewRecorder(repo, clock.Now, ids.Real).RecordSubmitted(t.Context(), memory.NewUser(), " !! ")

	if err != nil || len(stored) != 1 || stored[0].Query != "!!" {
		t.Errorf("RecordSubmitted = %v, stored %+v; want the trimmed text stored once, since the web and iOS 0.3.2 still send such queries", err, stored)
	}
}

func TestRecorder_RecordSubmittedRefusesAnEmptyTooLongOrTooWordyQueryAndStoresNothing(t *testing.T) {
	for name, raw := range map[string]string{
		"empty":          "   ",
		"too long":       strings.Repeat("a", find.MaxSearchQueryRunes+1),
		"too many words": strings.Repeat("a ", find.MaxSearchQueryTokens+1),
	} {
		t.Run(name, func(t *testing.T) {
			inserted := 0
			repo := &memory.FakeHistoryWriter{
				InsertFn: func(context.Context, *history.SearchHistoryEntry) error {
					inserted++
					return nil
				},
			}

			err := shellhistory.MustNewRecorder(repo, clock.Now, ids.Real).RecordSubmitted(t.Context(), memory.NewUser(), raw)

			if err == nil || inserted != 0 {
				t.Errorf("RecordSubmitted = %v with %d inserts, want a refusal and none", err, inserted)
			}
		})
	}
}

func TestRecorder_TrimsTheHistoryToItsRing(t *testing.T) {
	var kept int
	repo := &memory.FakeHistoryWriter{
		InsertFn: func(context.Context, *history.SearchHistoryEntry) error { return nil },
		TrimToNFn: func(_ context.Context, _ ids.UserId, n int) error {
			kept = n
			return nil
		},
	}

	shellhistory.MustNewRecorder(repo, clock.Now, ids.Real).Record(t.Context(), memory.NewUser(), "humble", "humble", clock.Now())

	if kept != history.RingSize {
		t.Errorf("trimmed to %d, want the ring of %d", kept, history.RingSize)
	}
}

func TestNewRecorder_RefusesANilClock(t *testing.T) {
	svc, err := shellhistory.NewRecorder(&memory.FakeHistoryWriter{}, nil, ids.Real)

	if !errors.Is(err, core.ErrHistoryClockRequired) || svc != nil {
		t.Fatalf("NewRecorder(nil clock) = (%v, %v), want history.ErrClockRequired and no service", svc, err)
	}
}

func TestNewRecorder_RefusesANilIDSource(t *testing.T) {
	svc, err := shellhistory.NewRecorder(&memory.FakeHistoryWriter{}, clock.Now, nil)

	if !errors.Is(err, core.ErrHistoryIDSourceRequired) || svc != nil {
		t.Fatalf("NewRecorder(nil id source) = (%v, %v), want history.ErrIDSourceRequired and no service", svc, err)
	}
}

func TestRecorder_EntryIdComesFromTheInjectedSource(t *testing.T) {
	var stored *history.SearchHistoryEntry
	repo := &memory.FakeHistoryWriter{
		InsertFn: func(_ context.Context, e *history.SearchHistoryEntry) error {
			stored = e
			return nil
		},
	}
	svc := shellhistory.MustNewRecorder(repo, clock.Now, idstest.Sequence())

	svc.Record(t.Context(), memory.NewUser(), "humble", "humble", clock.Now())

	if stored == nil || stored.ID != idstest.Sequence().NewEntityId() {
		t.Errorf("entry id = %v, want the first id of the injected sequence", stored)
	}
}
