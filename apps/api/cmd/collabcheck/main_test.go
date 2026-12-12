package main_test

import (
	"altune/api/shared/childprocess"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const toolTimeout = 3 * time.Minute

const violation = `package fixture

type Store interface{ Get() string }

type Service struct{ store Store }

func New(store Store) *Service { return &Service{store: store} }

func (s *Service) Run() bool { return s.store == nil }
`

func fixtureModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{"go.mod": "module fixture\n\ngo 1.22\n", "fixture.go": violation}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func buildTool(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "collabcheck")
	if _, stderr, err := childprocess.RunWithTimeout(t.Context(), toolTimeout, "go", "build", "-o", bin, "."); err != nil {
		t.Fatalf("build the tool: %v\n%s", err, stderr)
	}
	return bin
}

func TestTool_ReportsThroughGoVetOneExportDataPackageAtATime(t *testing.T) {
	bin := buildTool(t)
	dir := fixtureModule(t)

	_, stderr, err := childprocess.RunWithTimeout(t.Context(), toolTimeout, "go", "-C", dir, "vet", "-vettool="+bin, "./...")

	if err == nil || !strings.Contains(stderr, "nil check on collaborator field store") {
		t.Errorf("err = %v, stderr = %q, want the nil check reported", err, stderr)
	}
}

func TestTool_RefusesAPackagePatternBecauseTheFrameworkLoaderTypeChecksInParallel(t *testing.T) {
	bin := buildTool(t)

	_, stderr, err := childprocess.RunWithTimeout(t.Context(), toolTimeout, bin, "./testdata/violation")

	if err == nil || strings.Contains(stderr, "nil check on collaborator field") {
		t.Errorf("err = %v, stderr = %q, want the direct run refused, not analysed", err, stderr)
	}
}
