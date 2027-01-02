package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeRun(t *testing.T, dir string, wrote int) {
	t.Helper()
	exit, output := runIn(t, dir)
	if want := fmt.Sprintf("wrote %d diagrams", wrote); exit != 0 || !strings.Contains(output, want) {
		t.Fatalf("exit = %d, output:\n%s\nwant 0, saying %q", exit, output, want)
	}
}

func hasDiagram(dir, module string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(module), "diagrams.md"))
	return err == nil
}

func TestRun_WritesADiagramForAModuleUnderPlatform(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"platform/gamma/gamma.go": "package gamma\n"})

	writeRun(t, dir, 4)

	if !hasDiagram(dir, "platform/gamma") {
		t.Error("platform/gamma got no diagrams.md")
	}
}

func TestRun_DrawsNoDiagramForAFolderWithoutADoorFile(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"delta/other.go": "package delta\n"})

	writeRun(t, dir, 3)

	if hasDiagram(dir, "delta") {
		t.Error("delta got a diagram, but it has no door file delta.go")
	}
}

func TestRun_DrawsNoDiagramForARootToolingFolderEvenWithADoorFile(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"cmd/cmd.go": "package cmd\n"})

	writeRun(t, dir, 3)

	if hasDiagram(dir, "cmd") {
		t.Error("cmd got a diagram, but cmd is not a module")
	}
}

func removeFile(name string) func(*testing.T, string) {
	return func(t *testing.T, dir string) {
		t.Helper()
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func addFiles(files map[string]string) func(*testing.T, string) {
	return func(t *testing.T, dir string) {
		t.Helper()
		writeFiles(t, dir, files)
	}
}

func TestRun_StopsWithExit2OnCodeItCannotRead(t *testing.T) {
	cases := []struct {
		name   string
		change func(*testing.T, string)
		says   string
	}{
		{name: "a folder with no go.mod", change: removeFile("go.mod"), says: "go.mod"},
		{name: "a go.mod that names no module", change: addFiles(map[string]string{"go.mod": "go 1.22\n"}), says: "go.mod"},
		{name: "a package that does not compile", change: addFiles(map[string]string{"alpha/internal/core/broken.go": "package core\n\nfunc Broken() int { return \"x\" }\n"}), says: "altune/api/alpha/internal/core"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			tc.change(t, dir)

			exit, output := runIn(t, dir)

			if exit != 2 || !strings.Contains(output, tc.says) {
				t.Errorf("exit = %d, output:\n%s\nwant 2, naming %q", exit, output, tc.says)
			}
			if _, err := os.Stat(filepath.Join(dir, "alpha", "diagrams.md")); err == nil {
				t.Error("it wrote alpha/diagrams.md from code it could not read")
			}
		})
	}
}

func TestRun_ReadsTheModulePathOfAGoModWrittenAnyWayGoAllows(t *testing.T) {
	cases := []struct {
		name  string
		goMod string
	}{
		{name: "a comment after the path", goMod: "module altune/api // the api\n\ngo 1.22\n"},
		{name: "a quoted path", goMod: "module \"altune/api\"\n\ngo 1.22\n"},
		{name: "a comment line before the module line", goMod: "// module other/api\nmodule altune/api\n\ngo 1.22\n"},
		{name: "the block form", goMod: "module (\n\taltune/api\n)\n\ngo 1.22\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			writeFiles(t, dir, map[string]string{"go.mod": tc.goMod})

			if got := drawnAlpha(t, dir); got != alphaDiagrams {
				t.Errorf("alpha/diagrams.md differs from the one drawn with a plain go.mod, first at %s", firstDifference(got, alphaDiagrams))
			}
		})
	}
}

func firstDifference(got, want string) string {
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range max(len(gotLines), len(wantLines)) {
		var g, w string
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			return fmt.Sprintf("line %d: got %q, want %q", i+1, g, w)
		}
	}
	return "no line"
}

func TestRun_NamesTheGoModItCannotRead(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"go.mod": "go 1.22\n"})

	exit, output := runIn(t, dir)

	if exit != 2 || !strings.Contains(output, dir) || !strings.Contains(output, "go.mod") {
		t.Errorf("exit = %d, output:\n%s\nwant 2, naming the go.mod of %s", exit, output, dir)
	}
}

const testsOnlyFolder = `package checks_test

import (
	"context"
	"testing"

	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/shell"
)

type words struct{}

func (words) Lookup(_ context.Context, text string) (core.Word, error) { return core.Word(text), nil }

func TestChecks_RunTheChain(t *testing.T) {
	if _, err := shell.New(words{}).Run(t.Context(), "hi"); err != nil {
		t.Fatal(err)
	}
}
`

func TestRun_NamesATestInAFolderThatHoldsOnlyTests(t *testing.T) {
	dir := writeTreeWithShellTests(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/checks/checks_test.go": testsOnlyFolder})

	diagram := drawnAlpha(t, dir)

	if tests := testsCell(t, diagram, "ask"); !slices.Contains(tests, "TestChecks_RunTheChain") {
		t.Errorf("the ask step names %v, want TestChecks_RunTheChain among them; got:\n%s", tests, diagram)
	}
}
