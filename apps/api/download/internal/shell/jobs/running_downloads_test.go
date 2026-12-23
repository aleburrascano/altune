package jobs_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
)

type runningJobs struct {
	found []core.RunningJob
	err   error
}

func (r runningJobs) FindRunning(context.Context, ids.UserId, int) (found []core.RunningJob, total int, err error) {
	return r.found, len(r.found), r.err
}

type noStages struct{}

func (noStages) StageOf(ids.TrackId, core.ClaimNumber) string { return "" }

type namesDown struct{ err error }

func (n namesDown) NamesOf(context.Context, ids.UserId, []ids.TrackId) (map[ids.TrackId]core.TrackName, error) {
	return nil, n.err
}

func TestRunningDownloads_ASongDeletedBetweenTheTwoReadsIsLeftOut(t *testing.T) {
	userID := ids.NewUserId(ids.Real())
	kept, deleted := ids.NewTrackId(), ids.NewTrackId()
	names := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{ID: kept, UserId: userID, Title: "First Light", Artist: "Ada Artist"}})
	running, err := jobs.NewRunningDownloads(runningJobs{found: []core.RunningJob{{TrackID: deleted}, {TrackID: kept}}}, names, noStages{})
	if err != nil {
		t.Fatalf("NewRunningDownloads: %v", err)
	}

	got, err := running.List(t.Context(), userID)

	want := core.RunningDownload{TrackID: kept, TrackName: core.TrackName{Title: "First Light", Artist: "Ada Artist"}}
	if err != nil || len(got.Items) != 1 || got.Items[0] != want {
		t.Errorf("List = %+v, %v, want only %+v", got, err, want)
	}
}

func TestRunningDownloads_AStoreThatIsDownIsAnErrorAndNotAnEmptyList(t *testing.T) {
	down := errors.New("down")
	one := []core.RunningJob{{TrackID: ids.NewTrackId()}}
	for name, tt := range map[string]struct {
		jobs  runningJobs
		names namesDown
	}{
		"jobs":  {jobs: runningJobs{err: down}},
		"names": {jobs: runningJobs{found: one}, names: namesDown{err: down}},
	} {
		t.Run(name, func(t *testing.T) {
			running, err := jobs.NewRunningDownloads(tt.jobs, tt.names, noStages{})
			if err != nil {
				t.Fatalf("NewRunningDownloads: %v", err)
			}

			if got, err := running.List(t.Context(), ids.NewUserId(ids.Real())); !errors.Is(err, down) {
				t.Errorf("List = %+v, %v, want the error of the store", got, err)
			}
		})
	}
}

func TestNewRunningDownloads_RefusesAMissingCollaborator(t *testing.T) {
	running, err := jobs.NewRunningDownloads(nil, nil, nil)

	if running != nil || !errors.Is(err, pipeline.ErrMissingCollaborator) {
		t.Errorf("NewRunningDownloads = %v, %v, want ErrMissingCollaborator", running, err)
	}
}
