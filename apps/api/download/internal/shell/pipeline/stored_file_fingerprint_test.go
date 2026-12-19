package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

type storedBytesReader struct {
	store *bytesAudioStore
	err   error
}

func (r storedBytesReader) CopyStored(_ context.Context, audioRef core.AudioRef, dir string) (string, error) {
	if r.err != nil {
		return "", r.err
	}
	path := filepath.Join(dir, "stored"+filepath.Ext(string(audioRef)))
	return path, writeFixture(path, []byte(r.store.objects[audioRef]))
}

type contentRecordingIdentifier struct {
	mu       sync.Mutex
	contents []string
	storedID string
}

func (i *contentRecordingIdentifier) Identify(_ context.Context, path string, _ music.TrackLength) (core.RecordingMatch, error) {
	data, err := readFixture(path)
	if err != nil {
		return core.RecordingMatch{}, err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	i.contents = append(i.contents, string(data))
	if string(data) == "original bytes" {
		return core.RecordingMatch{FingerprintID: core.FingerprintID(i.storedID)}, nil
	}
	return core.RecordingMatch{}, nil
}

func (i *contentRecordingIdentifier) identifiedStoredFile() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	n := 0
	for _, c := range i.contents {
		if c == "original bytes" {
			n++
		}
	}
	return n
}

func seedUnknownSourceTrack(t *testing.T, ledger *memory.Ledger, trackId ids.TrackId) {
	t.Helper()
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	row.AudioSourceURL = nil
	row.StoredDuration = music.KnownTrackLength(112)
	ledger.Seed(row)
}

func TestExecuteReplace_FingerprintsTheStoredFileOnce(t *testing.T) {
	tests := map[string]struct {
		clearSource bool
		wantCalls   int
		wantLogged  bool
	}{
		"no source url identifies the stored file once": {clearSource: true, wantCalls: 1, wantLogged: true},
		"a known source url does not":                   {clearSource: false, wantCalls: 0, wantLogged: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
			if tt.clearSource {
				seedUnknownSourceTrack(t, ledger, trackId)
			}
			identifier := &contentRecordingIdentifier{storedID: "acoustid-of-the-stored-file"}
			logs := logging.CaptureText(t, slog.LevelInfo)
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store}, withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store}))

			if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
				t.Fatalf("ExecuteReplace: %v", err)
			}

			if got := identifier.identifiedStoredFile(); got != tt.wantCalls {
				t.Errorf("stored file identified %d times, want %d", got, tt.wantCalls)
			}
			logged := strings.Contains(logs.String(), "acquisition.replace_current_file_fingerprinted") &&
				strings.Contains(logs.String(), "stored_acoustid=acoustid-of-the-stored-file")
			if logged != tt.wantLogged {
				t.Errorf("fingerprint of the stored file logged = %v, want %v", logged, tt.wantLogged)
			}
		})
	}
}

func TestExecuteReplace_AFailedStoredCopyIsLoggedAndTheReplaceStillRuns(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	identifier := &contentRecordingIdentifier{storedID: "never-recorded"}
	logs := logging.CaptureText(t, slog.LevelInfo)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store}, withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store, err: errors.New("object storage unavailable")}))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want the replace to carry on without the stored fingerprint", err)
	}

	if !strings.Contains(logs.String(), "acquisition.replace_current_file_fingerprint_failed") {
		t.Errorf("logs = %q, want the failed stored copy reported", logs.String())
	}
	if strings.Contains(logs.String(), "acquisition.replace_current_file_fingerprinted") {
		t.Error("a failed copy must not log a fingerprint")
	}
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || *row.AudioRef == originalRef {
		t.Errorf("audio_ref = %v, want the replace to have swapped in the new audio", row.AudioRef)
	}
}

func TestExecuteReplace_TheStoredCopyWorkspaceIsRemovedWhateverTheOutcome(t *testing.T) {
	tests := map[string]error{
		"after a successful identify": nil,
		"after a failed copy":         errors.New("object storage unavailable"),
	}
	for name, copyErr := range tests {
		t.Run(name, func(t *testing.T) {
			ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
			seedUnknownSourceTrack(t, ledger, trackId)
			ws := newCreationRecordingWorkspace()
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store, Workspace: ws}, withServiceIdentifier(&contentRecordingIdentifier{}), withServiceStoredAudio(storedBytesReader{store: store, err: copyErr}))

			if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
				t.Fatalf("ExecuteReplace: %v", err)
			}

			if storedDirs := removedStoredCopyDirs(t, ws.createdDirs()); storedDirs != 1 {
				t.Errorf("stored copy dirs created = %d, want 1", storedDirs)
			}
		})
	}
}

