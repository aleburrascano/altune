package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"context"
	"time"
)

type schedulerJobReporter struct {
	log     *jobLog
	events  events.Publisher
	trackID ids.TrackId
	userId  ids.UserId
}

func (r schedulerJobReporter) Meta(title, artist, album string) {
	r.log.update(r.trackID, func(j *core.JobRecord) { j.Title, j.Artist, j.Album = title, artist, album })
}

func (r schedulerJobReporter) Stage(ctx context.Context, name string) {
	var title, artist string
	r.log.update(r.trackID, func(j *core.JobRecord) {
		j.Stage = name
		title, artist = j.Title, j.Artist
	})
	r.events.Publish(ctx, r.userId, events.TrackAcquisitionProgress{
		TrackID: r.trackID.String(),
		Stage:   events.AcquisitionStage(name),
		Title:   title,
		Artist:  artist,
	})
}

func (r schedulerJobReporter) Provenance(value string) {
	r.log.update(r.trackID, func(j *core.JobRecord) { j.Provenance = value })
}

func (r schedulerJobReporter) Source(url string) {
	r.log.update(r.trackID, func(j *core.JobRecord) { j.ResolvedSource = url })
}

func (r schedulerJobReporter) Timing(stage string, d time.Duration) {
	r.log.update(r.trackID, func(j *core.JobRecord) {
		if j.StageMs == nil {
			j.StageMs = map[string]int64{}
		}
		j.StageMs[stage] += d.Milliseconds()
	})
}

func (r schedulerJobReporter) Fetched(format core.SourceFormat) {
	r.log.update(r.trackID, func(j *core.JobRecord) { j.Source = format })
}

func (r schedulerJobReporter) Stored(file core.StoredFile) {
	r.log.update(r.trackID, func(j *core.JobRecord) { j.Stored = file })
}

func (r schedulerJobReporter) Decided(confidence float64, sourceKey string, target, measured float64) {
	r.log.update(r.trackID, func(j *core.JobRecord) {
		j.Confidence, j.SourceKey, j.TargetSeconds, j.MeasuredSeconds = confidence, sourceKey, target, measured
	})
}
