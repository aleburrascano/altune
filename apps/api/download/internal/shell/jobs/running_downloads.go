package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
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

func (r *RunningDownloads) List(ctx context.Context, userID ids.UserId) (core.RunningDownloads, error) {
	found, _, err := r.jobs.FindRunning(ctx, userID, core.RunningDownloadsLimit+1)
	if err != nil {
		return core.RunningDownloads{}, fmt.Errorf("find the running jobs: %w", err)
	}
	listed := found[:min(len(found), core.RunningDownloadsLimit)]
	trackIDs := make([]ids.TrackId, len(listed))
	for i, job := range listed {
		trackIDs[i] = job.TrackID
	}
	names, err := r.names.NamesOf(ctx, userID, trackIDs)
	if err != nil {
		return core.RunningDownloads{}, fmt.Errorf("read the names of the running songs: %w", err)
	}
	running := core.RunningDownloads{HasMore: len(found) > len(listed)}
	for _, job := range listed {
		if name, known := names[job.TrackID]; known {
			running.Items = append(running.Items, core.RunningDownload{
				TrackID: job.TrackID, TrackName: name, Stage: r.stages.StageOf(job.TrackID, job.ClaimNumber),
			})
		}
	}
	return running, nil
}
