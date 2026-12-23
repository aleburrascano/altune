package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

const reacquireRef core.AudioRef = "user/artist/album/song.mp3"

type reacquireSource struct{ finds atomic.Int32 }

func (s *reacquireSource) Name() core.SourceName { return "reacquire" }

func (s *reacquireSource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	s.finds.Add(1)
	return nil, nil
}

func (s *reacquireSource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("nothing to fetch")
}

type reacquireStore struct{}

func (reacquireStore) Exists(context.Context, core.AudioRef) (bool, error) { return false, nil }

func (reacquireStore) Store(context.Context, string, core.AudioRef) error { return nil }

func (reacquireStore) Delete(context.Context, core.AudioRef) error { return nil }

func TestExecute_ReconcilesTheTracksStatusBeforeItSearches(t *testing.T) {
	t.Parallel()
	writeErr := errors.New("db down")
	ref := reacquireRef
	noMatch := string(music.FailureNoMatchFound)

	tests := []struct {
		name        string
		status      core.TrackStatus
		audioRef    *core.AudioRef
		streamable  bool
		writeErr    error
		wantErrIs   error
		wantSearch  bool
		wantStatus  core.TrackStatus
		wantReason  string
		wantVersion int
	}{
		{name: "ready is refused untouched, as no acquire job claims it", status: core.TrackReady, audioRef: &ref, streamable: true, wantErrIs: pipeline.ErrAcquireOfANonPendingTrack, wantStatus: core.TrackReady},
		{name: "failed retries", status: core.TrackFailed, wantSearch: true, wantStatus: core.TrackFailed, wantReason: noMatch, wantVersion: 2},
		{name: "failed revert fails", status: core.TrackFailed, writeErr: writeErr, wantErrIs: writeErr, wantStatus: core.TrackFailed, wantReason: "download_failed"},
		{name: "pending proceeds untouched", status: core.TrackPending, wantSearch: true, wantStatus: core.TrackFailed, wantReason: noMatch, wantVersion: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
				ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
				Title: "Song", Artist: "Artist", Album: "Album", Status: tt.status, Streamable: tt.streamable, AudioRef: tt.audioRef,
			}}
			if tt.status == core.TrackFailed {
				track.FailureReason = "download_failed"
			}
			ledger := memory.NewLedger(track)
			ledger.FailWrites(tt.writeErr)
			source := &reacquireSource{}
			svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: reacquireStore{}, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: noStages()}, pipeline.DefaultAcquireSettings())

			err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("Execute = %v, want %v", err, tt.wantErrIs)
			}
			if searched := source.finds.Load() > 0; searched != tt.wantSearch {
				t.Errorf("searched = %v, want %v", searched, tt.wantSearch)
			}
			got, _ := ledger.Track(track.ID)
			requireReconciledTrack(t, got, memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{Status: tt.wantStatus, Version: tt.wantVersion}, FailureReason: tt.wantReason})
		})
	}
}

func requireReconciledTrack(t *testing.T, got, want memory.LedgerTrack) {
	t.Helper()
	if got.Status != want.Status || got.FailureReason != want.FailureReason || got.Version != want.Version {
		t.Errorf("track = status %v reason %q version %d, want status %v reason %q version %d",
			got.Status, got.FailureReason, got.Version, want.Status, want.FailureReason, want.Version)
	}
}
