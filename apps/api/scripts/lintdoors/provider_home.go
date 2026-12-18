package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

const neutralProviderText = "unknown"

func checkProviderHome(report reporter, moduleDir string) error {
	for _, layer := range []string{"core", "domain"} {
		if err := checkProviderHomeIn(report, moduleDir, filepath.Join(moduleDir, "internal", layer, "provider.go")); err != nil {
			return err
		}
	}
	return nil
}

func checkProviderHomeIn(report reporter, moduleDir, home string) error {
	texts, err := providerTexts(home)
	if err != nil || len(texts) == 0 {
		return err
	}
	err = filepath.WalkDir(moduleDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || p == home || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		flagProviderTexts(report, p, fset, f, texts)
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk dir: %w", err)
	}
	return nil
}

func flagProviderTexts(report reporter, path string, fset *token.FileSet, f *ast.File, texts map[string]bool) {
	ast.Inspect(f, func(n ast.Node) bool {
		if _, isImport := n.(*ast.ImportSpec); isImport {
			return false
		}
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		if text, err := strconv.Unquote(lit.Value); err == nil && texts[text] {
			report(path, fset.Position(lit.Pos()).Line, sectionFileMap, "the provider text %q is spelled here by hand; a music service has one type and one home, so name it with its constant in core/provider.go", text)
		}
		return true
	})
}

func providerTexts(home string) (map[string]bool, error) {
	f, err := parser.ParseFile(token.NewFileSet(), home, nil, parser.SkipObjectResolution)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", home, err)
	}
	texts := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			addSpecTexts(texts, spec)
		}
		return true
	})
	return texts, nil
}

func addSpecTexts(texts map[string]bool, spec *ast.ValueSpec) {
	for _, v := range spec.Values {
		lit, ok := v.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		if text, err := strconv.Unquote(lit.Value); err == nil && text != neutralProviderText {
			texts[text] = true
		}
	}
}
