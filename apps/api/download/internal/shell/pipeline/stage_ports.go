package pipeline

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/random"
	"errors"
)

type StagePorts struct {
	Prober        ports.AudioProber
	Tagger        ports.AudioTagger
	Rejections    ports.RejectionStore
	StoredAudio   ports.StoredAudioReader
	Orphans       ports.OrphanedAudioRecorder
	Skips         ports.VerifySkipRecorder
	Evidence      ports.EvidenceCodec
	SourceKeys    ports.SourceKeyer
	Events        events.Publisher
	DownloadLimit *ConcurrencyLimit
	Observer      func(*AcquisitionContext)
	Sleep         clock.Sleeper
	Now           clock.Func
	Timeout       clock.TimeoutFunc
	Unit          random.Unit
}

func NoObserver() func(*AcquisitionContext) { return func(*AcquisitionContext) {} }

func (p StagePorts) validate(owner string) error {
	return errors.Join(
		MissingPort(owner, "Prober", p.Prober),
		MissingPort(owner, "Tagger", p.Tagger),
		MissingPort(owner, "Rejections", p.Rejections),
		MissingPort(owner, "StoredAudio", p.StoredAudio),
		MissingPort(owner, "Orphans", p.Orphans),
		MissingPort(owner, "Skips", p.Skips),
		MissingPort(owner, "Evidence", p.Evidence),
		MissingPort(owner, "SourceKeys", p.SourceKeys),
		MissingPort(owner, "Events", p.Events),
		MissingPort(owner, "DownloadLimit", p.DownloadLimit),
		MissingPort(owner, "Observer", p.Observer),
		MissingPort(owner, "Sleep", p.Sleep),
		MissingPort(owner, "Now", p.Now),
		MissingPort(owner, "Timeout", p.Timeout),
		MissingPort(owner, "Unit", p.Unit),
	)
}
