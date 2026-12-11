package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

type source struct {
	dir  string
	file string
	fset *token.FileSet
	ast  *ast.File
}

var skippedDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true, ".git": true}

func load(root string) ([]source, error) {
	var sources []source
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && skippedDirs[d.Name()] && path != root:
			return filepath.SkipDir
		case d.IsDir() || !isProductionGo(path):
			return nil
		}
		s, err := parseSource(root, path)
		if err != nil {
			return err
		}
		sources = append(sources, s)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return sources, nil
}

func isProductionGo(path string) bool {
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")
}

func parseSource(root, path string) (source, error) {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return source{}, fmt.Errorf("parse %s: %w", path, err)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return source{}, fmt.Errorf("relate %s: %w", path, err)
	}
	rel = filepath.ToSlash(rel)
	return source{dir: filepath.ToSlash(filepath.Dir(rel)), file: rel, fset: fset, ast: parsed}, nil
}

func inDir(sources []source, dir string) []source {
	var held []source
	for _, s := range sources {
		if s.dir == dir {
			held = append(held, s)
		}
	}
	return held
}

type callee struct {
	qualifier string
	name      string
}

func calleeOf(call *ast.CallExpr) (callee, bool) {
	fun := call.Fun
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	switch f := fun.(type) {
	case *ast.Ident:
		return callee{name: f.Name}, true
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return callee{qualifier: x.Name, name: f.Sel.Name}, true
		}
		return callee{name: f.Sel.Name}, true
	}
	return callee{}, false
}

func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

func (s source) where(pos token.Pos) string {
	return fmt.Sprintf("%s:%d", s.file, s.fset.Position(pos).Line)
}
