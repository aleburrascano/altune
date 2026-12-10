package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func lint(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestMethodInTheFileOfItsTypePasses(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "store.go", "package p\n\ntype Store struct{}\n\nfunc (s Store) Get() {}\n\nfunc (s *Store) Put() {}\n")

	code, out, _ := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
	if !strings.Contains(out, "file layout violations: 0") {
		t.Fatalf("output missing the zero count:\n%s", out)
	}
}

func TestMethodAwayFromItsTypeFailsForEveryReceiverShape(t *testing.T) {
	cases := map[string]struct{ typeDecl, recv string }{
		"value receiver":       {"type Store struct{}", "(s Store)"},
		"pointer receiver":     {"type Store struct{}", "(s *Store)"},
		"parenthesised":        {"type Store struct{}", "(s (*Store))"},
		"generic value":        {"type Store[K comparable] struct{}", "(s Store[K])"},
		"generic pointer":      {"type Store[K comparable] struct{}", "(s *Store[K])"},
		"two type parameters":  {"type Store[K comparable, V any] struct{}", "(s *Store[K, V])"},
		"unnamed receiver":     {"type Store struct{}", "(*Store)"},
		"type in a type group": {"type (\n\tother int\n\tStore struct{}\n)", "(s *Store)"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "store.go", "package p\n\n"+tc.typeDecl+"\n")
			writeFile(t, dir, "extra.go", "package p\n\nfunc "+tc.recv+" Get() {}\n")

			code, out, _ := lint(t, dir)

			if code != 1 {
				t.Fatalf("exit = %d, want 1; output:\n%s", code, out)
			}
			if !strings.Contains(out, filepath.Join(dir, "extra.go")+":3:") {
				t.Fatalf("output does not name the file and line:\n%s", out)
			}
			if !strings.Contains(out, "move it to store.go") || !strings.Contains(out, "file layout rule 1") || !strings.Contains(out, "File layout in apps/api/README.md") {
				t.Fatalf("output does not name the rule, the fix and the README section:\n%s", out)
			}
			if !strings.Contains(out, "file layout violations: 1") {
				t.Fatalf("output missing the count:\n%s", out)
			}
		})
	}
}

func TestMethodsOfOtherPackagesFunctionsAndTestFilesAreNotFlagged(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "store.go", "package p\n\ntype Store struct{}\n")
	writeFile(t, dir, "plain.go", "package p\n\nfunc Free() {}\n\ntype Local struct{}\n\nfunc (l Local) Do() {}\n")
	writeFile(t, dir, "store_test.go", "package p\n\nfunc (s Store) FromATest() {}\n")
	writeFile(t, dir, "fake_test.go", "package p\n\ntype fake struct{}\n\nfunc (f fake) Do() {}\n")

	code, out, _ := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestTypeDeclaredInBuildTaggedSiblingFilesAcceptsMethodsInEither(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "lock_linux.go", "//go:build linux\n\npackage p\n\ntype lock struct{}\n\nfunc (l lock) Take() {}\n")
	writeFile(t, dir, "lock_other.go", "//go:build !linux\n\npackage p\n\ntype lock struct{}\n\nfunc (l lock) Take() {}\n")

	code, out, _ := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestSameTypeNameInAnotherFolderIsNotTheReceiverType(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/store.go", "package a\n\ntype Store struct{}\n")
	writeFile(t, root, "b/other.go", "package b\n\ntype Store struct{}\n\nfunc (s Store) Get() {}\n")

	code, out, _ := lint(t, root)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestTwoFilesSharingAPrefixPassAndThreeFail(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "step_a.go", "package p\n")
	writeFile(t, dir, "step_b.go", "package p\n")
	if code, out, _ := lint(t, dir); code != 0 {
		t.Fatalf("two files: exit = %d, want 0; output:\n%s", code, out)
	}

	writeFile(t, dir, "step_c.go", "package p\n")
	code, out, _ := lint(t, dir)

	if code != 1 {
		t.Fatalf("three files: exit = %d, want 1; output:\n%s", code, out)
	}
	for _, want := range []string{"file layout rule 3", "3 files share the prefix \"step\"", "step_a.go, step_b.go, step_c.go", "File layout in apps/api/README.md", "file layout violations: 1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestPrefixIsTheTextBeforeTheFirstUnderscoreAndTheBareNameCounts(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "step.go", "package p\n")
	writeFile(t, dir, "step_a.go", "package p\n")
	writeFile(t, dir, "step_a_b.go", "package p\n")
	writeFile(t, dir, "stepper.go", "package p\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "3 files share the prefix \"step\" (step.go, step_a.go, step_a_b.go)") {
		t.Fatalf("exit = %d, want 1 naming step.go, step_a.go and step_a_b.go; output:\n%s", code, out)
	}
}

func TestPrefixEqualToTheFolderNameAsksToDropTheStutter(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"deezer_a.go", "deezer_b.go", "deezer_c.go"} {
		writeFile(t, root, "deezer/"+name, "package deezer\n")
	}

	code, out, _ := lint(t, root)

	if code != 1 || !strings.Contains(out, "drop the repeated folder name") {
		t.Fatalf("exit = %d, want 1 with the stutter advice; output:\n%s", code, out)
	}
}

func TestTestFilesDoNotCountTowardAPrefixGroup(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "step_a.go", "package p\n")
	writeFile(t, dir, "step_b.go", "package p\n")
	writeFile(t, dir, "step_a_test.go", "package p\n")
	writeFile(t, dir, "step_b_test.go", "package p\n")

	code, out, _ := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestPrefixGroupsAreCountedPerFolder(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/step_1.go", "package a\n")
	writeFile(t, root, "a/step_2.go", "package a\n")
	writeFile(t, root, "b/step_3.go", "package b\n")

	code, out, _ := lint(t, root)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestVendorTestdataAndDotFoldersAreNotGoPackagesOfTheTree(t *testing.T) {
	root := t.TempDir()
	for _, folder := range []string{"vendor", "testdata", ".hidden", "node_modules"} {
		for _, name := range []string{"a_1.go", "a_2.go", "a_3.go"} {
			writeFile(t, root, folder+"/"+name, "package x\n")
		}
	}

	code, out, _ := lint(t, root)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestBadUsageAndUnparsableFilesExitTwo(t *testing.T) {
	if code, _, stderr := lint(t); code != 2 || !strings.Contains(stderr, "usage:") {
		t.Fatalf("no dir: exit = %d, stderr = %q", code, stderr)
	}
	if code, _, stderr := lint(t, "--nope"); code != 2 || !strings.Contains(stderr, "usage:") {
		t.Fatalf("flag: exit = %d, stderr = %q", code, stderr)
	}
	if code, _, stderr := lint(t, filepath.Join(t.TempDir(), "missing")); code != 2 || !strings.Contains(stderr, "lintlayout:") {
		t.Fatalf("missing dir: exit = %d, stderr = %q", code, stderr)
	}
	dir := t.TempDir()
	writeFile(t, dir, "broken.go", "package p\n\nfunc (\n")
	if code, _, stderr := lint(t, dir); code != 2 || !strings.Contains(stderr, "broken.go") {
		t.Fatalf("unparsable: exit = %d, stderr = %q", code, stderr)
	}
}
