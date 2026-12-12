package main

import (
	"altune/api/shared/collabcheck"

	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() {
	unitchecker.Main(collabcheck.Analyzer)
}
