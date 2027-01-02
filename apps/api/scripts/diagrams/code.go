package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

var notModules = map[string]bool{"cmd": true, "checks": true, "deploy": true, "migrations": true, "scripts": true, "shared": true}

const groupFolder = "platform"

var errPastLoadLimit = errors.New("the load of the packages passed its limit")

type moduleName string

type importPath string

type tree struct {
	modulePath string
	modules    []moduleName
	prod       map[importPath]*packages.Package
	tests      []*packages.Package
	owner      map[importPath]moduleName
	prodBy     map[moduleName][]*packages.Package
	testsBy    map[moduleName][]*packages.Package
}

type drawing struct {
	module moduleName
	text   string
}

type drawn struct {
	drawings  []drawing
	leftovers []string
}

func drawAll(ctx context.Context, root string) (drawn, error) {
	t, err := load(ctx, root)
	if err != nil {
		return drawn{}, err
	}
	if len(t.modules) == 0 {
		return drawn{}, fmt.Errorf("found no module in %s: a module is a folder of it or of %s/ with a door file <name>.go", root, groupFolder)
	}
	if bad := builderMismatches(t.pipelineTypes()); len(bad) > 0 {
		return drawn{}, fmt.Errorf("shared/pipeline has builders this tool has no step kind for: %s; add each to stepKinds in scripts/diagrams/pipelines.go", strings.Join(bad, ", "))
	}
	out := drawn{leftovers: leftoverDiagrams(root, t.modules)}
	d := newDrawer(t)
	for _, module := range t.modules {
		text, err := d.draw(module)
		if err != nil {
			return drawn{}, err
		}
		out.drawings = append(out.drawings, drawing{module: module, text: text})
	}
	return out, nil
}

func leftoverDiagrams(root string, modules []moduleName) []string {
	isModule := map[string]bool{}
	for _, m := range modules {
		isModule[string(m)] = true
	}
	var out []string
	for _, pattern := range []string{"*/" + diagramsFile, groupFolder + "/*/" + diagramsFile} {
		matches, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		for _, match := range matches {
			folder, _ := filepath.Rel(root, filepath.Dir(match))
			if !isModule[filepath.ToSlash(folder)] && generated(match) {
				out = append(out, filepath.ToSlash(folder)+"/"+diagramsFile)
			}
		}
	}
	sort.Strings(out)
	return out
}

func generated(path string) bool {
	text, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(text), generatedMark)
}

func load(ctx context.Context, root string) (*tree, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", root, err)
	}
	modules, err := findModules(abs)
	if err != nil {
		return nil, err
	}
	cfg := &packages.Config{
		Context: ctx,
		Dir:     abs,
		Tests:   true,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedTypes |
			packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedModule,
	}
	loaded, err := packages.Load(cfg, "./...")
	if err != nil && ctx.Err() != nil {
		return nil, errPastLoadLimit
	}
	if err != nil {
		return nil, fmt.Errorf("load the packages under %s: %w", root, err)
	}
	modulePath, err := mainModulePath(loaded, filepath.Join(abs, "go.mod"))
	if err != nil {
		return nil, err
	}
	t := &tree{modulePath: modulePath, modules: modules, prod: map[importPath]*packages.Package{}}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("load package %s: %w", pkg.ID, pkg.Errors[0])
		}
		switch {
		case strings.HasSuffix(pkg.ID, ".test"):
		case pkg.ID == pkg.PkgPath:
			t.prod[importPath(pkg.PkgPath)] = pkg
		case strings.Contains(pkg.ID, " ["):
			t.tests = append(t.tests, pkg)
		}
	}
	t.index()
	return t, nil
}

func (t *tree) index() {
	t.owner = map[importPath]moduleName{}
	t.prodBy = map[moduleName][]*packages.Package{}
	t.testsBy = map[moduleName][]*packages.Package{}
	for path, pkg := range t.prod {
		module := t.ownerOf(path)
		t.owner[path] = module
		t.prodBy[module] = append(t.prodBy[module], pkg)
	}
	for _, pkg := range t.tests {
		module := t.moduleOf(importPath(strings.TrimSuffix(pkg.PkgPath, "_test")))
		t.testsBy[module] = append(t.testsBy[module], pkg)
	}
	for _, pkgs := range t.prodBy {
		sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].PkgPath < pkgs[j].PkgPath })
	}
	for _, pkgs := range t.testsBy {
		sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].ID < pkgs[j].ID })
	}
}

func mainModulePath(loaded []*packages.Package, goMod string) (string, error) {
	for _, pkg := range loaded {
		if pkg.Module != nil && pkg.Module.Main && pkg.Module.Path != "" {
			return pkg.Module.Path, nil
		}
	}
	return "", fmt.Errorf("%s names no module", goMod)
}

