package downloadtest

import (
	"context"
	"time"
)

func FixedNow() time.Time { return time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC) }

func InstantSleep(ctx context.Context, _ time.Duration) error { return ctx.Err() }
