package main

import (
	"io"
	"os"
)

const Usage = "usage: go run ./scripts/diagrams [--check] [<go-api dir>]\n  writes <module>/diagrams.md for every module of the go-api (each folder of the api root or of platform/ with a door file <name>.go): the outside view (the modules and app that import its door, the modules and shared packages it imports, and the outside hosts its adapters call, read from the URL constants they use), the inside view (door, wiring, shell, core, ports and adapters, with the count of import lines on each arrow, and a table of which adapter type fills which port), and one pipeline view for each chain built with shared/pipeline (its steps in order, what each takes and gives, and the tests that call each step); with --check nothing is written, and the run exits 1 naming each diagrams.md that is missing or differs from a fresh generation"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return 0
}
