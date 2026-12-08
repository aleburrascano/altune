package main

import (
	"altune/api/shared/collabcheck"
	"os"
	"strings"

	"golang.org/x/tools/go/analysis/singlechecker"
	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() {
	if isUnitCheckerInvocation(os.Args[1:]) {
		unitchecker.Main(collabcheck.Analyzer)
		return
	}
	singlechecker.Main(collabcheck.Analyzer)
}

func isUnitCheckerInvocation(args []string) bool {
	for _, arg := range args {
		if arg == "-V=full" || strings.HasSuffix(arg, ".cfg") {
			return true
		}
	}
	return false
}
