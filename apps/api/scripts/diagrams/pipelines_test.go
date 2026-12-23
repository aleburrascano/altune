package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const shellTestReachingOnlyTheConstructor = `package shell_test

import (
	"testing"

	"altune/api/alpha/internal/shell"
)

func TestNew_BuildsTheChain(t *testing.T) {
	_ = shell.New(nil)
}
`

func TestRun_NamesATestThatReachesAStepOnlyThroughTheCodeThatBuildsTheChain(t *testing.T) {
	dir := writeExampleTree(t)
	if err := os.WriteFile(filepath.Join(dir, "alpha", "internal", "shell", "shell_test.go"), []byte(shellTestReachingOnlyTheConstructor), 0o600); err != nil {
		t.Fatal(err)
	}

	code, output := runIn(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, output:\n%s", code, output)
	}
	diagram := readFile(t, filepath.Join(dir, "alpha", "diagrams.md"))
	for _, row := range []string{
		"| ask | string | core.Word | TestClient_LooksUpAWord, TestNew_BuildsTheChain |",
		"| shout | core.Word | core.Word | TestNew_BuildsTheChain, TestShout_UpperCasesTheWord |",
	} {
		if !strings.Contains(diagram, row) {
			t.Errorf("alpha/diagrams.md lacks the row %q; got:\n%s", row, diagram)
		}
	}
}
