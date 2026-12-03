package timingtest

import (
	"altune/go-api/internal/shared/parallel"
	"context"
	"testing"
)

const unlimited = -1

type Group struct {
	t testing.TB
	g *parallel.Limited
}

func NewGroup(t testing.TB) *Group {
	return &Group{t: t, g: parallel.New("test goroutine", unlimited)}
}

func (g *Group) Go(ctx context.Context, fn func()) {
	g.g.Go(ctx, fn)
}

func (g *Group) Wait() {
	g.t.Helper()
	if err := g.g.Wait(); err != nil {
		g.t.Errorf("a goroutine of the test panicked: %v", err)
	}
}
