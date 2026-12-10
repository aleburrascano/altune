package main

import (
	"altune/api/shared/parallel"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
)

type target struct {
	display string
	read    string
	kind    kind
	added   map[int]bool
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout))
}

func run(ctx context.Context, args []string, stdout io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stdout, "usage: go run ./scripts/nocomments <strip|check|diff> <path>...")
		return 2
	}
	switch args[0] {
	case "strip":
		return runStrip(ctx, args[1:], stdout)
	case "check":
		return runCheck(ctx, args[1:], stdout)
	case "diff":
		return runDiff(ctx, args[1:], stdout)
	default:
		_, _ = fmt.Fprintln(stdout, "usage: go run ./scripts/nocomments <strip|check|diff> <path>...")
		return 2
	}
}

func runStrip(ctx context.Context, args []string, stdout io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stdout, "usage: go run ./scripts/nocomments strip <path>...")
		return 2
	}
	targets, err := resolveTargets(ctx, args)
	if err != nil {
		_, _ = fmt.Fprintf(stdout, "%v\n", err)
		return 2
	}
	comments, files, failed := stripAll(targets, stdout)
	_, _ = fmt.Fprintf(stdout, "stripped %d comments in %d files\n", comments, files)
	if failed {
		return 1
	}
	return 0
}

func stripAll(targets []target, stdout io.Writer) (comments, files int, failed bool) {
	for _, t := range targets {
		n, ok := stripTarget(t, stdout)
		if !ok {
			failed = true
			continue
		}
		if n > 0 {
			comments += n
			files++
		}
	}
	return comments, files, failed
}

func stripTarget(t target, stdout io.Writer) (int, bool) {
	info, err := os.Stat(t.read)
	if err != nil {
		return failTarget(t, stdout, err)
	}
	src, err := os.ReadFile(t.read)
	if err != nil {
		return failTarget(t, stdout, err)
	}
	out, n, err := strip(src, t.kind)
	if err != nil {
		return failTarget(t, stdout, err)
	}
	if n == 0 {
		return 0, true
	}
	if err := replaceFile(t.read, out, info.Mode()); err != nil {
		return failTarget(t, stdout, err)
	}
	return n, true
}

func replaceFile(path string, content []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".nocomments-*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}

func failTarget(t target, stdout io.Writer, err error) (int, bool) {
	_, _ = fmt.Fprintf(stdout, "%s: %v\n", t.display, err)
	return 0, false
}

func strip(src []byte, k kind) ([]byte, int, error) {
	spans, err := k.comments(src)
	if err != nil {
		return nil, 0, err
	}
	if len(spans) == 0 {
		return src, 0, nil
	}
	out := deleteSpans(src, spans)
	if err := k.same(src, out); err != nil {
		return nil, 0, err
	}
	return out, distinctLines(spans), nil
}

func distinctLines(spans []span) int {
	seen := map[int]bool{}
	for _, s := range spans {
		seen[s.line] = true
	}
	return len(seen)
}

func deleteSpans(src []byte, spans []span) []byte {
	sorted := append([]span(nil), spans...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].start < sorted[j].start })
	var out bytes.Buffer
	cursor := 0
	for _, s := range sorted {
		if s.start < cursor {
			continue
		}
		out.Write(src[cursor:s.start])
		cursor = s.end
	}
	out.Write(src[cursor:])
	return out.Bytes()
}

func runCheck(ctx context.Context, args []string, stdout io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stdout, "usage: go run ./scripts/nocomments check <path>...")
		return 2
	}
	targets, err := resolveTargets(ctx, args)
	if err != nil {
		_, _ = fmt.Fprintf(stdout, "%v\n", err)
		return 2
	}
	violations, ok := reportTargets(ctx, targets, stdout)
	if !ok {
		return 2
	}
	return violationExit(stdout, violations)
}

type targetReport struct {
	lines []int
	err   error
}

