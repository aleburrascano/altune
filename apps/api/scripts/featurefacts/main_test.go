package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goAPIDir = "../.."

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func writeTree(t *testing.T, files map[string]string) []source {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, files)
	sources, err := load(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return sources
}

func TestRun_PrintsOneDocumentForTheRealTree(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(t.Context(), []string{goAPIDir}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("exit = %d, stderr:\n%s", code, stderr.String())
	}
	var got facts
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("the output is not one JSON document: %v", err)
	}
	for name, count := range map[string]int{
		"tables": len(got.Tables), "jobs": len(got.Jobs), "outbound": len(got.Outbound),
		"caches": len(got.Caches), "config": len(got.Config), "sse": len(got.SSE),
	} {
		if count == 0 {
			t.Errorf("%s is empty, so a scanner has stopped finding anything", name)
		}
	}
}

func TestRun_RefusesAFlagAndTooManyArguments(t *testing.T) {
	for _, args := range [][]string{{"--all"}, {"a", "b"}} {
		var stdout, stderr bytes.Buffer

		code := run(t.Context(), args, &stdout, &stderr)

		if code != 2 || !strings.Contains(stderr.String(), "usage:") {
			t.Errorf("args %v: exit = %d, stderr = %q, want 2 and the usage", args, code, stderr.String())
		}
	}
}

func TestRun_FailsOnADirectoryThatIsNotTheAPI(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(t.Context(), []string{t.TempDir()}, &stdout, &stderr)

	if code != 2 || stdout.Len() != 0 {
		t.Errorf("exit = %d, stdout = %q, want 2 and no document", code, stdout.String())
	}
}
