package probe

import (
	"context"
	"os/exec"
)

func Version() ([]byte, error) {
	return exec.CommandContext(context.Background(), "git", "version").Output()
}