func reportTargets(ctx context.Context, targets []target, stdout io.Writer) (int, bool) {
	if len(targets) == 0 {
		return 0, true
	}
	reports := make([]targetReport, len(targets))
	workerCount := max(min(runtime.NumCPU(), len(targets)), 1)
	var cursor atomic.Int64
	fanout := parallel.New("nocomments.scan", workerCount)
	for range workerCount {
		fanout.Go(ctx, func() {
			for {
				index := int(cursor.Add(1) - 1)
				if index >= len(targets) {
					return
				}
				reports[index] = scanTarget(targets[index])
			}
		})
	}
	if err := fanout.Wait(); err != nil {
		_, _ = fmt.Fprintf(stdout, "scan targets: %v\n", err)
		return 0, false
	}
	violations := 0
	ok := true
	for index, t := range targets {
		report := reports[index]
		if report.err != nil {
			_, _ = fmt.Fprintf(stdout, "%s: %v\n", t.display, report.err)
			ok = false
			continue
		}
		for _, line := range report.lines {
			_, _ = fmt.Fprintf(stdout, "%s:%d\n", t.display, line)
			violations++
		}
	}
	return violations, ok
}

func violationExit(stdout io.Writer, violations int) int {
	_, _ = fmt.Fprintf(stdout, "comment violations: %d\n", violations)
	if violations > 0 {
		return 1
	}
	return 0
}

func reportTarget(t target, stdout io.Writer) (int, error) {
	report := scanTarget(t)
	if report.err != nil {
		return 0, report.err
	}
	for _, line := range report.lines {
		_, _ = fmt.Fprintf(stdout, "%s:%d\n", t.display, line)
	}
	return len(report.lines), nil
}

func scanTarget(t target) targetReport {
	src, err := os.ReadFile(t.read)
	if err != nil {
		return targetReport{err: fmt.Errorf("read file: %w", err)}
	}
	lines, err := reportedLines(t.kind, src)
	if err != nil {
		return targetReport{err: err}
	}
	if t.added == nil {
		return targetReport{lines: lines}
	}
	filtered := make([]int, 0, len(lines))
	for _, line := range lines {
		if t.added[line] {
			filtered = append(filtered, line)
		}
	}
	return targetReport{lines: filtered}
}

func reportedLines(k kind, src []byte) ([]int, error) {
	spans, err := k.comments(src)
	if err != nil {
		return nil, err
	}
	seen := map[int]bool{}
	for _, s := range spans {
		seen[s.line] = true
	}
	extra, err := leftoverLines(k, src)
	if err != nil {
		return nil, err
	}
	for _, line := range extra {
		seen[line] = true
	}
	lines := make([]int, 0, len(seen))
	for line := range seen {
		lines = append(lines, line)
	}
	sort.Ints(lines)
	return lines, nil
}

func leftoverLines(k kind, src []byte) ([]int, error) {
	if k.leftovers == nil {
		return nil, nil
	}
	return k.leftovers(src)
}

var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

func runDiff(ctx context.Context, args []string, stdout io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stdout, "usage: go run ./scripts/nocomments diff <base-ref>")
		return 2
	}
	base := args[0]
	root, err := repoRoot(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stdout, "%v\n", err)
		return 2
	}
	targets, err := diffTargets(ctx, root, base)
	if err != nil {
		_, _ = fmt.Fprintf(stdout, "%v\n", err)
		return 2
	}
	violations, ok := reportTargets(ctx, targets, stdout)
	if !ok {
		return 2
	}
	return violationExit(stdout, violations)
}

func diffTargets(ctx context.Context, root, base string) ([]target, error) {
	changed, err := changedFiles(ctx, root, base)
	if err != nil {
		return nil, err
	}
	var targets []target
	for _, c := range changed {
		t, ok, err := diffTarget(ctx, root, base, c)
		if err != nil {
			return nil, err
		}
		if ok {
			targets = append(targets, t)
		}
	}
	return targets, nil
}

