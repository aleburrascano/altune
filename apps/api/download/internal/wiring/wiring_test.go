package wiring_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/wiring"
	"altune/api/platform/outbound"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"context"
	"errors"
	"net/http"
	"testing"
)

type oneAttempt struct {
	attempt core.Attempt
	err     error
}

func (o oneAttempt) AttemptOf(context.Context, ids.TrackId) (core.Attempt, error) {
	return o.attempt, o.err
}

type databaseWithAttempt struct {
	ports.Database
	running oneAttempt
}

func (d databaseWithAttempt) Attempts() ports.AttemptFinder { return d.running }

func moduleWithDownloadsOff(t *testing.T, running oneAttempt) *wiring.Module {
	t.Helper()
	module, err := wiring.New(t.Context(), wiring.Deps{
		Transport:         outbound.DefaultTransport(),
		Database:          databaseWithAttempt{Database: memory.NewDatabase(downloadtest.FixedNow), running: running},
		InPlaceVerdicts:   struct{ ports.InPlaceVerdicts }{},
		Events:            events.NoopPublisher(),
		PipelineEvents:    downloadtest.NewPipelineEvents(),
		NewClient:         func(string, outbound.Policy, http.RoundTripper) *http.Client { return &http.Client{} },
		Library:           memory.NewLibrary(),
		StoredAudio:       memory.NoopStoredAudioReader(),
		Orphans:           struct{ ports.OrphanedAudioRecorder }{},
		RecordingResolver: memory.NoopRecordingResolver(),
		RecordingLookup:   memory.NoopRecordingLookup(),
		Rerecordings:      memory.NoopRerecordingFinder(),
		Now:               downloadtest.FixedNow,
		Sleep:             downloadtest.InstantSleep,
		NewTimer:          clock.NewTimer,
		NewTimeout:        clock.NewTimeout,
		NewTicker:         clock.NewTicker,
		Random:            random.Real,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return module
}

func TestModule_NamesTheAttemptOfASongAlsoWhenDownloadsAreOff(t *testing.T) {
	want := core.Attempt{Number: 4, IsRunning: true}
	module := moduleWithDownloadsOff(t, oneAttempt{attempt: want})

	if got, err := module.AttemptOf(t.Context(), ids.NewTrackId()); err != nil || got != want {
		t.Errorf("AttemptOf = %+v, %v, want %+v", got, err, want)
	}
}

func TestModule_SaysWhyTheAttemptCouldNotBeRead(t *testing.T) {
	errUnreadable := errors.New("jobs table unavailable")
	module := moduleWithDownloadsOff(t, oneAttempt{err: errUnreadable})

	if _, err := module.AttemptOf(t.Context(), ids.NewTrackId()); !errors.Is(err, errUnreadable) {
		t.Errorf("AttemptOf = %v, want it to say %v", err, errUnreadable)
	}
}
