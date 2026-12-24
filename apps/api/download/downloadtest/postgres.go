package downloadtest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
)

type DownloadQueue = ports.DownloadQueue

const ReleaseUnjudged = core.ReleaseUnjudged

func NewPostgresJobQueue(db ports.Database, requeuer ports.RequeueRules) DownloadQueue {
	return db.JobQueue(requeuer)(nil, clock.Now)
}

func MustNewPostgresInPlaceRecorder(db ports.Database, verdicts ports.InPlaceVerdicts) ports.InPlaceStore {
	recorder, err := pipeline.NewInPlaceRecorder(verdicts, db.AcquisitionEvidence(), db.Upgrades())
	if err != nil {
		panic(err)
	}
	return recorder
}
