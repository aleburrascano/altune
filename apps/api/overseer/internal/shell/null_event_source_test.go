package shell_test

import (
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/shell"
	"errors"
	"testing"
)

func TestNullEventSourceReportsBucketError(t *testing.T) {
	down := errors.New("bucket down")
	n := shell.NewNullEventSource(down)
	if n.Status() != core.StatusDown {
		t.Fatalf("status = %v, want down", n.Status())
	}
	if !errors.Is(n.LastError(), down) {
		t.Fatalf("LastError() = %v, want wrapping %v", n.LastError(), down)
	}
}
