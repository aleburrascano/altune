package shell_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	sharedids "altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestStreamTrackService_Execute(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	tests := []struct {
		name          string
		setup         func(*memory.TrackRepo, *memory.AudioStore) core.TrackId
		wantErr       error
		wantOutput    bool
		wantStatus    *core.DownloadStatus
		wantScheduled bool
	}{
		{
			name: "ready track with present audio streams",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				track := librarytest.SeedReadyTrack(t, trRepo, userId, "Track", "Artist", "Album", "audio/ok.opus")
				store.Seed("audio/ok.opus", []byte("data"))
				return track.ID()
			},
			wantOutput:    true,
			wantStatus:    ptrStatus(core.AcquisitionReady),
			wantScheduled: false,
		},
		{
			name: "ready track with missing file is marked failed and reacquired",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				track := librarytest.SeedReadyTrack(t, trRepo, userId, "Track", "Artist", "Album", "audio/gone.opus")
				store.ErrOnStream = errors.New("not found")
				return track.ID()
			},
			wantErr:       core.ErrAudioNotAvailable,
			wantStatus:    ptrStatus(core.AcquisitionFailed),
			wantScheduled: true,
		},
		{
			name: "missing file whose failed-status persist fails is not reacquired",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				track := librarytest.SeedReadyTrack(t, trRepo, userId, "Track", "Artist", "Album", "audio/gone.opus")
				store.ErrOnStream = errors.New("not found")
				trRepo.ErrOnUpdate = errors.New("db down")
				return track.ID()
			},
			wantErr:       core.ErrAudioNotAvailable,
			wantScheduled: false,
		},
		{
			name: "transient stream error over present file is retryable, not missing",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				track := librarytest.SeedReadyTrack(t, trRepo, userId, "Track", "Artist", "Album", "audio/here.opus")
				store.Seed("audio/here.opus", []byte("data"))
				store.ErrOnStream = errors.New("transient")
				return track.ID()
			},
			wantErr:       core.ErrAudioTemporarilyUnavailable,
			wantStatus:    ptrStatus(core.AcquisitionReady),
			wantScheduled: false,
		},
		{
			name: "exists check error is retryable and does not mark failed",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				track := librarytest.SeedReadyTrack(t, trRepo, userId, "Track", "Artist", "Album", "audio/err.opus")
				store.ErrOnStream = errors.New("stream fail")
				store.ErrOnExists = errors.New("s3 down")
				return track.ID()
			},
			wantErr:       core.ErrAudioTemporarilyUnavailable,
			wantStatus:    ptrStatus(core.AcquisitionReady),
			wantScheduled: false,
		},
		{
			name: "pending track is not streamable",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				return track.ID()
			},
			wantErr:       core.ErrAudioNotAvailable,
			wantStatus:    ptrStatus(core.AcquisitionPending),
			wantScheduled: false,
		},
		{
			name: "track not found",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				return librarytest.NewTrackId()
			},
			wantErr:       core.ErrTrackNotFound,
			wantScheduled: false,
		},
		{
			name: "repo GetByID error propagates",
			setup: func(trRepo *memory.TrackRepo, store *memory.AudioStore) core.TrackId {
				trRepo.ErrOnGetBy = errRepo
				return librarytest.NewTrackId()
			},
			wantErr:       errRepo,
			wantScheduled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trRepo := memory.NewTrackRepo()
			store := memory.NewAudioStore()
			sched := &memory.Scheduler{}
			trackId := tt.setup(trRepo, store)
			svc := shell.NewStreamTrackService(trRepo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

			out, err := svc.Execute(ctx, userId, trackId)

			librarytest.RefusedWith(t, err, tt.wantErr)
			if (out != nil) != tt.wantOutput {
				t.Errorf("stream output present = %v, want %v", out != nil, tt.wantOutput)
			}
			if tt.wantStatus != nil {
				requireStatus(ctx, t, trRepo, userId, trackId, *tt.wantStatus)
			}
			if (len(sched.TrackIds) > 0) != tt.wantScheduled {
				t.Errorf("scheduled %d re-acquisitions, want scheduled = %v", len(sched.TrackIds), tt.wantScheduled)
			}
		})
	}
}

func TestStreamTrackService_RecoveryMetric(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()

	repo := memory.NewTrackRepo()
	track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/gone.opus")
	store := memory.NewAudioStore()
	store.ErrOnStream = errors.New("not found")
	sched := &memory.Scheduler{}
	metrics := &memory.Metrics{}
	svc := shell.NewStreamTrackService(repo, store, sched, metrics, shell.AlwaysEnabled, clock.Now)

	if _, err := svc.Execute(ctx, userId, track.ID()); !errors.Is(err, core.ErrAudioNotAvailable) {
		t.Fatalf("error = %v, want ErrAudioNotAvailable", err)
	}
	if metrics.StreamRecoveries != 1 {
		t.Errorf("stream-recovery metric = %d, want 1 when a missing object triggers recovery", metrics.StreamRecoveries)
	}
}

