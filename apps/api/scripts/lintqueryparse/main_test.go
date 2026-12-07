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

func lint(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String()
}

func parseBody(call string) string {
	return "package handler\n\nimport \"strconv\"\n\nfunc f(raw string) { _, _ = " + call + " }\n"
}

func TestAHandlerNumberParseIsFlaggedWithFileAndLine(t *testing.T) {
	for _, call := range []string{"strconv.Atoi(raw)", "strconv.ParseInt(raw, 10, 64)", "strconv.ParseUint(raw, 10, 64)", "strconv.ParseFloat(raw, 64)"} {
		t.Run(call, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "mod/internal/adapters/handler/a.go", parseBody(call))

			code, out := lint(t, dir)

			if code != 1 {
				t.Fatalf("exit = %d, want 1; output:\n%s", code, out)
			}
			if !strings.Contains(out, "a.go:5:") || !strings.Contains(out, "handler packages: 1") {
				t.Fatalf("output does not name the line and count:\n%s", out)
			}
		})
	}
}

func TestAnAliasedStrconvImportIsStillFlagged(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "handler/a.go", "package handler\n\nimport sc \"strconv\"\n\nfunc f(raw string) { _, _ = sc.Atoi(raw) }\n")

	code, out := lint(t, dir)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, out)
	}
}

func TestNearMissesPass(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "handler/a.go", "package handler\n\nimport \"strconv\"\n\nfunc f(n int) string { return strconv.Itoa(n) + strconv.FormatInt(1, 10) }\n")
	writeFile(t, dir, "handler/a_test.go", parseBody("strconv.Atoi(raw)"))
	writeFile(t, dir, "service/a.go", parseBody("strconv.Atoi(raw)"))
	writeFile(t, dir, "handler/b.go", "package handler\n\ntype fake struct{}\n\nfunc (fake) Atoi(string) int { return 0 }\n\nfunc f(strconv fake) int { return strconv.Atoi(\"1\") }\n")

	code, out := lint(t, dir)

	if code != 0 || !strings.Contains(out, "handler packages: 0") {
		t.Fatalf("exit = %d, want 0 for a formatter, a test file, a service and a lookalike; output:\n%s", code, out)
	}
}

func TestNoArgumentIsAUsageError(t *testing.T) {
	if code, _ := lint(t); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
