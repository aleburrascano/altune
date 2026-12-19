package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
)

type recordingTagger struct {
	mu    sync.Mutex
	paths []string
	tags  []core.TrackTags
	err   error
}

func (r *recordingTagger) Tag(_ context.Context, filePath string, tags core.TrackTags) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.paths = append(r.paths, filePath)
	r.tags = append(r.tags, tags)
	return r.err
}

func (r *recordingTagger) calls() ([]string, []core.TrackTags) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.paths...), append([]core.TrackTags(nil), r.tags...)
}

func pendingBlindingLights() core.TrackSnapshot {
	return core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours", Status: core.TrackPending,
	}
}

func acquireTrack(t *testing.T, track core.TrackSnapshot, deps pipeline.AcquireDeps) (*memory.Ledger, error) {
	t.Helper()
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: track})
	deps.Ledger, deps.AudioStore, deps.Workspace = ledger, &objectStore{objects: map[core.AudioRef]string{}}, scratchfiles.New()
	svc := pipeline.MustNewAcquireTrackAudioService(deps, pipeline.DefaultAcquireSettings())
	return ledger, errtest.Surface(svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID}))
}

func requireReady(t *testing.T, got memory.LedgerTrack, err error) {
	t.Helper()
	if err != nil || got.Status != core.TrackReady {
		t.Fatalf("Execute = %v, status = %v, want the track acquired", err, got.Status)
	}
}

type pathlessSource struct{ downloadtest.FreshAudioSource }

func (pathlessSource) Name() core.SourceName { return "pathless" }

func (pathlessSource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, nil
}

func TestExecute_ADownloadWithoutAFileFailsTheAcquisitionAndIsNeverTagged(t *testing.T) {
	tagger := &recordingTagger{}
	track := pendingBlindingLights()

	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(pathlessSource{}), Verification: downloadtest.VerificationPorts(), Stages: noStages(taggedBy(tagger))})

	if err == nil || !strings.Contains(err.Error(), "fetcher returned no file") {
		t.Fatalf("Execute = %v, want the download to fail because the fetcher returned no file", err)
	}
	if got, _ := ledger.Track(track.ID); got.Status == core.TrackReady {
		t.Errorf("status = %v, want the track not acquired", got.Status)
	}
	if paths, _ := tagger.calls(); len(paths) != 0 {
		t.Fatalf("tagger called for a download without a file: %v", paths)
	}
}

func TestExecute_WithoutATaggerTheTrackIsStillAcquired(t *testing.T) {
	track := pendingBlindingLights()

	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), Verification: downloadtest.VerificationPorts(), Stages: noStages()})

	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
}

func TestExecute_ATaggingFailureIsSwallowed(t *testing.T) {
	track := pendingBlindingLights()

	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), Verification: downloadtest.VerificationPorts(), Stages: noStages(taggedBy(&recordingTagger{err: errors.New("boom")}))})

	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
}

func TestExecute_TheTaggingFailureLogRedactsHostPaths(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelInfo)
	tagger := &recordingTagger{err: errors.New("open /run/secrets/altune/yt_cookies.txt: permission denied")}
	track := pendingBlindingLights()

	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), Verification: downloadtest.VerificationPorts(), Stages: noStages(taggedBy(tagger))})

	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
	logged := logs.String()
	if !strings.Contains(logged, "tagging_failed") {
		t.Fatalf("expected the tagging failure log, got:\n%s", logged)
	}
	if strings.Contains(logged, "/run/secrets") {
		t.Fatalf("a host path leaked into the log:\n%s", logged)
	}
	if !strings.Contains(logged, "permission denied") {
		t.Fatalf("redaction dropped the diagnostic text:\n%s", logged)
	}
}

func TestExecute_TagsTheDownloadedFileWithTheTracksMetadata(t *testing.T) {
	track := pendingBlindingLights()
	albumArtist, genre, year, number := "The Weeknd", "Pop", 2020, 4
	track.AlbumArtist, track.Genre, track.Year, track.TrackNumber = &albumArtist, &genre, &year, &number
	tagger := &recordingTagger{}

	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), Verification: downloadtest.VerificationPorts(), Stages: noStages(taggedBy(tagger))})

	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
	paths, tags := tagger.calls()
	if len(paths) != 1 || !strings.HasSuffix(paths[0], "audio.mp3") {
		t.Fatalf("tagged %v, want the downloaded audio.mp3 once", paths)
	}
	want := core.TrackTags{
		Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
		AlbumArtist: "The Weeknd", Genre: "Pop", Year: 2020, TrackNumber: 4,
	}
	if tags[0] != want {
		t.Errorf("tags = %+v, want %+v", tags[0], want)
	}
}

func TestExecute_EmbedsOnlyTheProvenISRC(t *testing.T) {
	const isrc = "USRC17607839"
	resolved := &resolver{identity: core.ResolvedRecording{ISRC: isrc, MBID: "rec-1", MBIDs: []core.MBID{"rec-1"}}}
	pin := core.MBID("rec-1")
	for name, tc := range map[string]struct {
		catalogMBID *core.MBID
		want        string
	}{
		"the catalog pins the resolved recording": {&pin, isrc},
		"an unproven resolver ISRC":               {nil, ""},
	} {
		track := pendingBlindingLights()
		track.CatalogMBID = tc.catalogMBID
		tagger := &recordingTagger{}

		ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), Verification: resolving(resolved, downloadtest.VerificationPorts()), Stages: noStages(taggedBy(tagger))})

		requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
		if _, tags := tagger.calls(); len(tags) != 1 || string(tags[0].ISRC) != tc.want {
			t.Errorf("%s: tags = %+v, want one call with ISRC %q", name, tags, tc.want)
		}
	}
}

func TestNewTagStep_RefusesAMissingTagger(t *testing.T) {
	_, err := pipeline.NewTagStep(nil)

	if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), "tagger") {
		t.Errorf("error = %v, want ErrMissingCollaborator naming the tagger", err)
	}
}
