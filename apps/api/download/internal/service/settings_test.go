package service_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/service"
	"altune/api/shared/clock"
	"errors"
	"testing"
	"time"
)

func TestNewAcquireTrackAudioService_RefusesSettingsThatCannotWork(t *testing.T) {
	cases := map[string]func(*service.AcquireSettings){
		"a zero acquire timeout":      func(s *service.AcquireSettings) { s.Timeout = 0 },
		"a negative acquire timeout":  func(s *service.AcquireSettings) { s.Timeout = -time.Second },
		"a negative confidence floor": func(s *service.AcquireSettings) { s.ConfidenceFloor = -0.1 },
		"a negative superseded grace": func(s *service.AcquireSettings) { s.SupersededAudioGrace = -time.Second },
		"a negative proven cut":       func(s *service.AcquireSettings) { s.ProvenMaxBitErrorRate = -0.1 },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			settings := service.DefaultAcquireSettings()
			spoil(&settings)

			svc, err := service.NewAcquireTrackAudioService(memory.NewLedger(), service.NewSourceRegistry(), newFakeAudioStore(), osWorkspace{}, downloadtest.VerificationPorts(), downloadtest.StagePorts(), settings)

			if !errors.Is(err, service.ErrInvalidSetting) || svc != nil {
				t.Fatalf("NewAcquireTrackAudioService = %v, %v, want ErrInvalidSetting and no service", svc, err)
			}
		})
	}
}

func TestNewAcquireTrackAudioService_AcceptsAZeroConfidenceFloor(t *testing.T) {
	settings := service.DefaultAcquireSettings()
	settings.ConfidenceFloor = 0

	if _, err := service.NewAcquireTrackAudioService(memory.NewLedger(), service.NewSourceRegistry(), newFakeAudioStore(), osWorkspace{}, downloadtest.VerificationPorts(), downloadtest.StagePorts(), settings); err != nil {
		t.Fatalf("NewAcquireTrackAudioService with a zero floor = %v, want it accepted", err)
	}
}

func TestNewDownloadStep_RefusesSettingsThatCannotWork(t *testing.T) {
	cases := map[string]func(*service.DownloadSettings){
		"a zero verify width":          func(s *service.DownloadSettings) { s.VerifyWidth = 0 },
		"a zero candidate timeout":     func(s *service.DownloadSettings) { s.CandidateTimeout = 0 },
		"a negative candidate timeout": func(s *service.DownloadSettings) { s.CandidateTimeout = -time.Second },
		"a negative confidence floor":  func(s *service.DownloadSettings) { s.ConfidenceFloor = -0.1 },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			settings := service.DefaultDownloadSettings()
			spoil(&settings)

			step, err := service.NewDownloadStep(service.DownloadStepDeps{Fetcher: previewingOrPlain(&fileWritingSearcher{}), Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: service.Unlimited(), Now: clock.Now}, settings)

			if !errors.Is(err, service.ErrInvalidSetting) || step != nil {
				t.Fatalf("NewDownloadStep = %v, %v, want ErrInvalidSetting and no step", step, err)
			}
		})
	}
}
