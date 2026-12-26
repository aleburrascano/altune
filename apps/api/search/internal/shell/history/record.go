package history

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"time"
)

type Recorder struct {
	repo   ports.HistoryWriter
	now    clock.Func
	source ids.Source
}

func NewRecorder(repo ports.HistoryWriter, now clock.Func, source ids.Source) (*Recorder, error) {
	return &Recorder{repo: repo, now: now, source: source}, nil
}

func MustNewRecorder(repo ports.HistoryWriter, now clock.Func, source ids.Source) *Recorder {
	s, err := NewRecorder(repo, now, source)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *Recorder) Record(context.Context, ids.UserId, string, string, time.Time) {}

func (s *Recorder) RecordSubmitted(context.Context, ids.UserId, string) error {
	return nil
}
