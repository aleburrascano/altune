package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"os"
	"path/filepath"
	"testing"
)

func clipFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clip.mp3")
	if err := os.WriteFile(path, downloadtest.Clip, 0o600); err != nil {
		t.Fatalf("write the clip: %v", err)
	}
	return path
}

func TestSilentAudioProber_AcceptsAFileWithNoLengthLikeTheRealProberWithNoTools(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	probers := map[string]ports.AudioProber{
		"silent":                 downloadtest.SilentAudioProber(),
		"ffprobe, not installed": ytdlp.MustNewFfprobeProber(t.TempDir(), memory.NoopVerifySkipRecorder(), ytdlp.ProberSettings{}),
	}
	for name, prober := range probers {
		t.Run(name, func(t *testing.T) {
			file := clipFile(t)

			length, err := prober.ProbeDuration(t.Context(), file)
			if err == nil || length.Known() {
				t.Errorf("ProbeDuration = %v, %v, want no length and an error the download step reads as a skipped check", length, err)
			}
			if err := prober.ValidateDecodable(t.Context(), file); err != nil {
				t.Errorf("ValidateDecodable = %v, want nil: a missing decoder accepts the file", err)
			}
		})
	}
}

func TestSilentAudioRefLookup_SaysAnUnusedFileIsFreeLikeTheLedger(t *testing.T) {
	track := ids.NewTrackId()
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: domain.TrackSnapshot{ID: track, UserId: ids.NewUserId(ids.Real())}})
	lookups := map[string]ports.AudioRefLookup{
		"silent": downloadtest.SilentAudioRefLookup(),
		"ledger": ledger,
	}
	for name, lookup := range lookups {
		t.Run(name, func(t *testing.T) {
			inUse, err := lookup.AudioRefInUse(t.Context(), "audio/nobody-has-this.mp3", track)

			if err != nil || inUse {
				t.Errorf("AudioRefInUse = %v, %v, want false and no error for a file no track points at", inUse, err)
			}
		})
	}
}

func TestSilentRecordingSearch_FindsNoRecordingAndNoError(t *testing.T) {
	got, err := downloadtest.SilentRecordingSearch().SearchRecordings(t.Context(), "Fixture Song Fixture Artist", 5)

	if err != nil || len(got) != 0 {
		t.Errorf("SearchRecordings = %v, %v, want none and no error", got, err)
	}
}
