package nearmiss

import (
	"altune/api/shared/childprocess"
	"context"
	"testing"
	"time"
)

func Version(ctx context.Context) (string, error) {
	out, _, err := childprocess.RunWithTimeout(ctx, time.Second, "git", "version")
	return out, err
}

func Root(t *testing.T) (string, error) {
	out, _, err := childprocess.RunWithTimeout(t.Context(), time.Second, "git", "rev-parse", "--show-toplevel")
	return out, err
}

func Bounded(t *testing.T) (string, error) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	out, _, err := childprocess.Run(ctx, "git", "version")
	return out, err
}
