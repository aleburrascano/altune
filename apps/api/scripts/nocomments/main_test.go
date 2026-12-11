package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const childProcessBudget = 30 * time.Second

func childContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), childProcessBudget)
	t.Cleanup(cancel)
	return ctx
}

func TestRunCheckExitsOneAndNamesFileLine(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "hi.sh", "#!/bin/sh\n# hi\necho hi\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, stdout.String())
	}
	wantLine := filepath.Join(dir, "hi.sh") + ":2"
	if !strings.Contains(stdout.String(), wantLine) {
		t.Fatalf("output missing %q:\n%s", wantLine, stdout.String())
	}
}

func TestRunCheckExitsZeroOnShebangOnly(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "clean.sh", "#!/bin/sh\necho hi\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, stdout.String())
	}
}

func TestRunDiffFlagsOnlyLinesAddedSinceBase(t *testing.T) {
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	gitCmd(t, dir, "config", "user.email", "test@example.com")
	gitCmd(t, dir, "config", "user.name", "test")

	writeFile(t, dir, "a.sh", "#!/bin/sh\n# base comment\necho hi\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "base")
	base := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))

	writeFile(t, dir, "a.sh", "#!/bin/sh\n# base comment\necho hi\n# x\necho bye\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "second")

	t.Chdir(dir)

	var stdout strings.Builder
	code := run(t.Context(), []string{"diff", base}, &stdout)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "a.sh:4") {
		t.Fatalf("output missing the added comment a.sh:4:\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), "a.sh:2") {
		t.Fatalf("output flagged the pre-existing base comment a.sh:2:\n%s", stdout.String())
	}
}

