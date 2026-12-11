package main

import (
	"go/ast"
	"go/token"
)

const (
	jobsDir      = "app/internal/jobs"
	jobNameType  = "Name"
	eventsDir    = "shared/events"
	configDir    = "shared/config"
	configStruct = "Config"
)

func jobNames(sources []source) []string {
	names := map[string]bool{}
	for _, s := range inDir(sources, jobsDir) {
		for _, decl := range s.ast.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				addJobName(names, spec)
			}
		}
	}
	return sortedSet(names)
}

func addJobName(names map[string]bool, spec ast.Spec) {
	value, ok := spec.(*ast.ValueSpec)
	if !ok || len(value.Values) != 1 {
		return
	}
	if kind, ok := value.Type.(*ast.Ident); !ok || kind.Name != jobNameType {
		return
	}
	if name, ok := stringLiteral(value.Values[0]); ok {
		names[name] = true
	}
}
