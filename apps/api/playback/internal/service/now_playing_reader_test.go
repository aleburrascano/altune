package service_test

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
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
		return nil, domain.ErrNowPlayingTrackNotFound
	}
	return s.track, nil
}

func newNowPlayingReader(t *testing.T, tracks ports.TrackSource) *service.NowPlayingReader {
	t.Helper()
	reader, err := service.NewNowPlayingReader(tracks)
	if err != nil {
		t.Fatalf("NewNowPlayingReader: %v", err)
	}
	return reader
}

func TestNewNowPlayingReader_RefusesANilTrackSource(t *testing.T) {
	reader, err := service.NewNowPlayingReader(nil)

	if !errors.Is(err, domain.ErrCollaboratorRequired) || reader != nil {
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

	got, err := reader.Lookup(t.Context(), user, domain.TrackID(strings.ToUpper(stored.Id.String())))

	if err != nil || got != stored {
		t.Fatalf("Lookup = (%+v, %v), want the user's stored track found by its id in any case", got, err)
	}
}

func TestNowPlayingReader_AMalformedIdIsNotFoundWithAWarning(t *testing.T) {
	logs := playbacktest.CaptureLogs(t)
	user := playbacktest.NewUser()
	reader := newNowPlayingReader(t, trackShelf{user: user, track: &ports.NowPlayingTrack{}})

	track, err := reader.Lookup(logging.ContextWithSubjectUser(t.Context(), user.String()), user, "not-a-uuid")

	if !errors.Is(err, domain.ErrNowPlayingTrackNotFound) || track != nil {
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
		"no such track":          {fmt.Errorf("library: %w", domain.ErrNowPlayingTrackNotFound), domain.ErrNowPlayingTrackNotFound},
		"enrichment unavailable": {fmt.Errorf("breaker open: %w", domain.ErrEnrichmentUnavailable), domain.ErrEnrichmentUnavailable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			logs := playbacktest.CaptureLogs(t)
			reader := newNowPlayingReader(t, trackShelf{err: tc.source})

			track, err := reader.Lookup(t.Context(), playbacktest.NewUser(), domain.TrackID(ids.Real().String()))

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

	track, err := reader.Lookup(t.Context(), playbacktest.NewUser(), domain.TrackID(ids.Real().String()))

	if !errors.Is(err, rowError) || track != nil {
		t.Fatalf("Lookup = (%v, %v), want no track and the source's error kept in the chain", track, err)
	}
	if !strings.Contains(err.Error(), "lookup now-playing track") {
		t.Errorf("error %q does not say which lookup failed", err)
	}
	if errors.Is(err, domain.ErrNowPlayingTrackNotFound) {
		t.Errorf("a row error reads as a missing track: %v", err)
	}
}