func diffTarget(ctx context.Context, root, base string, c change) (target, bool, error) {
	full := filepath.Join(root, c.path)
	k, ok, err := matchKind(full)
	if err != nil {
		return target{}, false, fmt.Errorf("%s: %w", c.path, err)
	}
	if !ok {
		return target{}, false, nil
	}
	added, err := addedLines(ctx, root, base, c)
	if err != nil {
		return target{}, false, err
	}
	return target{display: c.path, read: full, kind: k, added: added}, true, nil
}

func repoRoot(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse --show-toplevel: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

type change struct {
	path string
	from string
}

func changedFiles(ctx context.Context, root, base string) ([]change, error) {
	out, err := gitIn(ctx, root, "diff", "-M", "-C", "--name-status", "--diff-filter=ACMRC", base)
	if err != nil {
		return nil, err
	}
	var changes []change
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		c, err := parseNameStatusLine(line)
		if err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}
	return changes, nil
}

const renameStatusFields = 3

func parseNameStatusLine(line string) (change, error) {
	fields := strings.Split(line, "\t")
	status := fields[0]
	copiedOrRenamed := strings.HasPrefix(status, "R") || strings.HasPrefix(status, "C")
	switch {
	case copiedOrRenamed && len(fields) == renameStatusFields:
		return change{path: fields[2], from: fields[1]}, nil
	case copiedOrRenamed || len(fields) != 2:
		return change{}, fmt.Errorf("unexpected name-status line: %q", line)
	}
	return change{path: fields[1]}, nil
}

func addedLines(ctx context.Context, root, base string, c change) (map[int]bool, error) {
	pathArgs := []string{c.path}
	if c.from != "" && c.from != c.path {
		pathArgs = []string{c.from, c.path}
	}
	args := append([]string{"diff", "-M", "-C", "-U0", base, "--"}, pathArgs...)
	out, err := gitIn(ctx, root, args...)
	if err != nil {
		return nil, err
	}
	added := map[int]bool{}
	for _, line := range strings.Split(out, "\n") {
		addHunkLines(added, line)
	}
	return added, nil
}

func addHunkLines(added map[int]bool, line string) {
	match := hunkHeader.FindStringSubmatch(line)
	if match == nil {
		return
	}
	start, _ := strconv.Atoi(match[1])
	count := 1
	if match[2] != "" {
		count, _ = strconv.Atoi(match[2])
	}
	for n := start; n < start+count; n++ {
		added[n] = true
	}
}

func gitIn(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, errOut.String())
	}
	return out.String(), nil
}

func resolveTargets(ctx context.Context, args []string) ([]target, error) {
	var targets []target
	for _, arg := range args {
		found, err := collectTargets(ctx, arg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", arg, err)
		}
		targets = append(targets, found...)
	}
	return targets, nil
}

func collectTargets(ctx context.Context, root string) ([]target, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}
	if !info.IsDir() {
		return collectFileTarget(root)
	}
	if targets, ok, err := gitTargets(ctx, root); ok || err != nil {
		return targets, err
	}
	var targets []target
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		return walkTarget(path, d, err, &targets)
	})
	if walkErr != nil {
		return nil, fmt.Errorf("walk dir: %w", walkErr)
	}
	return withoutIgnored(ctx, root, targets)
}

func gitTargets(ctx context.Context, root string) ([]target, bool, error) {
	listed, ok := gitListedFiles(ctx, root)
	if !ok {
		return nil, false, nil
	}
	var targets []target
	for _, rel := range listed {
		t, keep, err := gitFileTarget(root, rel)
		if err != nil {
			return nil, true, err
		}
		if keep {
			targets = append(targets, t)
		}
	}
	return targets, true, nil
}

func gitListedFiles(ctx context.Context, root string) ([]string, bool) {
	cmd := exec.CommandContext(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, false
	}
	return strings.Split(out.String(), "\x00"), true
}

