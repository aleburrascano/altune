package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const Usage = "usage: go run ./scripts/diagrams [--check] [<go-api dir>]\n  writes <module>/diagrams.md for every module of the go-api (each folder of the api root or of platform/ with a door file <name>.go): the outside view (the modules that import its door, the modules and shared packages it imports, and the outside hosts its adapters call, read from the texts and constants they use that are a URL, leaving out the in-memory fakes of adapters/memory and the names RFC 6761 keeps from resolving), the inside view (door, wiring, shell, core, ports and adapters, with the count of import lines on each arrow, and a table of which type fills which port), and one pipeline view for each chain built with shared/pipeline (its steps in order, what each takes and gives, and the tests that reach each step); with --check nothing is written, and the run exits 1 naming each diagrams.md that is missing or differs from a fresh generation"

const (
	diagramsFile = "diagrams.md"
	regenerate   = "(cd apps/api && go run ./scripts/diagrams .)"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func run(args []string, stdout, stderr io.Writer) int {
	check := false
	root := "."
	var rest []string
	for _, arg := range args {
		switch {
		case arg == "--check":
			check = true
		case strings.HasPrefix(arg, "-"):
			say(stderr, "%s\n", Usage)
			return 2
		default:
			rest = append(rest, arg)
		}
	}
	switch len(rest) {
	case 0:
	case 1:
		root = rest[0]
	default:
		say(stderr, "%s\n", Usage)
		return 2
	}
	drawn, err := drawAll(context.Background(), root)
	if err != nil {
		say(stderr, "diagrams: %v\n", err)
		return 2
	}
	if check {
		return checkAll(root, drawn, stdout, stderr)
	}
	for _, d := range drawn {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(d.module), diagramsFile), []byte(d.text), 0o600); err != nil {
			say(stderr, "diagrams: write %s/%s: %v\n", d.module, diagramsFile, err)
			return 2
		}
	}
	say(stdout, "diagrams: wrote %d diagrams\n", len(drawn))
	return 0
}

func checkAll(root string, drawn []drawing, stdout, stderr io.Writer) int {
	stale := 0
	for _, d := range drawn {
		path := d.module + "/" + diagramsFile
		saved, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		switch {
		case err != nil:
			say(stderr, "diagrams: %s is missing\n", path)
			stale++
		case !bytes.Equal(saved, []byte(d.text)):
			say(stderr, "diagrams: %s differs from the code it shows\n", path)
			stale++
		}
	}
	if stale > 0 {
		say(stderr, "diagrams: %d of %d diagrams are stale; regenerate them with: %s, then commit them\n", stale, len(drawn), "go run ./scripts/diagrams . in apps/api, that is "+regenerate)
		return 1
	}
	say(stdout, "diagrams: %d diagrams are fresh\n", len(drawn))
	return 0
}
