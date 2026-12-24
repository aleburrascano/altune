package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"cmp"
	"context"
	"slices"
	"time"
)

type RunningJobs struct{ queues func() []*Queue }

var (
	_ ports.RunningJobFinder = (*RunningJobs)(nil)
	_ ports.AttemptFinder    = (*RunningJobs)(nil)
)

func NewRunningJobs(queues func() []*Queue) *RunningJobs { return &RunningJobs{queues: queues} }

type runningJob struct {
	core.RunningJob
	leased      bool
	availableAt time.Time
}

func (r *RunningJobs) FindRunning(_ context.Context, userID ids.UserId, limit int) (found []core.RunningJob, total int, err error) {
	var running []runningJob
	for _, queue := range r.queues() {
		running = append(running, queue.runningOf(userID)...)
	}
	slices.SortFunc(running, func(a, b runningJob) int {
		return cmp.Or(
			cmp.Compare(a.turn(), b.turn()),
			a.availableAt.Compare(b.availableAt),
			cmp.Compare(a.TrackID.UUID().String(), b.TrackID.UUID().String()),
		)
	})
	for _, job := range running[:min(limit, len(running))] {
		found = append(found, job.RunningJob)
	}
	return found, len(running), nil
}

func (r *RunningJobs) AttemptOf(_ context.Context, trackID ids.TrackId) (core.Attempt, error) {
	for _, queue := range r.queues() {
		if attempt, ok := queue.attemptOf(trackID); ok {
			return attempt, nil
		}
	}
	return core.Attempt{}, nil
}

func (j runningJob) turn() int {
	if j.leased {
		return 0
	}
	return 1
}
