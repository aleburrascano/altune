package listenbrainz_test

import (
	"altune/api/search/internal/adapters/listenbrainz"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	known   core.MusicBrainzID = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	unknown core.MusicBrainzID = "b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c"
	missing core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"
)

type asked struct {
	path string
	body string
}

func listensAt(t *testing.T, status int, answer string, seen *[]asked) *listenbrainz.Listens {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if seen != nil {
			*seen = append(*seen, asked{path: r.Method + " " + r.URL.Path, body: string(body)})
		}
		if status != http.StatusOK {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(status)
			return
		}
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	listens, err := listenbrainz.NewListens(contracttest.NewClient(srv.URL))
	if err != nil {
		t.Fatalf("NewListens: %v", err)
	}
	return listens
}

func TestListens_KeepsTheListensContract(t *testing.T) {
	contracttest.ListensContract(t, func(t *testing.T) ports.Listens {
		return listensAt(t, http.StatusOK, `[{"recording_mbid":"a74b1b7f-71a5-4011-9441-d0b5e4122711","total_listen_count":null,"total_user_count":null}]`, nil)
	})
}

func TestNewListens_RefusesAMissingClient(t *testing.T) {
	if _, err := listenbrainz.NewListens(nil); !errors.Is(err, listenbrainz.ErrClientRequired) {
		t.Errorf("err = %v, want a client required", err)
	}
}

func byID(counts []store.ListenCount) map[core.MusicBrainzID]store.ListenCount {
	out := map[core.MusicBrainzID]store.ListenCount{}
	for _, c := range counts {
		out[c.MusicBrainz] = c
	}
	return out
}

func TestListens_RecordingsAreCountedInOneBatchAndANullCountIsKnownAbsent(t *testing.T) {
	var seen []asked
	answer := `[{"recording_mbid":"a74b1b7f-71a5-4011-9441-d0b5e4122711","total_listen_count":120,"total_user_count":30},
{"recording_mbid":"b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c","total_listen_count":null,"total_user_count":null}]`
	listens := listensAt(t, http.StatusOK, answer, &seen)

	got, err := listens.Counts(t.Context(), find.KindTrack, []core.MusicBrainzID{known, unknown, missing})
	if err != nil {
		t.Fatalf("Counts: %v", err)
	}

	counts := byID(got)
	want := map[core.MusicBrainzID]store.ListenCount{
		known:   {MusicBrainz: known, Listens: 120, Listeners: 30, Known: true},
		unknown: {MusicBrainz: unknown},
		missing: {MusicBrainz: missing},
	}
	if len(got) != 3 || counts[known] != want[known] || counts[unknown] != want[unknown] || counts[missing] != want[missing] {
		t.Errorf("Counts = %+v, want %+v", got, want)
	}
	wantBody := `{"recording_mbids":["a74b1b7f-71a5-4011-9441-d0b5e4122711","b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c","c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"]}`
	if len(seen) != 1 || seen[0].path != "POST /1/popularity/recording" || seen[0].body != wantBody {
		t.Errorf("requests = %+v, want one POST of the three recordings", seen)
	}
}

func TestListens_AlbumsAndArtistsAreCountedByTheirOwnKind(t *testing.T) {
	for kind, want := range map[find.Kind]asked{
		find.KindAlbum:  {path: "POST /1/popularity/release-group", body: `{"release_group_mbids":["a74b1b7f-71a5-4011-9441-d0b5e4122711"]}`},
		find.KindArtist: {path: "POST /1/popularity/artist", body: `{"artist_mbids":["a74b1b7f-71a5-4011-9441-d0b5e4122711"]}`},
	} {
		var seen []asked
		field := map[find.Kind]string{find.KindAlbum: "release_group_mbid", find.KindArtist: "artist_mbid"}[kind]
		listens := listensAt(t, http.StatusOK, `[{"`+field+`":"a74b1b7f-71a5-4011-9441-d0b5e4122711","total_listen_count":9,"total_user_count":4}]`, &seen)

		got, err := listens.Counts(t.Context(), kind, []core.MusicBrainzID{known})

		if err != nil || len(got) != 1 || got[0] != (store.ListenCount{MusicBrainz: known, Listens: 9, Listeners: 4, Known: true}) {
			t.Errorf("kind %d: Counts = %+v, %v; want 9 listens by 4", kind, got, err)
		}
		if len(seen) != 1 || seen[0] != want {
			t.Errorf("kind %d: requests = %+v, want %+v", kind, seen, want)
		}
	}
}

func TestListens_AThrottledAnswerIsARefusalCarryingItsRetryAfter(t *testing.T) {
	listens := listensAt(t, http.StatusTooManyRequests, "", nil)

	_, err := listens.Counts(t.Context(), find.KindTrack, []core.MusicBrainzID{known})

	var refused *store.RefusedError
	if !errors.As(err, &refused) || refused.RetryAfter != 5*time.Second {
		t.Errorf("err = %v, want a refusal with a Retry-After of 5s", err)
	}
}
