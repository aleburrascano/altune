package domain

import "time"

type StageName string

const (
	StageQueue       StageName = "download.queue"
	StageSearch      StageName = "search"
	StageSelect      StageName = "select"
	StageDownload    StageName = "download"
	StageIdentity    StageName = "identity"
	StageTag         StageName = "tag"
	StageStore       StageName = "store"
	StageUpdateTrack StageName = "update_track"
)

type AcquisitionFacts struct {
	CompletedAt     time.Time
	ElapsedMs       int64
	StageMs         map[StageName]int64
	SourceCodec     string
	SourceKbps      int
	TargetSeconds   float64
	MeasuredSeconds float64
	StoredBytes     int64
}

func (f AcquisitionFacts) Stage(name StageName) (int64, bool) {
	ms, ok := f.StageMs[name]
	return ms, ok
}
