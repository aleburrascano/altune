package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type progressStages struct {
	mu     sync.Mutex
	stages []string
}

func (p *progressStages) Publish(_ context.Context, _ ids.UserId, payload events.Payload) {
	progress, ok := payload.(events.TrackAcquisitionProgress)
	if !ok {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stages = append(p.stages, string(progress.Stage))
}

func (p *progressStages) reported() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.stages)
}

type finishedJob struct {
	record core.JobRecord
	stages []string
}

func scheduleAndFinish(t *testing.T, source ports.AudioSource) finishedJob {
	t.Helper()
	return acquireSetup{source: source, verification: downloadtest.VerificationPorts(), stages: downloadtest.StagePorts()}.finishedJob(t)
}

type acquireSetup struct {
	source       ports.AudioSource
	verification pipeline.VerificationPorts
	stages       pipeline.StagePorts
}

func (a acquireSetup) finishedJob(t *testing.T) finishedJob {
	t.Helper()
	var job finishedJob
	synctest.Test(t, func(t *testing.T) {
		track := pendingBlindingLightsOfKnownLength()
		ledger := memory.NewLedger(track)
		svc := downloadtest.NewAcquisitionServices(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(a.source), AudioStore: memory.NewAudioStore(), Workspace: scratchfiles.New(), Verification: a.verification, Stages: a.stages}, pipeline.DefaultAcquireSettings())
		progress := &progressStages{}
		scheduler := newTestScheduler(t, svc, withTestSchedulerEvents(progress))
		defer scheduler.Shutdown(t.Context())
		if outcome, err := scheduler.Schedule(t.Context(), track.UserId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}

		time.Sleep(10 * time.Second)
		synctest.Wait()

		recent := scheduler.Status(t.Context()).Recent
		if len(recent) != 1 || recent[0].TrackID != track.ID {
			t.Fatalf("Recent = %+v, want the one finished job of %s", recent, track.ID)
		}
		job = finishedJob{record: recent[0], stages: progress.reported()}
	})
	if t.Failed() {
		t.FailNow()
	}
	return job
}

type timedSource struct {
	downloadtest.PerURLSource
	takes map[string]time.Duration
	clock *clocktest.Manual
}

func (s timedSource) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	s.clock.Advance(s.takes[candidate.URL])
	return errtest.SurfaceValue(s.PerURLSource.Fetch(ctx, candidate, outDir))
}

var pipelineStages = []string{"search", "select", "download", "tag", "store", "update_track"}

const (
	failingRank1URL = "https://music.youtube.com/watch?v=rank1AAAAAA"
	storedRank2URL  = "https://www.youtube.com/watch?v=rank2AAAAAA"
)

func TestStatus_AJobReportsEveryPipelineStageInOrderAndTheSourceItStored(t *testing.T) {
	job := scheduleAndFinish(t, downloadtest.FreshAudioSource{})

	if !slices.Equal(job.stages, pipelineStages) {
		t.Errorf("progress stages = %v, want %v", job.stages, pipelineStages)
	}
	if want := "https://www.youtube.com/watch?v=freshAAAAAA"; job.record.ResolvedSource != want {
		t.Errorf("resolved source = %q, want %q, the selected candidate", job.record.ResolvedSource, want)
	}
}

func TestStatus_AJobTimesEveryPipelineStageThatRanAndOnlyThose(t *testing.T) {
	source := downloadtest.PerURLSource{Found: downloadtest.BlindingLightsAt(failingRank1URL), Broken: map[string]bool{failingRank1URL: true}}

	job := scheduleAndFinish(t, source)

	got := []string{}
	for stage := range job.record.StageMs {
		if slices.Contains(pipelineStages, stage) {
			got = append(got, stage)
		}
	}
	slices.Sort(got)
	if want := []string{"download", "search", "select"}; !slices.Equal(got, want) {
		t.Errorf("timed pipeline stages = %v, want %v: the failed stage is timed, the skipped ones are absent", got, want)
	}
}

func TestStatus_AJobSumsTheTimeOfEveryFetchAndReportsTheFormatAndFileItStored(t *testing.T) {
	format := core.SourceFormat{ID: "140", Codec: "mp4a.40.2"}
	manual := clocktest.NewManual(time.Unix(0, 0))
	source := timedSource{
		clock: manual,
		PerURLSource: downloadtest.PerURLSource{
			Found:   downloadtest.BlindingLightsAt(failingRank1URL, storedRank2URL),
			Formats: map[string]core.SourceFormat{storedRank2URL: format},
			Broken:  map[string]bool{failingRank1URL: true},
		},
		takes: map[string]time.Duration{failingRank1URL: 120 * time.Millisecond, storedRank2URL: 30 * time.Millisecond},
	}

	stages := downloadtest.StagePorts()
	stages.Now = manual.Now
	stages.DownloadLimit = pipeline.MustLimitedTo(1)

	job := acquireSetup{source: source, verification: downloadtest.VerificationPorts(), stages: stages}.finishedJob(t)

	if got := job.record.StageMs["download.full"]; got != 150 {
		t.Errorf("download.full = %dms, want 150, summed across both candidates' fetches", got)
	}
	if job.record.Source != format {
		t.Errorf("source format = %+v, want %+v, the format of the file it kept", job.record.Source, format)
	}
	if want := (core.StoredFile{Bytes: int64(len("audio bytes")), Codec: "mp3"}); job.record.Stored != want {
		t.Errorf("stored file = %+v, want %+v", job.record.Stored, want)
	}
}

type resolvedBlindingLights struct{}

func (resolvedBlindingLights) Resolve(context.Context, music.RecordingIdentity) (core.ResolvedRecording, error) {
	return core.ResolvedRecording{MBID: "mb-blinding-lights", MBIDs: []core.MBID{"mb-blinding-lights"}}, nil
}

type matchlessIdentifier struct{}

func (matchlessIdentifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	return core.RecordingMatch{}, nil
}

func TestStatus_AJobReportsTheStoredCandidateAsItsSource(t *testing.T) {
	source := downloadtest.PerURLSource{Found: downloadtest.BlindingLightsAt(failingRank1URL, storedRank2URL), Broken: map[string]bool{failingRank1URL: true}}

	verification := downloadtest.VerificationPorts()
	verification.Recordings, verification.Identifier = resolvedBlindingLights{}, matchlessIdentifier{}

	job := acquireSetup{source: source, verification: verification, stages: downloadtest.StagePorts()}.finishedJob(t)

	if job.record.State != core.JobSucceeded || job.record.ResolvedSource != storedRank2URL {
		t.Errorf("job = %v from %q, want succeeded from the stored rank-2 candidate %q", job.record.State, job.record.ResolvedSource, storedRank2URL)
	}
}
