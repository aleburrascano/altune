package main

import (
	"altune/api/shared/collabcheck"

	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(collabcheck.Analyzer)
}
