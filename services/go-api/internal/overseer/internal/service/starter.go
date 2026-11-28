package service

import (
	"altune/go-api/internal/shared/background"
	"context"
	"errors"
	"sync"
)

type starter struct {
	once sync.Once
	jobs background.Tracker
}

func (s *starter) start(ctx context.Context, event string, fn func()) {
	s.once.Do(func() {
		s.jobs.Track(func() { _ = background.SafeRun(ctx, event, fn) })
	})
}

func (s *starter) wait() { s.jobs.Wait() }

func panicValue(err error) any {
	var pe *background.PanicError
	if errors.As(err, &pe) {
		return pe.Value
	}
	return nil
}
