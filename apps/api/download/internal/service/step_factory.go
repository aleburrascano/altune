package service

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/random"
)

type stepFactoryDeps struct {
	Sources         *SourceRegistry
	Tagger          ports.AudioTagger
	Store           ports.AudioWriter
	Prober          ports.AudioProber
	Identifier      ports.AudioIdentifier
	Lookup          ports.RecordingLookup
	Skips           ports.VerifySkipRecorder
	Orphans         ports.OrphanedAudioRecorder
	Ledger          ports.LibraryTracks
	Evidence        ports.EvidenceCodec
	Workspace       ports.ScratchFolder
	Limit           *ConcurrencyLimit
	Sleep           clock.Sleeper
	Unit            random.Unit
	Now             clock.Func
	Cuts            Cuts
	ConfidenceFloor float64
	StoreKeyPrefix  string
	FloorKbps       int
}

type stepFactory struct {
	deps stepFactoryDeps
}

func newStepFactory(deps stepFactoryDeps) stepFactory {
	return stepFactory{deps: deps}
}

func (f stepFactory) build(userId ids.UserId, trackId ids.TrackId) Pipeline {
	d := f.deps
	return buildCoreSteps(d.Sources, d.Tagger, d.Store, d.Prober, d.Identifier, d.Lookup, d.Skips, d.Orphans, d.Ledger, d.Sleep, d.Unit, d.Now, d.Workspace, d.Limit,
		DownloadSettings{Cuts: d.Cuts, VerifyWidth: ProdVerifyWidth, CandidateTimeout: DefaultCandidateTimeout, ConfidenceFloor: d.ConfidenceFloor},
		StoreSettings{OwnerID: userId, OwnTrackID: trackId, KeyPrefix: d.StoreKeyPrefix}).
		withUpdateTrack(NewUpdateTrackStep(UpdateTrackDeps{Ledger: d.Ledger, Evidence: d.Evidence, Now: d.Now, FloorKbps: d.FloorKbps}, userId, trackId))
}
