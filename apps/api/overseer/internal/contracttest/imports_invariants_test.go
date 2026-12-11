package contracttest_test

import (
	"altune/api/shared/childprocess"
	"strings"
	"testing"
	"time"
)

func deps(t *testing.T, pkg string) []string {
	t.Helper()
	out, _, err := childprocess.RunWithTimeout(t.Context(), 2*time.Minute, "go", "list", "-deps", pkg)
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}
	return strings.Fields(out)
}
