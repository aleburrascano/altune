package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
)

const loggedCap = 5

type pendingLedger struct {
	contracttest.Rules
	track core.TrackSnapshot
}

func (l *pendingLedger) Get(context.Context, ids.TrackId, ids.UserId) (*core.TrackSnapshot, error) {
	track := l.track
	return &track, nil
}

func (l *pendingLedger) Complete(context.Context, core.TrackClaim, core.Completion) error {
	return nil
}

func (l *pendingLedger) Fail(context.Context, core.TrackClaim, string) error {
	return nil
}

func (l *pendingLedger) Refuse(context.Context, core.TrackClaim) error { return nil }

func (l *pendingLedger) RevertAt(context.Context, core.TrackSnapshot) error { return nil }

func (l *pendingLedger) Requeue(context.Context, ids.TrackId) error {
	return nil
}

func (l *pendingLedger) AudioRefInUse(context.Context, core.AudioRef, ids.TrackId) (bool, error) {
	return false, nil
}

type topicUpload struct{}

func (topicUpload) Name() core.SourceName { return "topic-upload" }

func (topicUpload) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=boysdontcry",
		downloadtest.WithTitle("Boys Don't Cry"),
		downloadtest.WithChannel("The Cure - Topic"),
		downloadtest.WithCategories([]string{"Music"}),
	)}, nil
}

func (topicUpload) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.mp3")
	return core.FetchedAudio{Path: path}, writeFixture(path, []byte("downloaded bytes"))
}

func acquireIdentifiedAs(t *testing.T, results []core.FingerprintHit) {
	t.Helper()
	track := core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: "Boys Don't Cry", Artist: "The Cure", Album: "Three Imaginary Boys", Status: core.TrackPending,
	}
	svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: &pendingLedger{track: track}, Sources: pipeline.NewSourceRegistry(topicUpload{}), AudioStore: storedAudio{}, Workspace: scratchfiles.New(), Verification: resolving(resolvedTo("mbid-a"), verifiedBy(&identifier{match: core.RecordingMatch{FingerprintID: "ac-1", Results: results}})), Stages: noStages()}, pipeline.DefaultAcquireSettings())

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})
}

type loggedResult struct {
	Score      float64  `json:"score"`
	Recordings []string `json:"recordings"`
}

func loggedVerdictResults(t *testing.T, buf *logging.Capture) []loggedResult {
	t.Helper()
	lines := bufio.NewScanner(strings.NewReader(buf.String()))
	for lines.Scan() {
		var record struct {
			Msg     string         `json:"msg"`
			Results []loggedResult `json:"results"`
		}
		if json.Unmarshal(lines.Bytes(), &record) == nil && record.Msg == "acquisition.audio_verdict" {
			return record.Results
		}
	}
	t.Fatalf("no acquisition.audio_verdict record in:\n%s", buf.String())
	return nil
}

func TestExecute_TheAudioVerdictLogCarriesTheAcoustIDResults(t *testing.T) {
	buf := logging.CaptureJSON(t, slog.LevelInfo)

	acquireIdentifiedAs(t, []core.FingerprintHit{
		{Score: 0.97, Recordings: []core.LinkedRecording{{MBID: "mbid-a"}, {MBID: "mbid-b"}}},
		{Score: 0.41},
	})

	logged := loggedVerdictResults(t, buf)
	if len(logged) != 2 || logged[0].Score != 0.97 || logged[1].Score != 0.41 {
		t.Fatalf("logged results = %+v, want scores 0.97 and 0.41", logged)
	}
	if got := logged[0].Recordings; len(got) != 2 || got[0] != "mbid-a" || got[1] != "mbid-b" {
		t.Fatalf("first recordings = %v, want [mbid-a mbid-b]", got)
	}
}

func TestExecute_TheAudioVerdictLogCapsTheResultsAndTheirRecordings(t *testing.T) {
	buf := logging.CaptureJSON(t, slog.LevelInfo)
	recordings := make([]core.LinkedRecording, loggedCap+3)
	results := make([]core.FingerprintHit, loggedCap+3)
	for i := range results {
		results[i] = core.FingerprintHit{Score: 0.5, Recordings: recordings}
	}

	acquireIdentifiedAs(t, results)

	logged := loggedVerdictResults(t, buf)
	if len(logged) != loggedCap {
		t.Fatalf("logged %d results, want the cap %d", len(logged), loggedCap)
	}
	if got := len(logged[0].Recordings); got != loggedCap {
		t.Fatalf("logged %d recordings, want the cap %d", got, loggedCap)
	}
}