func TestRunCheckListsLeftoverAndStripLeavesItByteIdentical(t *testing.T) {
	dir := t.TempDir()
	wfDir := filepath.Join(dir, ".github", "workflows")
	if err := os.MkdirAll(wfDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	body := "# top\nsteps:\n  - run: |\n      echo a # tail\n"
	writeFile(t, wfDir, "ci.yml", body)

	var checkOut strings.Builder
	if code := run(t.Context(), []string{"check", wfDir}, &checkOut); code != 1 {
		t.Fatalf("check exit = %d, want 1:\n%s", code, checkOut.String())
	}
	path := filepath.Join(wfDir, "ci.yml")
	for _, want := range []string{path + ":1", path + ":4"} {
		if !strings.Contains(checkOut.String(), want) {
			t.Errorf("check output missing %q:\n%s", want, checkOut.String())
		}
	}

	var stripOut strings.Builder
	if code := run(t.Context(), []string{"strip", wfDir}, &stripOut); code != 0 {
		t.Fatalf("strip exit = %d:\n%s", code, stripOut.String())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "steps:\n  - run: |\n      echo a # tail\n" {
		t.Errorf("stripped file = %q", got)
	}
	if !strings.Contains(stripOut.String(), "stripped 1 comments in 1 files") {
		t.Errorf("strip counted leftover:\n%s", stripOut.String())
	}
}

func TestRunStripExitsNonZeroNamingPathOnUnsafeYaml(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yml", "a: 1\rb: 2\n")

	var out strings.Builder
	code := run(t.Context(), []string{"strip", dir}, &out)

	if code == 0 || !strings.Contains(out.String(), filepath.Join(dir, "a.yml")+": lone CR") {
		t.Fatalf("exit = %d, output:\n%s", code, out.String())
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(childContext(t), "git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(childContext(t), "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return string(out)
}

func TestStripPreservesWhatTheScriptPrints(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"comment line after a line continuation", "echo a \\\n# x\necho c\n", "a\nc\n"},
		{"indented comment line after a line continuation", "echo a \\\n  # x\necho c\n", "a\nc\n"},
		{"comment line after a CRLF line continuation", "echo a \\\r\n# x\r\necho c\r\n", "a \r\nc\r\n"},
		{"trailing comment on a continued command", "printf '%s\\n' a \\\n  b # x\necho c\n", "a\nb\nc\n"},
		{"comment after a continuation at eof without newline", "echo a \\\n  # x", "a\n"},
		{"comments between case patterns", "set -- a\ncase $1 in\n  # c\n  a) echo A ;; # t\n  # d\n  *) echo B ;;\nesac\n", "A\n"},
		{"trailing comment inside command substitution", "x=$(echo hi # c\n)\necho \"$x\"\n", "hi\n"},
		{"comment line inside command substitution", "x=$(\n# c\necho hi\n)\necho \"$x\"\n", "hi\n"},
		{"comment inside backticks", "echo `echo hi # c`; echo after\n", "hi\nafter\n"},
		{"comment inside process substitution", "cat <(echo hi # c\n)\n", "hi\n"},
		{"trailing comment inside an array", "a=( x # c\n y )\necho \"${a[@]}\"\n", "x y\n"},
		{"comment line inside an array", "a=(\n # c\n x\n)\necho \"${#a[@]}\"\n", "1\n"},
		{"comment inside double brackets", "[[ -n x # c\n ]] && echo y\n", "y\n"},
		{"escaped hash pattern in double brackets", "x='#a'; [[ $x == \\#* ]] && echo m\n", "m\n"},
		{"tab-stripped heredoc with hash lines", "cat <<-EOF\n\t# body\n\tEOF\n", "# body\n"},
		{"quoted heredoc with a comment on its opener", "cat <<'EOF' # c\n# body $x\nEOF\necho z\n", "# body $x\nz\n"},
		{"double-quoted heredoc delimiter", "cat <<\"EOF\"\n# body\nEOF\n", "# body\n"},
		{"piped heredoc with a trailing comment", "cat <<EOF | tr a b # c\n# a\nEOF\n", "# b\n"},
		{"comment inside a substitution in a heredoc", "cat <<EOF\n$(echo hi # c\n)\nEOF\n", "hi\n"},
		{"hash after dollar brace equals and quote edges", "set -- 1 2; x=; echo $# ${#} ${x:-#} y=# '#'# \"$1\"#y \\# $'#' ${x/#a/b}\n", "2 2 # y=# ## 1#y # #\n"},
		{"comment right after a semicolon", "echo a;# x\necho b\n", "a\nb\n"},
		{"comment line at eof without newline", "echo hi\n# end", "hi\n"},
		{"trailing comment at eof without newline", "echo hi # end", "hi\n"},
		{"herestring is not misparsed as a heredoc", "cat <<< \"hi\" # c\necho after\n", "hi\nafter\n"},
		{"ansi-c quoted string with an escaped quote and a hash", "x=$'it\\'s a test # not a comment'\necho \"$x\" # c\n", "it's a test # not a comment\n"},
		{"heredoc delimiter after extra horizontal space", "cat <<   EOF\n# body\nEOF\n", "# body\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { requireStripKeepsOutput(t, tc.src, tc.want) })
	}
}

func requireStripKeepsOutput(t *testing.T, src, want string) {
	t.Helper()
	if got := bashStdout(t, src); got != want {
		t.Fatalf("original script prints %q, want %q", got, want)
	}
	dir := t.TempDir()
	writeFile(t, dir, "s.sh", src)

	var stdout strings.Builder
	if code := run(t.Context(), []string{"strip", dir}, &stdout); code != 0 {
		t.Fatalf("strip(%q) exit = %d, want 0; output:\n%s", src, code, stdout.String())
	}
	stripped, err := os.ReadFile(filepath.Join(dir, "s.sh"))
	if err != nil {
		t.Fatalf("read stripped: %v", err)
	}
	if got := bashStdout(t, string(stripped)); got != want {
		t.Fatalf("strip(%q) = %q, which prints %q, want %q", src, stripped, got, want)
	}
	var check strings.Builder
	if code := run(t.Context(), []string{"check", dir}, &check); code != 0 {
		t.Fatalf("check after strip(%q) exit = %d, want 0; stripped %q; output:\n%s", src, code, stripped, check.String())
	}
}

func TestCheckFlagsAShebangThatIsNotAtLineOneColumnOne(t *testing.T) {
	cases := []struct {
		name string
		src  string
		line string
	}{
		{"shebang on line two", "\n#!/bin/bash\necho hi\n", ":2"},
		{"indented shebang on line one", "  #!/bin/sh\necho hi\n", ":1"},
		{"second shebang under the first", "#!/bin/sh\n#!/bin/sh\necho hi\n", ":2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "a.sh", tc.src)

			var stdout strings.Builder
			code := run(t.Context(), []string{"check", dir}, &stdout)

			if code != 1 {
				t.Fatalf("check(%q) exit = %d, want 1; output:\n%s", tc.src, code, stdout.String())
			}
			if want := filepath.Join(dir, "a.sh") + tc.line; !strings.Contains(stdout.String(), want) {
				t.Fatalf("check(%q) output missing %q:\n%s", tc.src, want, stdout.String())
			}
		})
	}
}

func TestStripKeepsCRLFLineEndings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sh", "echo hi # x\r\necho yo\r\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"strip", dir}, &stdout)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, stdout.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, "a.sh"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if want := "echo hi\r\necho yo\r\n"; string(got) != want {
		t.Fatalf("stripped = %q, want %q", got, want)
	}
}

