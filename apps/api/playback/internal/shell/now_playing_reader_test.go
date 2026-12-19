package shell_test

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/playback/playbacktest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type trackShelf struct {
	user  ids.UserId
	track *ports.NowPlayingTrack
	err   error
}

func (s trackShelf) NowPlayingTrack(_ context.Context, userId ids.UserId, id ids.TrackId) (*ports.NowPlayingTrack, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.track == nil || userId != s.user || id != s.track.Id {
		return nil, core.ErrNowPlayingTrackNotFound
	}
	return s.track, nil
}

func newNowPlayingReader(t *testing.T, tracks ports.TrackSource) *shell.NowPlayingReader {
	t.Helper()
	reader, err := shell.NewNowPlayingReader(tracks)
	if err != nil {
		t.Fatalf("NewNowPlayingReader: %v", err)
	}
	return reader
}

func TestNewNowPlayingReader_RefusesANilTrackSource(t *testing.T) {
	reader, err := shell.NewNowPlayingReader(nil)

	if !errors.Is(err, core.ErrCollaboratorRequired) || reader != nil {
		t.Fatalf("NewNowPlayingReader(nil) = (%v, %v), want ErrCollaboratorRequired and no reader", reader, err)
	}
	if !strings.Contains(err.Error(), "NewNowPlayingReader") {
		t.Fatalf("error %q does not name the constructor", err)
	}
}

func TestNowPlayingReader_FindsTheUsersTrackByItsCanonicalId(t *testing.T) {
	user := playbacktest.NewUser()
	stored := &ports.NowPlayingTrack{Id: ids.TrackIdFromUUID(ids.Real()), Title: "Track Y", Artist: "Artist", AcquisitionStatus: "ready"}
	reader := newNowPlayingReader(t, trackShelf{user: user, track: stored})

	got, err := reader.Lookup(t.Context(), user, core.TrackID(strings.ToUpper(stored.Id.String())))

	if err != nil || got != stored {
		t.Fatalf("Lookup = (%+v, %v), want the user's stored track found by its id in any case", got, err)
	}
}

func TestNowPlayingReader_AMalformedIdIsNotFoundWithAWarning(t *testing.T) {
	logs := playbacktest.CaptureLogs(t)
	user := playbacktest.NewUser()
	reader := newNowPlayingReader(t, trackShelf{user: user, track: &ports.NowPlayingTrack{}})

	track, err := reader.Lookup(logging.ContextWithSubjectUser(t.Context(), user.String()), user, "not-a-uuid")

	if !errors.Is(err, core.ErrNowPlayingTrackNotFound) || track != nil {
		t.Fatalf("Lookup(malformed id) = (%v, %v), want no track and ErrNowPlayingTrackNotFound", track, err)
	}
	out := logs.String()
	if !strings.Contains(out, "now_playing.malformed_track_id") || !strings.Contains(out, user.String()) {
		t.Fatalf("a malformed id left no now_playing.malformed_track_id warning naming the user; logs=%q", out)
	}
}

func TestNowPlayingReader_PassesTheSourcesKnownAnswersThrough(t *testing.T) {
	cases := map[string]struct {
		source error
		want   error
	}{
		"no such track":          {fmt.Errorf("library: %w", core.ErrNowPlayingTrackNotFound), core.ErrNowPlayingTrackNotFound},
		"enrichment unavailable": {fmt.Errorf("breaker open: %w", core.ErrEnrichmentUnavailable), core.ErrEnrichmentUnavailable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			logs := playbacktest.CaptureLogs(t)
			reader := newNowPlayingReader(t, trackShelf{err: tc.source})

			track, err := reader.Lookup(t.Context(), playbacktest.NewUser(), core.TrackID(ids.Real().String()))

			if !errors.Is(err, tc.want) || track != nil {
				t.Fatalf("Lookup = (%v, %v), want no track and %v", track, err, tc.want)
			}
			if out := logs.String(); strings.Contains(out, "malformed") {
				t.Errorf("a well-formed id logged a malformed-id warning; logs=%q", out)
			}
		})
	}
}

func TestNowPlayingReader_WrapsAnyOtherSourceError(t *testing.T) {
	rowError := errors.New("acquisition status no longer parses")
	reader := newNowPlayingReader(t, trackShelf{err: rowError})

	track, err := reader.Lookup(t.Context(), playbacktest.NewUser(), core.TrackID(ids.Real().String()))

	if !errors.Is(err, rowError) || track != nil {
		t.Fatalf("Lookup = (%v, %v), want no track and the source's error kept in the chain", track, err)
	}
	if !strings.Contains(err.Error(), "lookup now-playing track") {
		t.Errorf("error %q does not say which lookup failed", err)
	}
	if errors.Is(err, core.ErrNowPlayingTrackNotFound) {
		t.Errorf("a row error reads as a missing track: %v", err)
	}
}
