package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"path/filepath"
	"sync"
	"testing"
)

type artTracks struct {
	mu      sync.Mutex
	found   []core.AudioCandidate
	fetched []string
}

func (s *artTracks) Name() core.SourceName { return "art-tracks" }

func (s *artTracks) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return s.found, nil
}

func (s *artTracks) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	s.mu.Lock()
	s.fetched = append(s.fetched, c.URL)
	s.mu.Unlock()
	path := filepath.Join(outDir, "audio.mp3")
	return core.FetchedAudio{Path: path}, writeFixture(path, []byte("downloaded bytes"))
}

func TestSelect_RanksArtTracksByTheResolvedLengthWhenTheTrackHasNone(t *testing.T) {
	artTrack := func(url string, duration float64) core.AudioCandidate {
		return downloadtest.Candidate(
			url,
			downloadtest.WithTitle("Phone (Interlude)"),
			downloadtest.WithDuration(duration),
			downloadtest.WithArtists([]string{"SLAYR"}),
			downloadtest.WithAlbum("Phone"),
			downloadtest.WithKind(core.KindOfficialAudio),
		)
	}
	source := &artTracks{found: []core.AudioCandidate{
		artTrack("https://music.youtube.com/watch?v=aaaaaaaaaaa", 112),
		artTrack("https://music.youtube.com/watch?v=bbbbbbbbbbb", 128),
	}}
	track := core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: "Phone (Interlude)", Artist: "SLAYR", Album: "Phone", Status: core.TrackPending,
	}
	svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: &pendingLedger{track: track}, Sources: pipeline.NewSourceRegistry(source), AudioStore: storedAudio{}, Workspace: scratchfiles.New(), Verification: resolving(&resolver{identity: core.ResolvedRecording{Duration: music.KnownTrackLength(128)}}, downloadtest.VerificationPorts()), Stages: noStages()}, pipeline.DefaultAcquireSettings())

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if len(source.fetched) == 0 || source.fetched[0] != "https://music.youtube.com/watch?v=bbbbbbbbbbb" {
		t.Errorf("fetched %v, want the 128 s art track first: it is the closest to the resolved length", source.fetched)
	}
}