func TestCheckExitsTwoOnAnUnreadableFileInsteadOfSkippingItAsClean(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "locked.sh")
	writeFile(t, dir, "locked.sh", "# a real comment\necho hi\n")
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 2 {
		t.Fatalf("exit = %d, want 2; output:\n%s", code, stdout.String())
	}
	if strings.Contains(stdout.String(), "comment violations: 0") {
		t.Fatalf("an unreadable file was reported as clean:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "locked.sh") {
		t.Fatalf("output does not name locked.sh:\n%s", stdout.String())
	}
}

func TestCheckExitsTwoOnAParseError(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "bad.sh", "f() { # x\n}\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 2 {
		t.Fatalf("exit = %d, want 2; output:\n%s", code, stdout.String())
	}
}

func TestStripLeavesAnUnparseableFileUntouchedAndStripsTheRest(t *testing.T) {
	dir := t.TempDir()
	bad := "f() { # x\n}\n"
	writeFile(t, dir, "bad.sh", bad)
	writeFile(t, dir, "good.sh", "echo hi # x\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"strip", dir}, &stdout)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "bad.sh") {
		t.Fatalf("output does not name bad.sh:\n%s", stdout.String())
	}
	gotBad, err := os.ReadFile(filepath.Join(dir, "bad.sh"))
	if err != nil {
		t.Fatalf("read bad: %v", err)
	}
	if string(gotBad) != bad {
		t.Fatalf("bad.sh = %q, want it untouched %q", gotBad, bad)
	}
	gotGood, err := os.ReadFile(filepath.Join(dir, "good.sh"))
	if err != nil {
		t.Fatalf("read good: %v", err)
	}
	if string(gotGood) != "echo hi\n" {
		t.Fatalf("good.sh = %q, want %q", gotGood, "echo hi\n")
	}
}

func TestSelectsExtensionlessShellByShebangAndLeavesOtherScriptsAlone(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "tool", "#!/usr/bin/env bash\n# hi\necho hi\n")
	py := "#!/usr/bin/env python3\n# hi\nprint('hi')\n"
	writeFile(t, dir, "script", py)
	writeFile(t, dir, "run.py", py)
	writeFile(t, dir, "notes.txt", "# hi\n")

	var check strings.Builder
	code := run(t.Context(), []string{"check", dir}, &check)

	if code != 1 {
		t.Fatalf("check exit = %d, want 1; output:\n%s", code, check.String())
	}
	if want := filepath.Join(dir, "tool") + ":2"; !strings.Contains(check.String(), want) {
		t.Fatalf("check output missing %q:\n%s", want, check.String())
	}
	for _, name := range []string{"script:", "run.py", "notes.txt"} {
		if strings.Contains(check.String(), name) {
			t.Fatalf("check flagged non-shell file %s:\n%s", name, check.String())
		}
	}

	var strip strings.Builder
	if code := run(t.Context(), []string{"strip", dir}, &strip); code != 0 {
		t.Fatalf("strip exit = %d, want 0; output:\n%s", code, strip.String())
	}
	for _, name := range []string{"script", "run.py"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if string(got) != py {
			t.Fatalf("strip changed non-shell file %s to %q", name, got)
		}
	}
}

func TestWalkSkipsNodeModulesVendorAndGit(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"node_modules", "vendor", ".git"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		writeFile(t, filepath.Join(dir, sub), "a.sh", "echo hi # x\n")
	}

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, stdout.String())
	}
}

func TestWalkSkipsFilesGitIgnoresButChecksTrackedOnes(t *testing.T) {
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	writeFile(t, dir, ".gitignore", "*.local.sh\n")
	writeFile(t, dir, "tracked.local.sh", "echo tracked # x\n")
	gitCmd(t, dir, "add", "-f", "tracked.local.sh")
	writeFile(t, dir, "mine.local.sh", "echo mine # x\n")
	writeFile(t, dir, "new.sh", "echo new # x\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 1 || strings.Contains(stdout.String(), "mine.local.sh") {
		t.Fatalf("exit = %d, want 1 without the ignored file; output:\n%s", code, stdout.String())
	}
	for _, want := range []string{"tracked.local.sh:1", "new.sh:1"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("output missing %s:\n%s", want, stdout.String())
		}
	}
}

