package dbtest_test

import (
	"altune/go-api/internal/shared/dbtest"
	"os"
	"strings"
	"testing"
)

func TestGetenv_ReadsWhatTheTestSet(t *testing.T) {
	t.Setenv("DBTEST_GETENV_PROBE", "set-by-the-test")

	if got := dbtest.Getenv("DBTEST_GETENV_PROBE"); got != "set-by-the-test" {
		t.Errorf("Getenv = %q, want the value the test set", got)
	}
	if got := dbtest.Getenv("DBTEST_GETENV_NEVER_SET"); got != "" {
		t.Errorf("Getenv of an unset name = %q, want empty", got)
	}
}

func TestPrependPath_PutsTheDirectoryFirstAndKeepsTheRest(t *testing.T) {
	t.Setenv("PATH", "/usr/bin")

	dbtest.PrependPath(t, "/fake/bin")

	want := "/fake/bin" + string(os.PathListSeparator) + "/usr/bin"
	if got := dbtest.Getenv("PATH"); got != want {
		t.Errorf("PATH = %q, want %q", got, want)
	}
	if !strings.HasPrefix(dbtest.Getenv("PATH"), "/fake/bin") {
		t.Error("the directory is not searched first")
	}
}