func removedStoredCopyDirs(t *testing.T, createdDirs []string) int {
	t.Helper()
	storedDirs := 0
	for _, dir := range createdDirs {
		if !strings.Contains(dir, "stored-") {
			continue
		}
		storedDirs++
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("stored copy dir %s still exists (stat err = %v)", dir, err)
		}
	}
	return storedDirs
}

type uploadsByBytesSource struct {
	mu      sync.Mutex
	uploads map[string]string
	found   []core.AudioCandidate
	fetched []string
}

func (s *uploadsByBytesSource) Name() core.SourceName { return "uploads" }

func (s *uploadsByBytesSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	return s.found, nil
}

func (s *uploadsByBytesSource) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	s.mu.Lock()
	s.fetched = append(s.fetched, c.URL)
	s.mu.Unlock()
	path := filepath.Join(outDir, "audio.mp3")
	return fetchedFrom(path, writeFixture(path, []byte(s.uploads[c.URL])))
}

type acoustIDByBytesIdentifier struct {
	byBytes map[string]core.RecordingMatch
}

func (i acoustIDByBytesIdentifier) Identify(_ context.Context, path string, _ music.TrackLength) (core.RecordingMatch, error) {
	data, err := readFixture(path)
	if err != nil {
		return core.RecordingMatch{}, err
	}
	return i.byBytes[string(data)], nil
}

const (
	sameLengthCurrentURL = "https://www.youtube.com/watch?v=currentFile"
	sameLengthOtherURL   = "https://www.youtube.com/watch?v=otherUpload"
	recordingMBID        = "e7ca1ccd-65cf-43e3-9964-ffb5a0479077"
)

func sameLengthUploads() *uploadsByBytesSource {
	return &uploadsByBytesSource{
		uploads: map[string]string{sameLengthCurrentURL: "the current file again", sameLengthOtherURL: "another upload"},
		found: []core.AudioCandidate{
			downloadtest.Candidate(
				sameLengthCurrentURL,
				downloadtest.WithTitle("Blinding Lights"),
				downloadtest.WithChannel("The Weeknd - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(112),
				downloadtest.WithViewCount(9000000),
			),
			downloadtest.Candidate(
				sameLengthOtherURL,
				downloadtest.WithTitle("Blinding Lights"),
				downloadtest.WithChannel("The Weeknd - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(112),
				downloadtest.WithViewCount(1000),
			),
		},
	}
}

func replaceOfAnUnknownSource(t *testing.T, source *uploadsByBytesSource, fingerprintsOf func(*bytesAudioStore) []any) (*bytesAudioStore, error) {
	t.Helper()
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	resolver := &stubResolver{identity: core.ResolvedRecording{MBID: recordingMBID, Duration: music.KnownTrackLength(112)}}
	options := append(fingerprintsOf(store), withServiceResolver(resolver))
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: store}, options...)
	return store, errtest.Surface(svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}))
}

func storesBytes(store *bytesAudioStore, want string) bool {
	for _, stored := range store.objects {
		if stored == want {
			return true
		}
	}
	return false
}

func TestExecuteReplace_TheCurrentFileIsFoundByFingerprint(t *testing.T) {
	source := sameLengthUploads()
	identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
		"original bytes":         {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
		"the current file again": {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
		"another upload":         {FingerprintID: "acoustid-of-another-upload", MBIDs: []core.MBID{recordingMBID}},
	}}

	store, err := replaceOfAnUnknownSource(t, source, func(s *bytesAudioStore) []any {
		return []any{withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: s})}
	})
	if err != nil {
		t.Fatalf("ExecuteReplace: %v, want the same-length upload with another fingerprint stored", err)
	}
	if !slices.Contains(source.fetched, sameLengthCurrentURL) || !slices.Contains(source.fetched, sameLengthOtherURL) {
		t.Errorf("fetched %v, want both same-length candidates tried", source.fetched)
	}
	if storesBytes(store, "the current file again") || !storesBytes(store, "another upload") {
		t.Errorf("store = %v, want only the upload with a different fingerprint", store.objects)
	}
}

