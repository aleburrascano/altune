package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/clock"
	"context"
	"fmt"
	"sync"
	"time"
)

const maxClientSLISpan = 23 * time.Hour

type clientSLIReader interface {
	AdminClientSLI(ctx context.Context, since, until time.Time) (domain.ClientSLICounts, error)
}

type clientSLIs struct {
	reader clientSLIReader
	play   *domain.SLOWindow
	signIn *domain.SLOWindow

	mu     sync.Mutex
	cursor time.Time
}

func newClientSLIs(reader clientSLIReader) *clientSLIs {
	if reader == nil {
		panic("service.newClientSLIs: a reader is required")
	}
	return &clientSLIs{
		reader: reader,
		play:   domain.NewSLOWindow(domain.PlayStartsSLO),
		signIn: domain.NewSLOWindow(domain.SignInSucceedsSLO),
	}
}

func (c *clientSLIs) collect(ctx context.Context, now clock.Func) error {
	until := now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cursor.IsZero() {
		c.cursor = until
		return nil
	}
	since := c.cursor
	if until.Sub(since) > maxClientSLISpan {
		since = until.Add(-maxClientSLISpan)
	}
	counts, err := c.reader.AdminClientSLI(ctx, since, until)
	if err != nil {
		return fmt.Errorf("service collect client sli: %w", err)
	}
	c.cursor = until
	good, total := counts.Play()
	c.play.Record(until, good, total)
	good, total = counts.SignIn()
	c.signIn.Record(until, good, total)
	return nil
}

func (c *clientSLIs) statuses(now time.Time) []domain.SLOStatus {
	return []domain.SLOStatus{c.play.Status(now), c.signIn.Status(now)}
}
