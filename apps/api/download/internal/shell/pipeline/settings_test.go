package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"errors"
	"testing"
	"time"
)

func TestNewAcquireTrackAudioService_RefusesSettingsThatCannotWork(t *testing.T) {
	cases := map[string]func(*pipeline.AcquireSettings){
		"a zero acquire timeout":      func(s *pipeline.AcquireSettings) { s.Timeout = 0 },
		"a negative acquire timeout":  func(s *pipeline.AcquireSettings) { s.Timeout = -time.Second },
		"a negative confidence floor": func(s *pipeline.AcquireSettings) { s.ConfidenceFloor = -0.1 },
		"a negative superseded grace": func(s *pipeline.AcquireSettings) { s.SupersededAudioGrace = -time.Second },
		"a negative proven cut":       func(s *pipeline.AcquireSettings) { s.ProvenMaxBitErrorRate = -0.1 },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			settings := pipeline.DefaultAcquireSettings()
			spoil(&settings)

			svc, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), Sources: pipeline.NewSourceRegistry(), AudioStore: newFakeAudioStore(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, settings)

			if !errors.Is(err, pipeline.ErrInvalidSetting) || svc != nil {
				t.Fatalf("NewAcquireTrackAudioService = %v, %v, want ErrInvalidSetting and no service", svc, err)
			}
		})
	}
}

func TestNewAcquireTrackAudioService_AcceptsAZeroConfidenceFloor(t *testing.T) {
	settings := pipeline.DefaultAcquireSettings()
	settings.ConfidenceFloor = 0

	if _, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), Sources: pipeline.NewSourceRegistry(), AudioStore: newFakeAudioStore(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, settings); err != nil {
		t.Fatalf("NewAcquireTrackAudioService with a zero floor = %v, want it accepted", err)
	}
}

func TestNewDownloadStep_RefusesSettingsThatCannotWork(t *testing.T) {
	cases := map[string]func(*pipeline.DownloadSettings){
		"a zero verify width":          func(s *pipeline.DownloadSettings) { s.VerifyWidth = 0 },
		"a zero candidate timeout":     func(s *pipeline.DownloadSettings) { s.CandidateTimeout = 0 },
		"a negative candidate timeout": func(s *pipeline.DownloadSettings) { s.CandidateTimeout = -time.Second },
		"a negative confidence floor":  func(s *pipeline.DownloadSettings) { s.ConfidenceFloor = -0.1 },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			settings := pipeline.DefaultDownloadSettings()
			spoil(&settings)

			step, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Fetcher: previewingOrPlain(&fileWritingSearcher{}), Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: downloadtest.FixedNow}, settings)

			if !errors.Is(err, pipeline.ErrInvalidSetting) || step != nil {
				t.Fatalf("NewDownloadStep = %v, %v, want ErrInvalidSetting and no step", step, err)
			}
		})
	}
}