func TestExecuteReplace_NoFingerprintExcludesNothing(t *testing.T) {
	tests := map[string]struct {
		stored     func(*bytesAudioStore) []any
		wantLogged string
	}{
		"the stored copy fails": {
			stored: func(s *bytesAudioStore) []any {
				return []any{withServiceStoredAudio(storedBytesReader{store: s, err: errors.New("object storage unavailable")})}
			},
			wantLogged: "the stored file could not be fingerprinted",
		},
		"AcoustID has no id for the stored file": {
			stored: func(s *bytesAudioStore) []any {
				return []any{withServiceStoredAudio(storedBytesReader{store: s})}
			},
			wantLogged: "the fingerprint lookup returned no id for the stored file",
		},
		"no stored-audio reader is wired": {
			stored:     func(*bytesAudioStore) []any { return nil },
			wantLogged: "no stored-audio reader or identifier is wired",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			source := sameLengthUploads()
			identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
				"the current file again": {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
				"another upload":         {FingerprintID: "acoustid-of-another-upload", MBIDs: []core.MBID{recordingMBID}},
			}}
			logs := logging.CaptureText(t, slog.LevelInfo)

			store, err := replaceOfAnUnknownSource(t, source, func(s *bytesAudioStore) []any {
				return append(tt.stored(s), withServiceIdentifier(identifier))
			})
			if err != nil {
				t.Fatalf("ExecuteReplace: %v, want the replace to carry on", err)
			}
			if !slices.Contains(source.fetched, sameLengthCurrentURL) {
				t.Errorf("fetched %v, want the same-length top candidate tried, not excluded", source.fetched)
			}
			if !storesBytes(store, "the current file again") {
				t.Errorf("store = %v, want the top candidate stored: nothing is excluded without a fingerprint", store.objects)
			}
			if !strings.Contains(logs.String(), "level=WARN msg=acquisition.replace_current_file_unidentified") ||
				!strings.Contains(logs.String(), tt.wantLogged) {
				t.Errorf("logs = %q, want the missing exclusion warned: %s", logs.String(), tt.wantLogged)
			}
		})
	}
}

func TestExecuteReplace_AnOutageWithOnlyTheCurrentFileLeftIsSourceUnavailableAndRecordsNothing(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	healthy := &uploadsByBytesSource{
		uploads: map[string]string{sameLengthCurrentURL: "the current file again"},
		found: []core.AudioCandidate{
			downloadtest.Candidate(
				sameLengthCurrentURL,
				downloadtest.WithTitle("Blinding Lights"),
				downloadtest.WithChannel("The Weeknd - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(112),
			),
		},
	}
	rejections := memory.NewRejectionRepo(downloadtest.FixedNow, trackId)
	identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
		"original bytes":         {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
		"the current file again": {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
	}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(outageSource(), healthy), AudioStore: store}, withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: recordingMBID, Duration: music.KnownTrackLength(112)}}), withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store}), withServiceRejections(rejections))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})

	if pipeline.FailureCodeOf(err) != string(music.FailureSourceUnavailable) {
		t.Errorf("failure code = %q (%v), want source_unavailable: a source was down and the only candidate left was the current file", pipeline.FailureCodeOf(err), err)
	}
	if recorded := rejections.Recorded(); len(recorded) != 0 {
		t.Errorf("recorded = %+v, want nothing: the current file is not a lasting rejection", recorded)
	}
	if got := store.objects[originalRef]; got != "original bytes" {
		t.Errorf("stored audio = %q, want the original kept", got)
	}
}

func TestExecuteReplace_TheCurrentFileIsFoundWithoutAResolvedRecording(t *testing.T) {
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	source := sameLengthUploads()
	identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
		"original bytes":         {FingerprintID: "acoustid-of-the-stored-file"},
		"the current file again": {FingerprintID: "acoustid-of-the-stored-file"},
		"another upload":         {FingerprintID: "acoustid-of-another-upload"},
	}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: store}, withServiceResolver(&stubResolver{}), withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store}))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})
	if err != nil {
		t.Fatalf("ExecuteReplace: %v, want the other upload stored", err)
	}
	if storesBytes(store, "the current file again") || !storesBytes(store, "another upload") {
		t.Errorf("store = %v, want only the upload with a different fingerprint", store.objects)
	}
}

func withServiceStoredAudio(r ports.StoredAudioReader) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.StoredAudio = r }
}

func outageSource() findOnlySource {
	return findOnlySource{name: "down", err: &core.SourceUnavailableError{Source: "down", Err: errors.New("429")}}
}