func TestStreamTrackService_NoRecoveryMetricOnHealthyStream(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()

	repo := memory.NewTrackRepo()
	track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/ok.opus")
	store := memory.NewAudioStore()
	store.Seed("audio/ok.opus", []byte("data"))
	metrics := &memory.Metrics{}
	svc := shell.NewStreamTrackService(repo, store, &memory.Scheduler{}, metrics, shell.AlwaysEnabled, clock.Now)

	if _, err := svc.Execute(ctx, userId, track.ID()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metrics.StreamRecoveries != 0 {
		t.Errorf("stream-recovery metric = %d, want 0 on a healthy stream", metrics.StreamRecoveries)
	}
}

func TestStreamTrackService_RecoverIfMissing(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()

	t.Run("missing file marks failed and schedules", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		sched := &memory.Scheduler{}
		track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/gone.opus")
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		requireNoError(t, svc.RecoverIfMissing(ctx, userId, track.ID()))
		requireStatus(ctx, t, repo, userId, track.ID(), core.AcquisitionFailed)
		requireScheduled(t, sched, 1)
	})

	t.Run("present file is a no-op", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		store.Seed("audio/here.opus", []byte("data"))
		sched := &memory.Scheduler{}
		track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/here.opus")
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		requireNoError(t, svc.RecoverIfMissing(ctx, userId, track.ID()))
		requireStatus(ctx, t, repo, userId, track.ID(), core.AcquisitionReady)
		requireScheduled(t, sched, 0)
	})

	t.Run("missing or foreign track is not found", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		sched := &memory.Scheduler{}
		other := librarytest.OtherUserId()
		foreign := librarytest.SeedReadyTrack(t, repo, other, "Theirs", "Artist", "Album", "audio/theirs.opus")
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		for _, id := range []core.TrackId{librarytest.NewTrackId(), foreign.ID()} {
			requireErrorIs(t, svc.RecoverIfMissing(ctx, userId, id), core.ErrTrackNotFound)
		}
		requireScheduled(t, sched, 0)
	})

	t.Run("non-streamable track is a no-op", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		sched := &memory.Scheduler{}
		track := librarytest.SeedTrack(t, repo, userId, "Pending", "Artist", "Album")
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		requireNoError(t, svc.RecoverIfMissing(ctx, userId, track.ID()))
		requireScheduled(t, sched, 0)
	})

	t.Run("exists-check error propagates", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		store.ErrOnExists = errors.New("storage down")
		sched := &memory.Scheduler{}
		track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/err.opus")
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		if err := svc.RecoverIfMissing(ctx, userId, track.ID()); err == nil {
			t.Fatal("expected an error")
		}
		requireScheduled(t, sched, 0)
	})

	t.Run("persist failure is returned and does not schedule", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		sched := &memory.Scheduler{}
		track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/gone.opus")
		errUpdate := errors.New("db down")
		repo.ErrOnUpdate = errUpdate
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		requireErrorIs(t, svc.RecoverIfMissing(ctx, userId, track.ID()), errUpdate)
		requireScheduled(t, sched, 0)
	})

	t.Run("scheduler refusal is logged, not returned", func(t *testing.T) {
		repo := memory.NewTrackRepo()
		store := memory.NewAudioStore()
		sched := &memory.Scheduler{Err: errors.New("queue full")}
		track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/gone.opus")
		svc := shell.NewStreamTrackService(repo, store, sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		requireNoError(t, svc.RecoverIfMissing(ctx, userId, track.ID()))
		requireStatus(ctx, t, repo, userId, track.ID(), core.AcquisitionFailed)
		requireScheduled(t, sched, 1)
	})
}

func requireStatus(ctx context.Context, t *testing.T, repo *memory.TrackRepo, userId sharedids.UserId, id core.TrackId, want core.DownloadStatus) {
	t.Helper()
	got, _ := repo.GetByID(ctx, id, userId)
	if got == nil {
		t.Fatal("expected track to still exist in repo")
	}
	if got.DownloadStatus() != want {
		t.Errorf("AcquisitionStatus = %v, want %v", got.DownloadStatus(), want)
	}
}

func requireScheduled(t *testing.T, sched *memory.Scheduler, want int) {
	t.Helper()
	if len(sched.TrackIds) != want {
		t.Errorf("scheduled %d re-acquisitions, want %d", len(sched.TrackIds), want)
	}
}

func TestStreamTrackService_ReacquireBoundedByTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := librarytest.UserId()
		repo := memory.NewTrackRepo()
		sched := &memory.StuckScheduler{}
		track := librarytest.SeedReadyTrack(t, repo, userId, "Track", "Artist", "Album", "audio/gone.opus")
		svc := shell.NewStreamTrackService(repo, memory.NewAudioStore(), sched, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)

		start := clock.Now()
		ctx, cancel := context.WithCancel(t.Context())
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		_ = svc.RecoverIfMissing(ctx, userId, track.ID())
		memory.AssertScheduleDeadline(t, sched, start, addTrackScheduleBound, clock.Now)
	})
}

func ptrStatus(s core.DownloadStatus) *core.DownloadStatus {
	return &s
}

func TestNewStreamTrackService_RefusesAMissingCollaborator(t *testing.T) {
	repo := memory.NewTrackRepo()
	store := memory.NewAudioStore()
	for name, build := range map[string]func(){
		"no scheduler": func() {
			shell.NewStreamTrackService(repo, store, nil, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)
		},
		"no metrics": func() {
			shell.NewStreamTrackService(repo, store, &memory.Scheduler{}, nil, shell.AlwaysEnabled, clock.Now)
		},
		"no recovery switch": func() {
			shell.NewStreamTrackService(repo, store, &memory.Scheduler{}, &librarytest.Metrics{}, nil, clock.Now)
		},
	} {
		t.Run(name, func(t *testing.T) {
			timingtest.ExpectPanic(t, "construction succeeded, want a panic at construction", build)
		})
	}
}

func TestNewStreamTrackService_RefusesANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "NewStreamTrackService with a nil clock did not panic, want a refusal at construction", func() {
		shell.NewStreamTrackService(memory.NewTrackRepo(), memory.NewAudioStore(), &memory.Scheduler{}, &librarytest.Metrics{}, shell.AlwaysEnabled, nil)
	})
}
