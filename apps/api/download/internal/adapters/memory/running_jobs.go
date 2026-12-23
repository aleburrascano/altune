package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
)

type RunningJobs struct{ queues func() []*Queue }

var _ ports.RunningJobFinder = (*RunningJobs)(nil)

func NewRunningJobs(queues func() []*Queue) *RunningJobs { return &RunningJobs{queues: queues} }

func (r *RunningJobs) FindRunning(context.Context, ids.UserId, int) ([]core.RunningJob, error) {
	return nil, nil
}
