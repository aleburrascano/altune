package history_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/history"
	"strings"
	"testing"
)

func TestNewSearchQuery_Valid(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		kinds map[core.ResultKind]bool
		limit int
	}{
		{
			name:  "typical query",
			raw:   "radiohead",
			kinds: map[core.ResultKind]bool{core.ResultKindTrack: true},
			limit: 25,
		},
		{
			name:  "limit lower bound",
			raw:   "query",
			kinds: map[core.ResultKind]bool{core.ResultKindArtist: true},
			limit: 1,
		},
		{
			name:  "limit upper bound",
			raw:   "query",
			kinds: map[core.ResultKind]bool{core.ResultKindAlbum: true},
			limit: 50,
		},
		{
			name: "multiple kinds",
			raw:  "beatles",
			kinds: map[core.ResultKind]bool{
				core.ResultKindTrack:  true,
				core.ResultKindAlbum:  true,
				core.ResultKindArtist: true,
			},
			limit: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q, err := history.NewSearchQuery(tt.raw, tt.kinds, tt.limit)
			if err != nil {
				t.Fatalf("NewSearchQuery() unexpected error: %v", err)
			}
			if q.Raw != tt.raw {
				t.Errorf("Raw = %q, want %q", q.Raw, tt.raw)
			}
			if q.Limit != tt.limit {
				t.Errorf("Limit = %d, want %d", q.Limit, tt.limit)
			}
			if len(q.Kinds) != len(tt.kinds) {
				t.Errorf("Kinds length = %d, want %d", len(q.Kinds), len(tt.kinds))
			}
		})
	}
}

func TestNewSearchQuery_Errors(t *testing.T) {
	validKinds := map[core.ResultKind]bool{core.ResultKindTrack: true}

	tests := []struct {
		name    string
		raw     string
		kinds   map[core.ResultKind]bool
		limit   int
		wantMsg string
	}{
		{
			name:    "empty raw",
			raw:     "",
			kinds:   validKinds,
			limit:   10,
			wantMsg: "raw query cannot be empty",
		},
		{
			name:    "empty kinds",
			raw:     "query",
			kinds:   map[core.ResultKind]bool{},
			limit:   10,
			wantMsg: "kinds cannot be empty",
		},
		{
			name:    "nil kinds",
			raw:     "query",
			kinds:   nil,
			limit:   10,
			wantMsg: "kinds cannot be empty",
		},
		{
			name:    "limit too low",
			raw:     "query",
			kinds:   validKinds,
			limit:   0,
			wantMsg: "limit must be between 1 and 50",
		},
		{
			name:    "limit negative",
			raw:     "query",
			kinds:   validKinds,
			limit:   -1,
			wantMsg: "limit must be between 1 and 50",
		},
		{
			name:    "limit too high",
			raw:     "query",
			kinds:   validKinds,
			limit:   51,
			wantMsg: "limit must be between 1 and 50",
		},
		{
			name:    "raw longer than max length",
			raw:     strings.Repeat("a", find.MaxSearchQueryRunes+1),
			kinds:   validKinds,
			limit:   10,
			wantMsg: "raw query must be at most 200 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			q, err := history.NewSearchQuery(tt.raw, tt.kinds, tt.limit)
			if err == nil {
				t.Fatalf("NewSearchQuery() expected error containing %q, got nil (result: %+v)", tt.wantMsg, q)
			}
			if got := err.Error(); got != tt.wantMsg {
				t.Errorf("error = %q, want %q", got, tt.wantMsg)
			}
		})
	}
}

func TestNewSearchQuery_TokenCap(t *testing.T) {
	kinds := map[core.ResultKind]bool{core.ResultKindTrack: true}
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("a ", n)) }

	if _, err := history.NewSearchQuery(words(find.MaxSearchQueryTokens), kinds, 10); err != nil {
		t.Fatalf("query at the token cap rejected: %v", err)
	}
	if _, err := history.NewSearchQuery("Symphony No. 9 in D minor, Op. 125 Choral: IV. Presto", kinds, 10); err != nil {
		t.Fatalf("long real-world title rejected: %v", err)
	}
	over := words(find.MaxSearchQueryTokens + 1)
	_, err := history.NewSearchQuery(over, kinds, 10)
	if err == nil || err.Error() != "raw query must be at most 32 words" {
		t.Fatalf("NewSearchQuery(%d words) err = %v, want word-cap error", find.MaxSearchQueryTokens+1, err)
	}
}

func TestAllKinds_HasEveryKind(t *testing.T) {
	kinds := history.AllKinds()
	if len(kinds) != 3 || !kinds[core.ResultKindTrack] || !kinds[core.ResultKindAlbum] || !kinds[core.ResultKindArtist] {
		t.Errorf("AllKinds() = %v, want track, album and artist", kinds)
	}
}