func gitFileTarget(root, rel string) (target, bool, error) {
	if rel == "" || hasUnwantedSegment(rel) {
		return target{}, false, nil
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(full)
	if errors.Is(err, os.ErrNotExist) {
		return target{}, false, nil
	}
	if err != nil {
		return target{}, false, fmt.Errorf("%s: %w", full, err)
	}
	if !info.Mode().IsRegular() {
		return target{}, false, nil
	}
	k, matched, err := matchKind(full)
	if err != nil {
		return target{}, false, fmt.Errorf("%s: %w", full, err)
	}
	if !matched {
		return target{}, false, nil
	}
	return target{display: full, read: full, kind: k}, true, nil
}

func hasUnwantedSegment(rel string) bool {
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		switch seg {
		case "node_modules", "vendor", ".git", "coverage":
			return true
		}
	}
	return false
}

func withoutIgnored(ctx context.Context, root string, targets []target) ([]target, error) {
	ignored, err := gitIgnored(ctx, root, targets)
	if err != nil {
		return nil, err
	}
	kept := targets[:0]
	for _, t := range targets {
		if !ignored[t.read] {
			kept = append(kept, t)
		}
	}
	return kept, nil
}

func gitIgnored(ctx context.Context, root string, targets []target) (map[string]bool, error) {
	absolute, paths, err := absolutePaths(targets)
	if err != nil {
		return nil, err
	}
	listed, err := checkIgnore(ctx, root, paths)
	if err != nil {
		return nil, err
	}
	ignored := map[string]bool{}
	for _, abs := range strings.Split(listed, "\x00") {
		if abs != "" {
			ignored[absolute[abs]] = true
		}
	}
	return ignored, nil
}

func absolutePaths(targets []target) (map[string]string, io.Reader, error) {
	absolute := map[string]string{}
	var paths bytes.Buffer
	for _, t := range targets {
		abs, err := filepath.Abs(t.read)
		if err != nil {
			return nil, nil, fmt.Errorf("abs: %w", err)
		}
		absolute[abs] = t.read
		paths.WriteString(abs + "\x00")
	}
	return absolute, &paths, nil
}

func checkIgnore(ctx context.Context, root string, paths io.Reader) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "check-ignore", "--stdin", "-z")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.Stdin = paths
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.String(), nil
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return "", nil
	case strings.Contains(errOut.String(), "not a git repository"):
		return "", nil
	}
	return "", fmt.Errorf("git check-ignore: %w: %s", err, errOut.String())
}

func collectFileTarget(root string) ([]target, error) {
	k, ok, err := matchKind(root)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("no matching file kind")
	}
	return []target{{display: root, read: root, kind: k}}, nil
}

func walkTarget(path string, d fs.DirEntry, err error, targets *[]target) error {
	if err != nil {
		return err
	}
	if d.IsDir() {
		return skipUnwanted(d)
	}
	if !isRegularFile(d) {
		return nil
	}
	k, ok, err := matchKind(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if ok {
		*targets = append(*targets, target{display: path, read: path, kind: k})
	}
	return nil
}

func isRegularFile(d fs.DirEntry) bool {
	if !d.Type().IsRegular() {
		return false
	}
	info, err := d.Info()
	return err == nil && info.Mode().IsRegular()
}

func skipUnwanted(d fs.DirEntry) error {
	switch d.Name() {
	case "node_modules", "vendor", ".git", "coverage":
		return filepath.SkipDir
	}
	return nil
}

func matchKind(path string) (kind, bool, error) {
	for _, k := range kinds {
		if k.match(path, nil) {
			return k, true, nil
		}
	}
	if !mightHaveShellShebang(path) {
		return kind{}, false, nil
	}
	head, err := readHead(path)
	if err != nil {
		return kind{}, false, fmt.Errorf("read: %w", err)
	}
	if shellKind.match(path, head) {
		return shellKind, true, nil
	}
	return kind{}, false, nil
}

func mightHaveShellShebang(path string) bool {
	return filepath.Ext(path) == ""
}

const headSniffBytes = 512

func readHead(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, headSniffBytes)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read file head: %w", err)
	}
	return buf[:n], nil
}
