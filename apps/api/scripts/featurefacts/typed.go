package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

type typedPackage struct {
	root  string
	fset  *token.FileSet
	files []*ast.File
	info  *types.Info
}

func (p typedPackage) where(pos token.Pos) string {
	position := p.fset.Position(pos)
	rel, err := filepath.Rel(p.root, position.Filename)
	if err != nil {
		rel = position.Filename
	}
	return fmt.Sprintf("%s:%d", filepath.ToSlash(rel), position.Line)
}

func loadTyped(ctx context.Context, root string) ([]typedPackage, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", root, err)
	}
	cfg := &packages.Config{
		Context: ctx,
		Dir:     abs,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedDeps | packages.NeedExportFile | packages.NeedModule,
	}
	loaded, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, fmt.Errorf("load packages under %s: %w", root, err)
	}
	fset := token.NewFileSet()
	checked := make([]typedPackage, 0, len(loaded))
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("load package %s: %w", pkg.PkgPath, pkg.Errors[0])
		}
		one, err := typeCheck(abs, fset, pkg)
		if err != nil {
			return nil, fmt.Errorf("type-check package %s: %w", pkg.PkgPath, err)
		}
		checked = append(checked, one)
	}
	return checked, nil
}

func typeCheck(root string, fset *token.FileSet, pkg *packages.Package) (typedPackage, error) {
	files := make([]*ast.File, len(pkg.CompiledGoFiles))
	for i, name := range pkg.CompiledGoFiles {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			return typedPackage{}, fmt.Errorf("parse %s: %w", name, err)
		}
		files[i] = file
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	var errs []error
	conf := types.Config{
		Importer: importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
			imported, ok := pkg.Imports[path]
			if !ok || imported.ExportFile == "" {
				return nil, fmt.Errorf("no export data for import %q", path)
			}
			return os.Open(imported.ExportFile)
		}),
		Error: func(err error) { errs = append(errs, err) },
	}
	if pkg.Module != nil && pkg.Module.GoVersion != "" {
		conf.GoVersion = "go" + pkg.Module.GoVersion
	}
	_, _ = conf.Check(pkg.PkgPath, fset, files, info)
	if len(errs) > 0 {
		return typedPackage{}, errors.Join(errs...)
	}
	return typedPackage{root: root, fset: fset, files: files, info: info}, nil
}
