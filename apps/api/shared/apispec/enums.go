package apispec

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	externalTestSuffix      = "_test"
	generatedTestMainSuffix = ".test"
)

type enumConst struct {
	file  string
	line  int
	value string
}

func loadEnums(wanted map[typeKey]bool) (map[typeKey][]any, error) {
	if len(wanted) == 0 {
		return map[typeKey][]any{}, nil
	}
	patterns := map[string]bool{}
	for key := range wanted {
		patterns[strings.TrimSuffix(key.pkg, externalTestSuffix)] = true
	}
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedDeps | packages.NeedExportFile | packages.NeedModule,
		Tests: true,
	}
	loaded, err := packages.Load(cfg, sortedKeys(patterns)...)
	if err != nil {
		return nil, fmt.Errorf("load packages for enum values: %w", err)
	}
	fset := token.NewFileSet()
	found := map[typeKey][]enumConst{}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("load package %s for enum values: %w", pkg.PkgPath, pkg.Errors[0])
		}
		if err := collectPackage(fset, pkg, wanted, found); err != nil {
			return nil, err
		}
	}
	enums := map[typeKey][]any{}
	for key, consts := range found {
		slices.SortFunc(consts, func(a, b enumConst) int {
			return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.line, b.line))
		})
		seen := map[string]bool{}
		for _, c := range consts {
			if !seen[c.value] {
				seen[c.value] = true
				enums[key] = append(enums[key], c.value)
			}
		}
	}
	return enums, nil
}

func collectPackage(fset *token.FileSet, pkg *packages.Package, wanted map[typeKey]bool, found map[typeKey][]enumConst) error {
	if strings.HasSuffix(pkg.PkgPath, generatedTestMainSuffix) {
		return nil
	}
	checked, err := typeCheck(fset, pkg)
	if err != nil {
		return fmt.Errorf("type-check package %s for enum values: %w", pkg.PkgPath, err)
	}
	collectConsts(checked, fset, wanted, found)
	return nil
}

func typeCheck(fset *token.FileSet, pkg *packages.Package) (*types.Package, error) {
	files := make([]*ast.File, len(pkg.CompiledGoFiles))
	for i, name := range pkg.CompiledGoFiles {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		files[i] = file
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
	checked, _ := conf.Check(pkg.PkgPath, fset, files, nil)
	return checked, errors.Join(errs...)
}

func collectConsts(checked *types.Package, fset *token.FileSet, wanted map[typeKey]bool, found map[typeKey][]enumConst) {
	scope := checked.Scope()
	for _, name := range scope.Names() {
		c, ok := scope.Lookup(name).(*types.Const)
		if !ok || c.Val().Kind() != constant.String {
			continue
		}
		named, ok := c.Type().(*types.Named)
		if !ok || named.Obj().Pkg() == nil {
			continue
		}
		key := typeKey{pkg: named.Obj().Pkg().Path(), name: named.Obj().Name()}
		if !wanted[key] {
			continue
		}
		pos := fset.Position(c.Pos())
		if strings.HasSuffix(pos.Filename, "_test.go") && !strings.HasSuffix(key.pkg, externalTestSuffix) {
			continue
		}
		found[key] = append(found[key], enumConst{file: pos.Filename, line: pos.Line, value: constant.StringVal(c.Val())})
	}
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
