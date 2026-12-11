package probe

import (
	"os/exec"
	"testing"
)

func Root(t *testing.T) ([]byte, error) {
	return exec.CommandContext(t.Context(), "git", "rev-parse", "--show-toplevel").Output()
}
