package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/random"
	"context"
	"errors"
	"strings"
	"testing"
)

type discardingDeleter struct{}

func (discardingDeleter) Delete(context.Context, core.AudioRef) error { return nil }

func TestConstructors_RefuseAMissingTempWorkspace(t *testing.T) {
	builders := map[string]func() error{
		"NewDownloadStep": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Fetcher: previewingOrPlain(&fileWritingSearcher{}), Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: downloadtest.FixedNow}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"NewStoreStep": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: downloadtest.InstantSleep, Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"NewAcquireTrackAudioService": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			err := build()

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "workspace") {
				t.Errorf("%s error = %v, want ErrMissingCollaborator naming the constructor and the workspace", name, err)
			}
		})
	}
}

func TestConstructors_RefuseAMissingLedgerSourcesFetcherOrAudioStore(t *testing.T) {
	cases := map[string]func() error{
		"ledger": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(), AudioStore: newFakeAudioStore(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
		"source registry": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), AudioStore: newFakeAudioStore(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
		"audio store": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), Sources: pipeline.NewSourceRegistry(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
		"fetcher": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: downloadtest.FixedNow}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"sleeper": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Store: newFakeAudioStore(), Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"jitter source": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Store: newFakeAudioStore(), Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: downloadtest.InstantSleep}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"clock": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Fetcher: previewingOrPlain(&fileWritingSearcher{}), Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited()}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"timeout clock download step": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Fetcher: previewingOrPlain(&fileWritingSearcher{}), Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: downloadtest.FixedNow}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"timeout clock store step": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Store: newFakeAudioStore(), Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: downloadtest.InstantSleep, Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"audio store step audio store": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: downloadtest.InstantSleep, Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			missing := name
			for _, step := range []string{" step audio store", " download step", " store step"} {
				missing = strings.TrimSuffix(missing, step)
			}

			err := build()

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), missing) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %q", err, name)
			}
		})
	}
}

func TestConstructors_RefuseAMissingVerificationPort(t *testing.T) {
	cases := map[string]func(*pipeline.VerificationPorts){
		"Identifier":      func(v *pipeline.VerificationPorts) { v.Identifier = nil },
		"RecordingLookup": func(v *pipeline.VerificationPorts) { v.RecordingLookup = nil },
		"Rerecordings":    func(v *pipeline.VerificationPorts) { v.Rerecordings = nil },
		"Previews":        func(v *pipeline.VerificationPorts) { v.Previews = nil },
		"Recordings":      func(v *pipeline.VerificationPorts) { v.Recordings = nil },
	}
	for field, drop := range cases {
		t.Run(field, func(t *testing.T) {
			wiring := downloadtest.VerificationPorts()
			drop(&wiring)

			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Workspace: osWorkspace{}, Verification: wiring, Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), field) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %s", err, field)
			}
		})
	}
}

func TestConstructors_RefuseAMissingStagePort(t *testing.T) {
	cases := map[string]func(*pipeline.StagePorts){
		"Prober":        func(p *pipeline.StagePorts) { p.Prober = nil },
		"Tagger":        func(p *pipeline.StagePorts) { p.Tagger = nil },
		"Rejections":    func(p *pipeline.StagePorts) { p.Rejections = nil },
		"StoredAudio":   func(p *pipeline.StagePorts) { p.StoredAudio = nil },
		"Orphans":       func(p *pipeline.StagePorts) { p.Orphans = nil },
		"Skips":         func(p *pipeline.StagePorts) { p.Skips = nil },
		"SourceKeys":    func(p *pipeline.StagePorts) { p.SourceKeys = nil },
		"Events":        func(p *pipeline.StagePorts) { p.Events = nil },
		"DownloadLimit": func(p *pipeline.StagePorts) { p.DownloadLimit = nil },
		"Observer":      func(p *pipeline.StagePorts) { p.Observer = nil },
		"Sleep":         func(p *pipeline.StagePorts) { p.Sleep = nil },
		"Timeout":       func(p *pipeline.StagePorts) { p.Timeout = nil },
		"Now":           func(p *pipeline.StagePorts) { p.Now = nil },
		"Unit":          func(p *pipeline.StagePorts) { p.Unit = nil },
	}
	for field, drop := range cases {
		t.Run(field, func(t *testing.T) {
			stages := downloadtest.StagePorts()
			drop(&stages)

			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: stages}, pipeline.DefaultAcquireSettings())

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), field) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %s", err, field)
			}
		})
	}
}
