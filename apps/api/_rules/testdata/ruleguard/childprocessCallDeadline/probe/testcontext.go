package probe

import (
	"altune/api/shared/childprocess"
	"testing"
)

func Root(t *testing.T) (string, error) {
	out, _, err := childprocess.Run(t.Context(), "git", "rev-parse", "--show-toplevel")
	return out, err
}
