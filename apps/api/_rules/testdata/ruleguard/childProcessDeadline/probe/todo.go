package probe

import (
	"context"
	"os/exec"
)

func Status() ([]byte, error) {
	return exec.CommandContext(context.TODO(), "git", "status").Output()
}