func TestStripLeavesFilesGitIgnoresUntouched(t *testing.T) {
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	writeFile(t, dir, ".gitignore", "mine.sh\n")
	writeFile(t, dir, "mine.sh", "echo mine # x\n")

	var stdout strings.Builder
	run(t.Context(), []string{"strip", dir}, &stdout)

	got, err := os.ReadFile(filepath.Join(dir, "mine.sh"))
	if err != nil || string(got) != "echo mine # x\n" {
		t.Fatalf("mine.sh = %q, %v; output:\n%s", got, err, stdout.String())
	}
}

func TestWalkSkipsCoverageReports(t *testing.T) {
	dir := t.TempDir()
	report := filepath.Join(dir, "client", "coverage", "lcov-report")
	if err := os.MkdirAll(report, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFile(t, report, "a.sh", "echo hi # x\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, stdout.String())
	}
}

func TestWalkSkipsSymlinkedDirectories(t *testing.T) {
	dir := t.TempDir()
	target := t.TempDir()
	writeFile(t, target, "a.sh", "echo hi # x\n")
	if err := os.Symlink(target, filepath.Join(dir, "linked")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, stdout.String())
	}
}

func TestStripReportsCountsAndASecondStripChangesNothing(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sh", "#!/bin/sh\necho a # x\necho b # y\n")
	writeFile(t, dir, "b.sh", "echo c # z\n")
	writeFile(t, dir, "c.sh", "echo d\n")

	var first strings.Builder
	if code := run(t.Context(), []string{"strip", dir}, &first); code != 0 {
		t.Fatalf("first strip exit = %d, want 0; output:\n%s", code, first.String())
	}
	if !strings.Contains(first.String(), "stripped 3 comments in 2 files") {
		t.Fatalf("first strip output = %q, want it to report 3 comments in 2 files", first.String())
	}
	after, err := os.ReadFile(filepath.Join(dir, "a.sh"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(after) != "#!/bin/sh\necho a\necho b\n" {
		t.Fatalf("a.sh = %q, want %q", after, "#!/bin/sh\necho a\necho b\n")
	}

	var second strings.Builder
	if code := run(t.Context(), []string{"strip", dir}, &second); code != 0 {
		t.Fatalf("second strip exit = %d, want 0; output:\n%s", code, second.String())
	}
	if !strings.Contains(second.String(), "stripped 0 comments in 0 files") {
		t.Fatalf("second strip output = %q, want 0 comments in 0 files", second.String())
	}
	again, err := os.ReadFile(filepath.Join(dir, "a.sh"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(again, after) {
		t.Fatalf("second strip changed a.sh from %q to %q", after, again)
	}
}

func TestRunExitsTwoOnUsageErrors(t *testing.T) {
	cases := [][]string{
		nil,
		{"frobnicate"},
		{"check"},
		{"strip"},
		{"diff"},
	}
	for _, args := range cases {
		var stdout strings.Builder
		if code := run(t.Context(), args, &stdout); code != 2 {
			t.Errorf("run(%q) exit = %d, want 2; output:\n%s", args, code, stdout.String())
		}
	}
}

func TestRunDiffFromASubdirectoryReportsRepoRelativePaths(t *testing.T) {
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	gitCmd(t, dir, "config", "user.email", "test@example.com")
	gitCmd(t, dir, "config", "user.name", "test")
	for _, sub := range []string{"svc", "deploy"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	writeFile(t, dir, "gone.sh", "echo gone\n")
	writeFile(t, dir, "svc/keep.txt", "x\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "base")
	base := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))

	gitCmd(t, dir, "rm", "-q", "gone.sh")
	writeFile(t, dir, "deploy/up.sh", "#!/bin/sh\necho up\n# x\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "second")
	t.Chdir(filepath.Join(dir, "svc"))

	var stdout strings.Builder
	code := run(t.Context(), []string{"diff", base}, &stdout)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "deploy/up.sh:3") {
		t.Fatalf("output missing deploy/up.sh:3:\n%s", stdout.String())
	}
}

func bashStdout(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "run.sh")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	cmd := exec.CommandContext(childContext(t), "bash", path)
	cmd.Dir = t.TempDir()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("bash %q: %v", src, err)
	}
	return string(out)
}

func TestCheckFlagsACommentOnLineOneThatIsNotAShebang(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sh", "# hi\necho hi\n")
	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)
	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, stdout.String())
	}
	if want := filepath.Join(dir, "a.sh") + ":1"; !strings.Contains(stdout.String(), want) {
		t.Fatalf("output missing %q:\n%s", want, stdout.String())
	}
}

