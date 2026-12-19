package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"path/filepath"
	"sync"
	"testing"
)

type artTracks struct {
	mu      sync.Mutex
	found   []domain.AudioCandidate
	fetched []string
}

func (s *artTracks) Name() domain.SourceName { return "art-tracks" }

func (s *artTracks) Find(context.Context, domain.FindRequest) ([]domain.AudioCandidate, error) {
	return s.found, nil
}

func (s *artTracks) Fetch(_ context.Context, c domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	s.mu.Lock()
	s.fetched = append(s.fetched, c.URL)
	s.mu.Unlock()
	path := filepath.Join(outDir, "audio.mp3")
	return domain.FetchedAudio{Path: path}, writeFixture(path, []byte("downloaded bytes"))
}

func TestSelect_RanksArtTracksByTheResolvedLengthWhenTheTrackHasNone(t *testing.T) {
	artTrack := func(url string, duration float64) domain.AudioCandidate {
		return downloadtest.Candidate(
			url,
			downloadtest.WithTitle("Phone (Interlude)"),
			downloadtest.WithDuration(duration),
			downloadtest.WithArtists([]string{"SLAYR"}),
			downloadtest.WithAlbum("Phone"),
			downloadtest.WithKind(domain.KindArtTrack),
		)
	}
	source := &artTracks{found: []domain.AudioCandidate{
		artTrack("https://music.youtube.com/watch?v=aaaaaaaaaaa", 112),
		artTrack("https://music.youtube.com/watch?v=bbbbbbbbbbb", 128),
	}}
	track := domain.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: "Phone (Interlude)", Artist: "SLAYR", Album: "Phone", Status: domain.TrackPending,
	}
	svc := pipeline.MustNewAcquireTrackAudioService(&pendingLedger{track: track}, pipeline.NewSourceRegistry(source), storedAudio{},
		scratchfiles.New(),
		resolving(&resolver{identity: domain.ResolvedRecording{Duration: music.KnownTrackLength(128)}}, downloadtest.VerificationPorts()), noStages(), pipeline.DefaultAcquireSettings())

	_ = svc.Execute(t.Context(), domain.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if len(source.fetched) == 0 || source.fetched[0] != "https://music.youtube.com/watch?v=bbbbbbbbbbb" {
		t.Errorf("fetched %v, want the 128 s art track first: it is the closest to the resolved length", source.fetched)
	}
}
