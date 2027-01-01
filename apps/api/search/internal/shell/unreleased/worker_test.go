package unreleased_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/background"
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	shellunreleased "altune/api/search/internal/shell/unreleased"
)

type scriptedBuilder struct {
	built  []artist.Channel
	answer func(artist.Channel) (shellunreleased.Built, error)
}

func (s *scriptedBuilder) Build(_ context.Context, channel artist.Channel) (shellunreleased.Built, error) {
	s.built = append(s.built, channel)
	return s.answer(channel)
}

type workRig struct {
	now     time.Time
	builds  *memory.UnreleasedBuilds
	builder *scriptedBuilder
	worker  *shellunreleased.Worker
}

func newWorkRig(t *testing.T, answer func(artist.Channel) (shellunreleased.Built, error)) *workRig {
	t.Helper()
	rig := &workRig{now: buildStart, builds: memory.NewUnreleasedBuilds(), builder: &scriptedBuilder{answer: answer}}
	worker, err := shellunreleased.NewWorker(shellunreleased.WorkerDeps{
		Builds: rig.builds, Builder: rig.builder, Now: func() time.Time { return rig.now },
		Jitter: func() float64 { return 0.5 }, Logger: quietLogger(),
	})
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	rig.worker = worker
	return rig
}

func (rig *workRig) work(t *testing.T) {
	t.Helper()
	if err := rig.worker.Work(t.Context()); err != nil {
		t.Fatalf("Work: %v", err)
	}
}

func (rig *workRig) build(t *testing.T, channel artist.Channel) unreleased.Build {
	t.Helper()
	b, found, err := rig.builds.Build(t.Context(), channel)
	if err != nil || !found {
		t.Fatalf("Build(%v) = found %v, %v; want a stored build", channel.ID(), found, err)
	}
	return b
}

func liftAndBigBoots(artist.Channel) (shellunreleased.Built, error) {
	return shellunreleased.Built{Name: "Radiohead", Complete: true, Songs: []unreleased.Song{{Title: "Lift"}, {Title: "Big Boots"}}}, nil
}

func TestWorker_BuildsTheNextDueArtistOnceAndSavesItsSongs(t *testing.T) {
	rig := newWorkRig(t, liftAndBigBoots)
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	rig.work(t)
	rig.work(t)

	if len(rig.builder.built) != 1 {
		t.Errorf("builds = %d, want one: a fresh artist is not due", len(rig.builder.built))
	}
	b := rig.build(t, radiohead)
	if b.State != unreleased.StateBuilt || b.Name != "Radiohead" || !b.Complete || !b.NextAt.Equal(rig.now.Add(unreleased.BuildLasts)) {
		t.Errorf("build = %+v, want built, complete, due again in seven days", b)
	}
	songs, err := rig.builds.Songs(t.Context(), radiohead)
	if err != nil || !slices.Equal(songTitles(songs), []string{"Lift", "Big Boots"}) {
		t.Errorf("songs = %v, %v; want Lift and Big Boots", songTitles(songs), err)
	}
}

