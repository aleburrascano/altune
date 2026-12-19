package downloadtest

import (
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service/pipeline"
	"altune/api/shared/clock"
)

type DownloadQueue = ports.DownloadQueue

func NewPostgresJobQueue(db ports.Database, requeuer ports.QueueTracks) DownloadQueue {
	return db.JobQueue(requeuer)(nil, clock.Now)
}

func MustNewPostgresInPlaceRecorder(db ports.Database, verdicts ports.InPlaceVerdicts) ports.InPlaceStore {
	recorder, err := pipeline.NewInPlaceRecorder(verdicts, db.Upgrades())
	if err != nil {
		panic(err)
	}
	return recorder
}
