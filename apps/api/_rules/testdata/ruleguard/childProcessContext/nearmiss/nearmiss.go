package nearmiss

import (
	"context"
	"os/exec"
)

func Version(ctx context.Context) ([]byte, error) {
	return exec.CommandContext(ctx, "git", "version").Output()
}
