package persistence_test

import (
	"altune/go-api/internal/search/internal/adapters/persistence"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func seedTrackRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId uuid.UUID, title, artist, album string) {
	t.Helper()
	seedTrackRowWithAlbumArtist(ctx, t, pool, userId, title, artist, album, nil)
}

func seedTrackRowWithAlbumArtist(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId uuid.UUID, title, artist, album string, albumArtist *string) {
	t.Helper()
	id := ids.Real()
	_, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, album_artist, added_at, acquisition_status, dedup_key)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', $8)`,
		id, userId, title, artist, album, albumArtist, clock.Now().UTC(), id.String(),
	)
	if err != nil {
		t.Fatalf("seed track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM tracks WHERE id = $1`, id)
	})
}

func matchTitles(ms []ports.RelatedTrackMatch) map[string]bool {
	out := make(map[string]bool, len(ms))
	for _, m := range ms {
		out[m.Title] = true
	}
	return out
}

func TestPostgresRelationshipQuerier_FindRelated(t *testing.T) {
	pool := dbtest.Pool(t)
	q := persistence.NewPostgresRelationshipQuerier(pool)
	ctx := t.Context()

	userA := ids.Real()
	userB := ids.Real()
	callerA := ids.NewUserId(userA)
	suffix := ids.Real().String()[:8]
	album := "Relink Album " + suffix
	artist := "Relink Artist " + suffix

	seedTrackRow(t.Context(), t, pool, userA, "Song One", artist, album)
	seedTrackRow(t.Context(), t, pool, userA, "Song One", artist, album)
	seedTrackRow(t.Context(), t, pool, userA, "Song Two", artist, album)
	seedTrackRow(t.Context(), t, pool, userA, "Song Three", artist, "Other "+album)

	t.Run("by album dedups and scopes to the album", func(t *testing.T) {
		got, err := q.FindRelatedByAlbumArtist(ctx, callerA, album, artist, 10)
		if err != nil {
			t.Fatalf("FindRelatedByAlbumArtist: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d matches, want 2 (Song One collapsed + Song Two)", len(got))
		}
	})

	t.Run("never returns another user's library tracks", func(t *testing.T) {
		seedTrackRow(ctx, t, pool, userB, "B Own Song", artist, album)
		callerB := ids.NewUserId(userB)

		byAlbum, err := q.FindRelatedByAlbumArtist(ctx, callerB, album, artist, 10)
		if err != nil {
			t.Fatalf("FindRelatedByAlbumArtist: %v", err)
		}
		titles := matchTitles(byAlbum)
		for _, leaked := range []string{"Song One", "Song Two", "Song Three"} {
			if titles[leaked] {
				t.Errorf("user B got user A's track %q", leaked)
			}
		}
		if len(byAlbum) != 1 || !titles["B Own Song"] {
			t.Errorf("got %v, want only user B's own track", titles)
		}
	})
}

func TestPostgresRelationshipQuerier_FindRelatedByAlbumArtist(t *testing.T) {
	pool := dbtest.Pool(t)
	q := persistence.NewPostgresRelationshipQuerier(pool)
	ctx := t.Context()
	user := ids.Real()
	caller := ids.NewUserId(user)
	album := "Greatest Hits " + ids.Real().String()[:8]

	seedTrackRow(t.Context(), t, pool, user, "Bohemian Rhapsody", "Queen", album)
	seedTrackRow(t.Context(), t, pool, user, "Dancing Queen", "ABBA", album)

	got, err := q.FindRelatedByAlbumArtist(ctx, caller, album, "Queen", 10)
	if err != nil {
		t.Fatalf("FindRelatedByAlbumArtist: %v", err)
	}
	titles := matchTitles(got)
	if !titles["Bohemian Rhapsody"] || titles["Dancing Queen"] {
		t.Errorf("got %v, want only Queen's track", titles)
	}
}

func TestPostgresRelationshipQuerier_FindRelatedByAlbumArtist_CreditsTheAlbumArtistAndAnUnnamedArtistMatchesAll(t *testing.T) {
	pool := dbtest.Pool(t)
	q := persistence.NewPostgresRelationshipQuerier(pool)
	ctx := t.Context()
	user := ids.Real()
	caller := ids.NewUserId(user)
	album := "Mixed Album " + ids.Real().String()[:8]
	queen := "queen"

	seedTrackRow(t.Context(), t, pool, user, "Queen Song", "Queen", album)
	seedTrackRow(t.Context(), t, pool, user, "ABBA Song", "ABBA", album)
	seedTrackRowWithAlbumArtist(t.Context(), t, pool, user, "Compilation Song", "Someone", album, &queen)

	titlesFor := func(artist string) map[string]bool {
		t.Helper()
		got, err := q.FindRelatedByAlbumArtist(ctx, caller, album, artist, 10)
		if err != nil {
			t.Fatalf("FindRelatedByAlbumArtist(%q): %v", artist, err)
		}
		return matchTitles(got)
	}

	if got := titlesFor("Queen"); len(got) != 2 || !got["Queen Song"] || !got["Compilation Song"] {
		t.Errorf("Queen: got %v, want Queen Song and the album-artist Compilation Song", got)
	}
	if got := titlesFor("ABBA"); len(got) != 1 || !got["ABBA Song"] {
		t.Errorf("ABBA: got %v, want only ABBA Song", got)
	}
	if got := titlesFor(""); len(got) != 3 {
		t.Errorf("empty artist: got %v, want album-only matching", got)
	}
}