func TestWorker_AFailedRebuildChargesATryAndKeepsTheStoredSongs(t *testing.T) {
	fail := false
	rig := newWorkRig(t, func(c artist.Channel) (shellunreleased.Built, error) {
		if fail {
			return shellunreleased.Built{}, errors.New("youtube music answered 500")
		}
		return liftAndBigBoots(c)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}
	rig.work(t)
	fail, rig.now = true, rig.now.Add(unreleased.BuildLasts)
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	rig.work(t)

	if b := rig.build(t, radiohead); b.Tries != 1 || b.State != unreleased.StateBuilt || !b.NextAt.After(rig.now) {
		t.Errorf("build = %+v, want one try charged and a later retry", b)
	}
	if songs, err := rig.builds.Songs(t.Context(), radiohead); err != nil || len(songs) != 2 {
		t.Errorf("songs = %v, %v; want the last build's two songs kept", songTitles(songs), err)
	}
}

func TestWorker_ARefusalPausesEveryBuildUntilItsRetryWithoutATry(t *testing.T) {
	refused := true
	rig := newWorkRig(t, func(c artist.Channel) (shellunreleased.Built, error) {
		if refused {
			return shellunreleased.Built{}, fmt.Errorf("ask genius: %w", &store.RefusedError{RetryAfter: 10 * time.Minute, Err: unreleased.ErrBudgetSpent})
		}
		return liftAndBigBoots(c)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	rig.work(t)
	refused = false
	rig.now = rig.now.Add(9 * time.Minute)
	rig.work(t)

	if len(rig.builder.built) != 1 {
		t.Fatalf("builds = %d, want the worker paused after the refusal", len(rig.builder.built))
	}
	if b := rig.build(t, radiohead); b.Tries != 0 || b.State != unreleased.StateWanted {
		t.Errorf("build = %+v, want still wanted with no try", b)
	}
	rig.now = rig.now.Add(2 * time.Minute)
	rig.work(t)
	if len(rig.builder.built) != 2 || rig.build(t, radiohead).State != unreleased.StateBuilt {
		t.Errorf("after the pause: builds = %d, want it built", len(rig.builder.built))
	}
}

func TestWorker_ABuildThatWorksStartsTheRefusalBackoffOver(t *testing.T) {
	calls := 0
	rig := newWorkRig(t, func(c artist.Channel) (shellunreleased.Built, error) {
		calls++
		if calls%2 == 1 {
			return shellunreleased.Built{}, &store.RefusedError{Err: errors.New("youtube music answered 429")}
		}
		return liftAndBigBoots(c)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}
	rig.work(t)
	rig.now = rig.now.Add(store.RetryBase)
	rig.work(t)
	rig.now = rig.now.Add(unreleased.BuildLasts)
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}
	rig.work(t)

	rig.now = rig.now.Add(store.RetryBase)
	rig.work(t)

	if calls != 4 {
		t.Errorf("builds = %d, want 4: the refusal after a working build pauses %v, not twice that", calls, store.RetryBase)
	}
}

func TestWorker_ALinkedArtistTheStoreNeverDetailsCountsATryAnHourAndIsGivenUp(t *testing.T) {
	rig := newWorkRig(t, func(artist.Channel) (shellunreleased.Built, error) {
		return shellunreleased.Built{}, fmt.Errorf("read the links: %w", unreleased.ErrNotDetailed)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	rig.work(t)
	if b := rig.build(t, radiohead); b.Tries != 1 || !b.NextAt.Equal(rig.now.Add(unreleased.NotReadyWait)) || b.State != unreleased.StateWanted {
		t.Fatalf("after one wait = %+v, want one try and due again in an hour", b)
	}
	for range unreleased.MaxTries - 1 {
		rig.now = rig.now.Add(unreleased.NotReadyWait)
		rig.work(t)
	}

	if b := rig.build(t, radiohead); b.State != unreleased.StateGivenUp || len(rig.builder.built) != unreleased.MaxTries {
		t.Errorf("after %d builds = %+v, want given up", len(rig.builder.built), b)
	}
}

func TestWorker_AnArtistTheStoreHasNotLinkedYetWaitsAnHourWithoutATry(t *testing.T) {
	rig := newWorkRig(t, func(artist.Channel) (shellunreleased.Built, error) {
		return shellunreleased.Built{}, fmt.Errorf("read the links: %w", unreleased.ErrNotReady)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	rig.work(t)

	if b := rig.build(t, radiohead); b.Tries != 0 || !b.NextAt.Equal(rig.now.Add(unreleased.NotReadyWait)) || b.State != unreleased.StateWanted {
		t.Errorf("build = %+v, want wanted again in an hour with no try", b)
	}
}

func TestWorker_ABuildItsCallerStopsChargesNoTryAndStaysDue(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	rig := newWorkRig(t, func(artist.Channel) (shellunreleased.Built, error) {
		stop()
		return shellunreleased.Built{}, fmt.Errorf("the build was stopped: %w", context.Canceled)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	if err := rig.worker.Work(ctx); err != nil {
		t.Fatalf("Work: %v", err)
	}

	if b := rig.build(t, radiohead); b.Tries != 0 || !b.NextAt.Equal(rig.now) || b.State != unreleased.StateWanted {
		t.Errorf("build = %+v, want still wanted now with no try, as nothing failed", b)
	}
}

func TestWorker_ASourcesCancelWhileTheJobRunsChargesATry(t *testing.T) {
	rig := newWorkRig(t, func(artist.Channel) (shellunreleased.Built, error) {
		return shellunreleased.Built{}, fmt.Errorf("read the released titles: %w", context.Canceled)
	})
	if err := rig.builds.Want(t.Context(), radiohead, rig.now); err != nil {
		t.Fatal(err)
	}

	rig.work(t)

	if b := rig.build(t, radiohead); b.Tries != 1 || !b.NextAt.After(rig.now) {
		t.Errorf("build = %+v, want one try charged and a later retry, as the job was not stopped", b)
	}
}

const buildJobEvery = time.Minute

func TestWorker_ASlowBuildIsSavedPartialBeforeTheJobsRunBudgetEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rig := newBuildRig(t)
		rig.linked(t, fullArtist())
		builds := memory.NewUnreleasedBuilds()
		if err := builds.Want(t.Context(), radiohead, buildStart); err != nil {
			t.Fatal(err)
		}
		worker, err := shellunreleased.NewWorker(shellunreleased.WorkerDeps{
			Builds: builds, Builder: rig.builderOutOfTimeAfterOneDetail(t, &bytes.Buffer{}), Now: func() time.Time { return buildStart },
			Jitter: func() float64 { return 0.5 }, Logger: quietLogger(),
		})
		if err != nil {
			t.Fatalf("NewWorker: %v", err)
		}
		job, cancel := context.WithTimeoutCause(t.Context(), background.RunBudget(buildJobEvery), background.ErrRunBudgetExceeded)
		defer cancel()

		if err := worker.Work(job); err != nil {
			t.Fatalf("Work: %v", err)
		}

		b, found, err := builds.Build(t.Context(), radiohead)
		if err != nil || !found || b.State != unreleased.StateBuilt || b.Complete || b.Tries != 0 {
			t.Errorf("build = %+v, found %v, %v; want the partial build saved with no try before the job's run budget ends", b, found, err)
		}
	})
}
