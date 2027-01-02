package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const usage = `usage: go run ./scripts/diagrams [--check] [<go-api dir>]
  Writes <module>/diagrams.md for every module of the go-api: its outside view,
  its inside view and one view for each shared/pipeline chain (see README.md).
  --check  writes nothing, and names each diagrams.md that is stale or missing
  --help   prints this
Exit 0 written or fresh, 1 stale or left over, 2 a bad call or code it cannot read.
`

const (
	diagramsFile = "diagrams.md"
	regenerate   = "(cd apps/api && go run ./scripts/diagrams .)"
	loadLimit    = 5 * time.Minute
)

func main() {
	os.Exit(run(os.Args[1:], terminal{out: os.Stdout, err: os.Stderr}, loadLimit))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func diagramCount(n int) string {
	if n == 1 {
		return "1 diagram"
	}
	return fmt.Sprintf("%d diagrams", n)
}

type mode int

const (
	writeMode mode = iota
	checkMode
	helpMode
)

type request struct {
	mode mode
	root string
}

func parseArgs(args []string) (request, error) {
	r := request{root: "."}
	var check, help bool
	var folders []string
	for _, arg := range args {
		switch {
		case arg == "--check":
			check = true
		case arg == "--help" || arg == "-h":
			help = true
		case strings.HasPrefix(arg, "-"):
			return r, fmt.Errorf("unknown flag %s", arg)
		default:
			folders = append(folders, arg)
		}
	}
	switch len(folders) {
	case 0:
	case 1:
		r.root = folders[0]
	default:
		return r, fmt.Errorf("give one folder, got %s", strings.Join(folders, " and "))
	}
	switch {
	case help:
		r.mode = helpMode
	case check:
		r.mode = checkMode
	}
	return r, nil
}

type terminal struct {
	out io.Writer
	err io.Writer
}

func run(args []string, term terminal, limit time.Duration) int {
	r, err := parseArgs(args)
	if err != nil {
		say(term.err, "diagrams: %v\n%s", err, usage)
		return 2
	}
	if r.mode == helpMode {
		say(term.out, "%s", usage)
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	found, err := drawAll(ctx, r.root)
	if errors.Is(err, errPastLoadLimit) {
		say(term.err, "diagrams: the packages under %s gave no answer within %s, the load limit\n", r.root, limit)
		return 2
	}
	if err != nil {
		say(term.err, "diagrams: %v\n", err)
		return 2
	}
	if r.mode == checkMode {
		return checkAll(r.root, found, term)
	}
	return writeAll(r.root, found, term)
}

func writeAll(root string, found drawn, term terminal) int {
	for _, d := range found.drawings {
		path := string(d.module) + "/" + diagramsFile
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(path)), []byte(d.text), 0o600); err != nil {
			say(term.err, "diagrams: write %s: %v\n", path, err)
			return 2
		}
	}
	say(term.out, "diagrams: wrote %s\n", diagramCount(len(found.drawings)))
	return leftovers(found.leftovers, term)
}

func leftovers(paths []string, term terminal) int {
	for _, path := range paths {
		say(term.err, "diagrams: %s is left in a folder that is no module; delete it\n", path)
	}
	if len(paths) > 0 {
		return 1
	}
	return 0
}

func checkAll(root string, found drawn, term terminal) int {
	stale := 0
	for _, d := range found.drawings {
		path := string(d.module) + "/" + diagramsFile
		saved, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			say(term.err, "diagrams: %s is missing\n", path)
			stale++
		case err != nil:
			say(term.err, "diagrams: cannot read %s: %v\n", path, err)
			stale++
		case !bytes.Equal(saved, []byte(d.text)):
			say(term.err, "diagrams: %s differs from the code it shows\n", path)
			stale++
		}
	}
	left := leftovers(found.leftovers, term)
	if stale > 0 {
		verb, them := agreement(stale)
		say(term.err, "diagrams: %d of %s %s stale; regenerate %s with %s, then commit %s\n", stale, diagramCount(len(found.drawings)), verb, them, regenerate, them)
		return 1
	}
	if left != 0 {
		return left
	}
	verb, _ := agreement(len(found.drawings))
	say(term.out, "diagrams: %s %s fresh\n", diagramCount(len(found.drawings)), verb)
	return 0
}

func agreement(n int) (verb, pronoun string) {
	if n != 1 {
		return "are", "them"
	}
	return "is", "it"
}
