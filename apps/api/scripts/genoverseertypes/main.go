package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	usage      = "usage: go run ./scripts/genoverseertypes [--check] <openapi.json> <output.go>"
	packageOut = "goapi"
	outputMode = 0o644
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func run(args []string, stdout, stderr io.Writer) int {
	check := false
	var paths []string
	for _, arg := range args {
		if arg == "--check" {
			check = true
			continue
		}
		paths = append(paths, arg)
	}
	if len(paths) != 2 {
		say(stderr, "%s\n", usage)
		return 2
	}
	spec, err := os.ReadFile(paths[0])
	if err != nil {
		say(stderr, "genoverseertypes: read the spec: %v\n", err)
		return 2
	}
	generated, err := Generate(spec, packageOut)
	if err != nil {
		say(stderr, "genoverseertypes: %v\n", err)
		return 1
	}
	current, err := os.ReadFile(paths[1])
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		say(stderr, "genoverseertypes: read %s: %v\n", paths[1], err)
		return 2
	}
	if check && bytes.Equal(current, generated) {
		return 0
	}
	if check {
		say(stderr, "genoverseertypes: %s is stale against %s. Run go run ./scripts/genoverseertypes %s %s and commit the result.\n", paths[1], paths[0], paths[0], paths[1])
		return 1
	}
	if err := os.WriteFile(paths[1], generated, outputMode); err != nil {
		say(stderr, "genoverseertypes: write %s: %v\n", paths[1], err)
		return 2
	}
	say(stdout, "genoverseertypes: wrote %s\n", paths[1])
	return 0
}
