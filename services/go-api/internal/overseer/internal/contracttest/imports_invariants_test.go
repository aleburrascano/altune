package contracttest_test

import (
	"altune/go-api/internal/shared/childprocess"
	"strings"
	"testing"
)

func deps(t *testing.T, pkg string) []string {
	t.Helper()
	out, _, err := childprocess.Run(t.Context(), "go", "list", "-deps", pkg)
	if err != nil {
		t.Fatalf("go list -deps %s: %v", pkg, err)
	}
	return strings.Fields(out)
}