func findModules(root string) ([]moduleName, error) {
	modules, err := modulesIn(root, "", notModules)
	if err != nil {
		return nil, err
	}
	grouped, err := groupModules(root)
	if err != nil {
		return nil, err
	}
	modules = append(modules, grouped...)
	sort.Slice(modules, func(i, j int) bool { return modules[i] < modules[j] })
	return modules, nil
}

func groupModules(root string) ([]moduleName, error) {
	if !isDir(filepath.Join(root, groupFolder)) {
		return nil, nil
	}
	return modulesIn(filepath.Join(root, groupFolder), groupFolder+"/", nil)
}

func modulesIn(dir, prefix string, skip map[string]bool) ([]moduleName, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", dir, err)
	}
	var modules []moduleName
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() && !skip[name] && !hidden(name) && isFile(filepath.Join(dir, name, name+".go")) {
			modules = append(modules, moduleName(prefix+name))
		}
	}
	return modules, nil
}

func hidden(name string) bool {
	return strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (t *tree) rel(pkg importPath) (string, bool) {
	return strings.CutPrefix(string(pkg), t.modulePath+"/")
}

func (t *tree) moduleOf(pkg importPath) moduleName {
	return t.owner[pkg]
}

func (t *tree) ownerOf(pkg importPath) moduleName {
	rel, ok := t.rel(pkg)
	if !ok {
		return ""
	}
	var best moduleName
	for _, m := range t.modules {
		if (rel == string(m) || strings.HasPrefix(rel, string(m)+"/")) && len(m) > len(best) {
			best = m
		}
	}
	return best
}

func (t *tree) pipelinePath() string {
	return t.modulePath + "/shared/pipeline"
}

func (t *tree) pipelineTypes() *types.Package {
	if pkg, ok := t.prod[importPath(t.pipelinePath())]; ok {
		return pkg.Types
	}
	return nil
}

func (t *tree) sharedName(pkg importPath) (string, bool) {
	rel, ok := t.rel(pkg)
	if !ok {
		return "", false
	}
	return strings.CutPrefix(rel, "shared/")
}

func (t *tree) prodOf(module moduleName) []*packages.Package {
	return t.prodBy[module]
}

func (t *tree) testPackagesOf(module moduleName) []*packages.Package {
	return t.testsBy[module]
}

type port struct {
	name  string
	iface *types.Interface
}

type concrete struct {
	name string
	typ  types.Type
}

func (t *tree) ports(module moduleName) []port {
	var out []port
	t.eachTypeName(module, func(rel string) bool { return partOf(module, rel) == "ports" }, func(qualified string, obj types.Object) {
		if iface, ok := portInterface(obj); ok {
			out = append(out, port{name: qualified, iface: iface})
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func (t *tree) concreteTypes(module moduleName, keep func(rel string) bool) []concrete {
	var out []concrete
	t.eachTypeName(module, keep, func(qualified string, obj types.Object) {
		if named, ok := concreteNamed(obj); ok {
			out = append(out, concrete{name: qualified, typ: named})
		}
	})
	return out
}

func (t *tree) eachTypeName(module moduleName, keep func(rel string) bool, visit func(qualified string, obj types.Object)) {
	for _, pkg := range t.prodOf(module) {
		if rel, _ := t.rel(importPath(pkg.PkgPath)); !keep(rel) {
			continue
		}
		scope := pkg.Types.Scope()
		for _, name := range scope.Names() {
			visit(pkg.Types.Name()+"."+name, scope.Lookup(name))
		}
	}
}

func portInterface(obj types.Object) (*types.Interface, bool) {
	name, ok := obj.(*types.TypeName)
	if !ok || !name.Exported() {
		return nil, false
	}
	if named, ok := name.Type().(*types.Named); ok && named.TypeParams().Len() > 0 {
		return nil, false
	}
	iface, ok := name.Type().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return nil, false
	}
	return iface, true
}

func concreteNamed(obj types.Object) (*types.Named, bool) {
	name, ok := obj.(*types.TypeName)
	if !ok || name.IsAlias() {
		return nil, false
	}
	named, ok := name.Type().(*types.Named)
	if !ok || named.TypeParams().Len() > 0 {
		return nil, false
	}
	if _, isIface := named.Underlying().(*types.Interface); isIface {
		return nil, false
	}
	return named, true
}

func fills(t types.Type, iface *types.Interface) bool {
	return types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface)
}

func productionImports(pkg *packages.Package) []importPath {
	var out []importPath
	for _, file := range pkg.Syntax {
		for _, spec := range file.Imports {
			out = append(out, importPath(strings.Trim(spec.Path.Value, `"`)))
		}
	}
	return out
}

func testFiles(pkg *packages.Package) []*ast.File {
	var out []*ast.File
	for i, file := range pkg.Syntax {
		if strings.HasSuffix(pkg.CompiledGoFiles[i], "_test.go") {
			out = append(out, file)
		}
	}
	return out
}
