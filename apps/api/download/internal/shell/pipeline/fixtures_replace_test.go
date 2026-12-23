package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"context"
	"sync"
	"testing"
)

type objectStore struct {
	mu        sync.Mutex
	objects   map[core.AudioRef]string
	storeErr  error
	deleteErr error
}

func (s *objectStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[audioRef]
	return ok, nil
}

func (s *objectStore) Store(_ context.Context, sourcePath string, audioRef core.AudioRef) error {
	if s.storeErr != nil {
		return s.storeErr
	}
	data, err := readFixture(sourcePath)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[audioRef] = string(data)
	return nil
}

func (s *objectStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.objects, audioRef)
	return nil
}

func (s *objectStore) holds(audioRef core.AudioRef) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[audioRef]
	return ok
}

type servedTrack struct {
	ledger      *memory.Ledger
	store       *objectStore
	userID      ids.UserId
	trackID     ids.TrackId
	originalRef core.AudioRef
}

func seedReadyTrack(t *testing.T) servedTrack {
	t.Helper()
	userID, trackID := ids.NewUserId(ids.Real()), ids.NewTrackId()
	originalRef := pipeline.BuildAudioRef(pipeline.TrackRef{
		ID: trackID, UserID: userID,
		Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
	}, "audio.mp3")
	sourceURL := "https://www.youtube.com/watch?v=currentAAAA"
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: trackID, UserId: userID, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
		Status: core.TrackReady, Streamable: true, AudioRef: &originalRef, AudioSourceURL: &sourceURL,
	}})
	store := &objectStore{objects: map[core.AudioRef]string{originalRef: "original bytes"}}
	return servedTrack{ledger: ledger, store: store, userID: userID, trackID: trackID, originalRef: originalRef}
}

func seedPendingTrack(t *testing.T) servedTrack {
	t.Helper()
	served := seedReadyTrack(t)
	track, _ := served.ledger.Track(served.trackID)
	track.Status, track.AudioRef, track.Streamable = core.TrackPending, nil, false
	served.ledger.Seed(track)
	return served
}

func (r servedTrack) service(opts ...acquireTweak) *downloadtest.AcquisitionServices {
	return r.serviceStaged(noStages(deletingFrom(r.store)), opts...)
}

type audioDeleter interface {
	Delete(ctx context.Context, audioRef core.AudioRef) error
}

func deletingFrom(store audioDeleter) stageMod {
	return func(s *pipeline.StagePorts) { s.Orphans = pipeline.MustDirectDeleteOrphans(store) }
}

func (r servedTrack) serviceStaged(stages pipeline.StagePorts, opts ...acquireTweak) *downloadtest.AcquisitionServices {
	return mustAcquisitionServices(pipeline.AcquireDeps{Ledger: r.ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: r.store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: stages}, opts...)
}

type stageMod func(*pipeline.StagePorts)

func noStages(mods ...stageMod) pipeline.StagePorts {
	stages := downloadtest.StagePorts()
	for _, mod := range mods {
		mod(&stages)
	}
	return stages
}

func probedBy(p ports.AudioProber) stageMod { return func(s *pipeline.StagePorts) { s.Prober = p } }

func taggedBy(t ports.AudioTagger) stageMod { return func(s *pipeline.StagePorts) { s.Tagger = t } }

func rejectingInto(r ports.RejectionStore) stageMod {
	return func(s *pipeline.StagePorts) { s.Rejections = r }
}

func readingStoredFrom(r ports.StoredAudioReader) stageMod {
	return func(s *pipeline.StagePorts) { s.StoredAudio = r }
}

func orphaningInto(q ports.OrphanedAudioRecorder) stageMod {
	return func(s *pipeline.StagePorts) { s.Orphans = q }
}

func verifiedBy(identifier ports.AudioIdentifier) pipeline.VerificationPorts {
	wiring := downloadtest.VerificationPorts()
	wiring.Identifier = identifier
	return wiring
}

func resolving(resolver ports.RecordingResolver, wiring pipeline.VerificationPorts) pipeline.VerificationPorts {
	wiring.Recordings = resolver
	return wiring
}