func TestStripTakesTheWholeLineOfAStandaloneComment(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.sh", "#!/bin/sh\necho a\n# c\n  # d\necho b\n")
	var stdout strings.Builder
	if code := run(t.Context(), []string{"strip", dir}, &stdout); code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, stdout.String())
	}
	got, _ := os.ReadFile(filepath.Join(dir, "a.sh"))
	if want := "#!/bin/sh\necho a\necho b\n"; string(got) != want {
		t.Fatalf("stripped = %q, want %q", got, want)
	}
}

func TestStripRemovesTrailingCommentEndingInBackslash(t *testing.T) {
	src := "echo a # x\\\necho b\n"
	dir := t.TempDir()
	writeFile(t, dir, "s.sh", src)
	var stdout strings.Builder
	if code := run(t.Context(), []string{"strip", dir}, &stdout); code != 0 {
		t.Fatalf("strip(%q) exit = %d, want 0; output:\n%s", src, code, stdout.String())
	}
	got, _ := os.ReadFile(filepath.Join(dir, "s.sh"))
	if string(got) != "echo a\necho b\n" {
		t.Fatalf("strip(%q) = %q, want %q", src, got, "echo a\necho b\n")
	}
}

func TestRunDiffDoesNotFlagCommentsCarriedAcrossARename(t *testing.T) {
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	gitCmd(t, dir, "config", "user.email", "test@example.com")
	gitCmd(t, dir, "config", "user.name", "test")
	writeFile(t, dir, "old.sh", "#!/bin/sh\n# base comment\necho one\necho two\necho three\necho four\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "base")
	base := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	gitCmd(t, dir, "mv", "old.sh", "new.sh")
	writeFile(t, dir, "new.sh", "#!/bin/sh\n# base comment\necho one\necho two\necho three\necho four\n# x\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "rename")
	t.Chdir(dir)
	var stdout strings.Builder
	code := run(t.Context(), []string{"diff", base}, &stdout)
	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, stdout.String())
	}
	if strings.Contains(stdout.String(), "new.sh:2") {
		t.Fatalf("output flagged the base comment carried by the rename, new.sh:2:\n%s", stdout.String())
	}
}

func trackedFilesMatching(t *testing.T, k kind) map[string][]byte {
	t.Helper()
	rootOut, err := exec.CommandContext(childContext(t), "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skip("git rev-parse --show-toplevel unavailable")
	}
	root := strings.TrimSpace(string(rootOut))
	listing, err := exec.CommandContext(childContext(t), "git", "-C", root, "ls-files").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	files := map[string][]byte{}
	for _, relPath := range strings.Split(strings.TrimSpace(string(listing)), "\n") {
		if !k.match(relPath, nil) {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, relPath))
		if err != nil {
			t.Fatalf("read %s: %v", relPath, err)
		}
		files[relPath] = src
	}
	if len(files) == 0 {
		t.Fatalf("no tracked file matched kind %s", k.name)
	}
	return files
}

func assertStripsToACleanEquivalent(t *testing.T, k kind, files map[string][]byte) {
	t.Helper()
	for relPath, src := range files {
		t.Run(relPath, func(t *testing.T) {
			out, _, err := strip(src, k)
			if err != nil {
				t.Fatalf("strip %s: %v", relPath, err)
			}
			if err := k.same(src, out); err != nil {
				t.Fatalf("%s: %v", relPath, err)
			}
			remaining, err := k.comments(out)
			if err != nil {
				t.Fatalf("reparse stripped %s: %v", relPath, err)
			}
			if len(remaining) != 0 {
				t.Fatalf("%s: %d comments remain after strip", relPath, len(remaining))
			}
		})
	}
}

