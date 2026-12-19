package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service/pipeline"
	"altune/api/shared/ids"
	"context"
	"sync"
	"testing"
)

type objectStore struct {
	mu        sync.Mutex
	objects   map[string]string
	storeErr  error
	deleteErr error
}

func (s *objectStore) Exists(_ context.Context, audioRef string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[audioRef]
	return ok, nil
}

func (s *objectStore) Store(_ context.Context, sourcePath, audioRef string) error {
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

func (s *objectStore) Delete(_ context.Context, audioRef string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.objects, audioRef)
	return nil
}

func (s *objectStore) holds(audioRef string) bool {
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
	originalRef string
}

func seedReadyTrack(t *testing.T) servedTrack {
	t.Helper()
	userID, trackID := ids.NewUserId(ids.Real()), ids.NewTrackId()
	originalRef := pipeline.BuildAudioRef(pipeline.TrackRef{
		ID: trackID, UserID: userID,
		Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
	}, "audio.mp3")
	sourceURL := "https://www.youtube.com/watch?v=currentAAAA"
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: domain.TrackSnapshot{
		ID: trackID, UserId: userID, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
		Status: domain.TrackReady, Streamable: true, AudioRef: &originalRef, AudioSourceURL: &sourceURL,
	}})
	store := &objectStore{objects: map[string]string{originalRef: "original bytes"}}
	return servedTrack{ledger: ledger, store: store, userID: userID, trackID: trackID, originalRef: originalRef}
}

func (r servedTrack) service(opts ...acquireTweak) *downloadtest.AcquisitionServices {
	return r.serviceStaged(noStages(deletingFrom(r.store)), opts...)
}

type audioDeleter interface {
	Delete(ctx context.Context, audioRef string) error
}

func deletingFrom(store audioDeleter) stageMod {
	return func(s *pipeline.StagePorts) { s.Orphans = pipeline.MustDirectDeleteOrphans(store) }
}

func (r servedTrack) serviceStaged(stages pipeline.StagePorts, opts ...acquireTweak) *downloadtest.AcquisitionServices {
	return mustAcquisitionServices(r.ledger, pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), r.store, scratchfiles.New(), downloadtest.VerificationPorts(), stages, opts...)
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
