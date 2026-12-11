package nearmiss

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func Version(ctx context.Context) ([]byte, error) {
	bounded, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return exec.CommandContext(bounded, "git", "version").Output()
}

func Root(t *testing.T) ([]byte, error) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
}