func TestCheckReportsAMultiLineCommentBetweenCodeAsOneLine(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.js", "a(); /* one\ntwo */ b();\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	want := filepath.Join(dir, "a.js") + ":1\ncomment violations: 1\n"
	if code != 1 || stdout.String() != want {
		t.Fatalf("exit = %d, output %q, want exit 1 and %q", code, stdout.String(), want)
	}
}

func TestCheckReportsLaterViolationsAfterAParseError(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a_bad.sh", "f() { # x\n}\n")
	writeFile(t, dir, "b_real.sh", "#!/bin/sh\n# real\necho hi\n")

	var stdout strings.Builder
	code := run(t.Context(), []string{"check", dir}, &stdout)

	if code != 2 {
		t.Fatalf("exit = %d, want 2; output:\n%s", code, stdout.String())
	}
	for _, want := range []string{filepath.Join(dir, "a_bad.sh") + ":", filepath.Join(dir, "b_real.sh") + ":2"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("output missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestRunDiffReportsLaterViolationsAfterAParseError(t *testing.T) {
	dir := t.TempDir()
	gitCmd(t, dir, "init")
	gitCmd(t, dir, "config", "user.email", "test@example.com")
	gitCmd(t, dir, "config", "user.name", "test")
	writeFile(t, dir, "keep.txt", "x\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "base")
	base := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))

	writeFile(t, dir, "a_bad.sh", "f() { # x\n}\n")
	writeFile(t, dir, "b_real.sh", "#!/bin/sh\n# real\necho hi\n")
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-m", "second")
	t.Chdir(dir)

	var stdout strings.Builder
	code := run(t.Context(), []string{"diff", base}, &stdout)

	if code != 2 {
		t.Fatalf("exit = %d, want 2; output:\n%s", code, stdout.String())
	}
	for _, want := range []string{"a_bad.sh:", "b_real.sh:2"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("output missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestStripReplacesTheFileAtomicallyKeepingItsMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.yml")
	writeFile(t, dir, "a.yml", "a: 1 # c\n")
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	var out strings.Builder
	code := run(t.Context(), []string{"strip", dir}, &out)

	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if code != 0 || os.SameFile(before, after) || after.Mode() != before.Mode() || len(entries) != 1 {
		t.Fatalf("exit = %d, sameFile = %v, mode %v -> %v, entries = %d, output:\n%s",
			code, os.SameFile(before, after), before.Mode(), after.Mode(), len(entries), out.String())
	}
}

func TestStripLeavesAnHTMLLikeCommentFileUntouchedAndExitsNonZero(t *testing.T) {
	dir := t.TempDir()
	src := "x = a<!--b; // c\n"
	writeFile(t, dir, "q.mjs", src)

	var stdout strings.Builder
	code := run(t.Context(), []string{"strip", dir}, &stdout)

	got, err := os.ReadFile(filepath.Join(dir, "q.mjs"))
	if err != nil {
		t.Fatal(err)
	}
	if code == 0 || string(got) != src {
		t.Fatalf("exit = %d, file = %q; want non-zero and unchanged", code, got)
	}
}

func TestCheckAndStripCountTwoCommentsOnOneLineTheSame(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.js", "a; /* x */ b; /* y */\n")

	var checkOut, stripOut strings.Builder
	run(t.Context(), []string{"check", dir}, &checkOut)
	run(t.Context(), []string{"strip", dir}, &stripOut)

	if !strings.Contains(checkOut.String(), "comment violations: 1\n") || !strings.Contains(stripOut.String(), "stripped 1 comments in 1 files") {
		t.Fatalf("check:\n%s\nstrip:\n%s", checkOut.String(), stripOut.String())
	}
}

type maskedEntry struct{ fs.DirEntry }

func (maskedEntry) IsDir() bool { return false }

func (maskedEntry) Type() fs.FileMode { return 0 }

func (maskedEntry) Info() (fs.FileInfo, error) { return deviceInfo{}, nil }

type deviceInfo struct{ fs.FileInfo }

func (deviceInfo) Mode() fs.FileMode { return fs.ModeDevice | fs.ModeCharDevice }

func TestWalkSkipsAFileMaskedByADeviceMount(t *testing.T) {
	var targets []target
	if err := walkTarget("/repo/.bash_profile", maskedEntry{}, nil, &targets); err != nil {
		t.Fatalf("walkTarget: %v", err)
	}
	if len(targets) != 0 {
		t.Fatalf("targets = %v, want none", targets)
	}
}
