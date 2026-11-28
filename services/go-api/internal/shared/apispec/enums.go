package apispec

import (
	"cmp"
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

const externalTestSuffix = "_test"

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
	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
			packages.NeedTypesInfo | packages.NeedImports,
		Fset:  fset,
		Tests: true,
	}
	loaded, err := packages.Load(cfg, sortedKeys(patterns)...)
	if err != nil {
		return nil, fmt.Errorf("load packages for enum values: %w", err)
	}
	found := map[typeKey][]enumConst{}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("load package %s for enum values: %w", pkg.PkgPath, pkg.Errors[0])
		}
		collectConsts(pkg, fset, wanted, found)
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

func collectConsts(pkg *packages.Package, fset *token.FileSet, wanted map[typeKey]bool, found map[typeKey][]enumConst) {
	if pkg.Types == nil {
		return
	}
	scope := pkg.Types.Scope()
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
