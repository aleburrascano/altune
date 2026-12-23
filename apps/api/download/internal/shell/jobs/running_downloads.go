package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"context"
	"errors"
)

type stageReader interface {
	StageOf(trackID ids.TrackId, claimNumber core.ClaimNumber) string
}

type RunningDownloads struct {
	jobs   ports.RunningJobFinder
	names  ports.TrackNames
	stages stageReader
}

func NewRunningDownloads(jobs ports.RunningJobFinder, names ports.TrackNames, stages stageReader) (*RunningDownloads, error) {
	const owner = "NewRunningDownloads"
	err := errors.Join(
		pipeline.MissingPort(owner, "jobs", jobs),
		pipeline.MissingPort(owner, "names", names),
		pipeline.MissingPort(owner, "stages", stages),
	)
	if err != nil {
		return nil, err
	}
	return &RunningDownloads{jobs: jobs, names: names, stages: stages}, nil
}

func (r *RunningDownloads) List(context.Context, ids.UserId) (core.RunningDownloads, error) {
	return core.RunningDownloads{}, nil
}
