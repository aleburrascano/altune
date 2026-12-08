package apispec

import (
	"cmp"
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

const externalTestSuffix = "_test"

type enumConst struct {
	file  string
	line  int
	value string
}

type enumCacheKey struct {
	pkg          string
	includeTests bool
}

var (
	enumLoadMu  sync.Mutex
	enumCacheMu sync.Mutex
	enumCache   = map[enumCacheKey]map[string][]any{}
)

func loadEnums(wanted map[typeKey]bool) (map[typeKey][]any, error) {
	if len(wanted) == 0 {
		return map[typeKey][]any{}, nil
	}
	if err := ensureEnumsLoaded(wanted); err != nil {
		return nil, err
	}
	return readCachedEnums(wanted), nil
}

func ensureEnumsLoaded(wanted map[typeKey]bool) error {
	missingProd, missingTest := missingEnumPackages(wanted)
	if len(missingProd) == 0 && len(missingTest) == 0 {
		return nil
	}
	enumLoadMu.Lock()
	defer enumLoadMu.Unlock()
	missingProd, missingTest = missingEnumPackages(wanted)
	if err := populateEnumCache(missingProd, false); err != nil {
		return err
	}
	return populateEnumCache(missingTest, true)
}

func missingEnumPackages(wanted map[typeKey]bool) (prod, test []string) {
	enumCacheMu.Lock()
	defer enumCacheMu.Unlock()
	prodSet := map[string]bool{}
	testSet := map[string]bool{}
	for key := range wanted {
		recordMissingEnumPkg(key, prodSet, testSet)
	}
	return sortedKeys(prodSet), sortedKeys(testSet)
}

func recordMissingEnumPkg(key typeKey, prodSet, testSet map[string]bool) {
	isTest := strings.HasSuffix(key.pkg, externalTestSuffix)
	if _, ok := enumCache[enumCacheKey{pkg: key.pkg, includeTests: isTest}]; ok {
		return
	}
	if isTest {
		testSet[strings.TrimSuffix(key.pkg, externalTestSuffix)] = true
		return
	}
	prodSet[key.pkg] = true
}

func populateEnumCache(patterns []string, includeTests bool) error {
	if len(patterns) == 0 {
		return nil
	}
	fset := token.NewFileSet()
	cfg := &packages.Config{
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes,
		Fset:  fset,
		Tests: includeTests,
	}
	loaded, err := packages.Load(cfg, patterns...)
	if err != nil {
		return fmt.Errorf("load packages for enum values: %w", err)
	}
	found := map[typeKey][]enumConst{}
	seenPkgs := map[string]bool{}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return fmt.Errorf("load package %s for enum values: %w", pkg.PkgPath, pkg.Errors[0])
		}
		seenPkgs[pkg.PkgPath] = true
		collectAllConsts(pkg, fset, found)
	}
	storeEnumCache(seenPkgs, found, includeTests)
	return nil
}

func storeEnumCache(seenPkgs map[string]bool, found map[typeKey][]enumConst, includeTests bool) {
	enumCacheMu.Lock()
	defer enumCacheMu.Unlock()
	for pkgPath := range seenPkgs {
		ck := enumCacheKey{pkg: pkgPath, includeTests: includeTests}
		if enumCache[ck] == nil {
			enumCache[ck] = map[string][]any{}
		}
	}
	for key, consts := range found {
		ck := enumCacheKey{pkg: key.pkg, includeTests: includeTests}
		if enumCache[ck] == nil {
			enumCache[ck] = map[string][]any{}
		}
		enumCache[ck][key.name] = dedupeSortedConsts(consts)
	}
}

func dedupeSortedConsts(consts []enumConst) []any {
	slices.SortFunc(consts, func(a, b enumConst) int {
		return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.line, b.line))
	})
	seen := map[string]bool{}
	values := make([]any, 0, len(consts))
	for _, c := range consts {
		if !seen[c.value] {
			seen[c.value] = true
			values = append(values, c.value)
		}
	}
	return values
}

func readCachedEnums(wanted map[typeKey]bool) map[typeKey][]any {
	enumCacheMu.Lock()
	defer enumCacheMu.Unlock()
	enums := map[typeKey][]any{}
	for key := range wanted {
		ck := enumCacheKey{pkg: key.pkg, includeTests: strings.HasSuffix(key.pkg, externalTestSuffix)}
		if values := enumCache[ck][key.name]; len(values) > 0 {
			enums[key] = slices.Clone(values)
		}
	}
	return enums
}

func collectAllConsts(pkg *packages.Package, fset *token.FileSet, found map[typeKey][]enumConst) {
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
