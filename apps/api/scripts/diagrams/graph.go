package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

var notModules = map[string]bool{"cmd": true, "checks": true, "deploy": true, "migrations": true, "scripts": true, "shared": true}

const groupFolder = "platform"

type code struct {
	modulePath string
	modules    []string
	prod       map[string]*packages.Package
	tests      []*packages.Package
}

type drawing struct {
	module string
	text   string
}

func drawAll(ctx context.Context, root string) ([]drawing, error) {
	c, err := load(ctx, root)
	if err != nil {
		return nil, err
	}
	out := make([]drawing, 0, len(c.modules))
	for _, module := range c.modules {
		out = append(out, drawing{module: module, text: drawer{c}.draw(module)})
	}
	return out, nil
}

func load(ctx context.Context, root string) (*code, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", root, err)
	}
	modulePath, err := readModulePath(filepath.Join(abs, "go.mod"))
	if err != nil {
		return nil, err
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
			packages.NeedSyntax | packages.NeedTypesInfo,
	}
	loaded, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, fmt.Errorf("load the packages under %s: %w", root, err)
	}
	c := &code{modulePath: modulePath, modules: modules, prod: map[string]*packages.Package{}}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("load package %s: %w", pkg.ID, pkg.Errors[0])
		}
		switch {
		case strings.HasSuffix(pkg.ID, ".test"):
		case pkg.ID == pkg.PkgPath:
			c.prod[pkg.PkgPath] = pkg
		case strings.Contains(pkg.ID, " ["):
			c.tests = append(c.tests, pkg)
		}
	}
	return c, nil
}

func readModulePath(goMod string) (string, error) {
	text, err := os.ReadFile(goMod)
	if err != nil {
		return "", fmt.Errorf("read the module path: %w", err)
	}
	for line := range strings.Lines(string(text)) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(path), nil
		}
	}
	return "", errors.New("go.mod names no module")
}

func findModules(root string) ([]string, error) {
	modules, err := modulesIn(root, "")
	if err != nil {
		return nil, err
	}
	grouped, err := groupModules(root)
	if err != nil {
		return nil, err
	}
	modules = append(modules, grouped...)
	sort.Strings(modules)
	return modules, nil
}

func groupModules(root string) ([]string, error) {
	if !isDir(filepath.Join(root, groupFolder)) {
		return nil, nil
	}
	return modulesIn(filepath.Join(root, groupFolder), groupFolder+"/")
}

func modulesIn(dir, rel string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", dir, err)
	}
	var modules []string
	for _, e := range entries {
		if e.IsDir() && maybeModule(e.Name(), rel == "") && isFile(filepath.Join(dir, e.Name(), e.Name()+".go")) {
			modules = append(modules, rel+e.Name())
		}
	}
	return modules, nil
}

func maybeModule(name string, atRoot bool) bool {
	return !strings.HasPrefix(name, "_") && !strings.HasPrefix(name, ".") && (!atRoot || !notModules[name])
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (c *code) rel(pkgPath string) (string, bool) {
	return strings.CutPrefix(pkgPath, c.modulePath+"/")
}

func (c *code) moduleOf(pkgPath string) string {
	rel, ok := c.rel(pkgPath)
	if !ok {
		return ""
	}
	best := ""
	for _, m := range c.modules {
		if (rel == m || strings.HasPrefix(rel, m+"/")) && len(m) > len(best) {
			best = m
		}
	}
	return best
}

func (c *code) sharedName(pkgPath string) (string, bool) {
	rel, ok := c.rel(pkgPath)
	if !ok {
		return "", false
	}
	return strings.CutPrefix(rel, "shared/")
}

func (c *code) prodOf(module string) []*packages.Package {
	var out []*packages.Package
	for path, pkg := range c.prod {
		if c.moduleOf(path) == module {
			out = append(out, pkg)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PkgPath < out[j].PkgPath })
	return out
}

func (c *code) testsOf(module string) []*packages.Package {
	var out []*packages.Package
	for _, pkg := range c.tests {
		if c.moduleOf(strings.TrimSuffix(pkg.PkgPath, "_test")) == module {
			out = append(out, pkg)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

type importLine struct {
	from string
	to   string
}

func productionImports(pkg *packages.Package) []importLine {
	var out []importLine
	for i, file := range pkg.Syntax {
		if strings.HasSuffix(pkg.CompiledGoFiles[i], "_test.go") {
			continue
		}
		for _, spec := range file.Imports {
			out = append(out, importLine{from: pkg.PkgPath, to: strings.Trim(spec.Path.Value, `"`)})
		}
	}
	return out
}

func productionFiles(pkg *packages.Package) []*ast.File {
	var out []*ast.File
	for i, file := range pkg.Syntax {
		if !strings.HasSuffix(pkg.CompiledGoFiles[i], "_test.go") {
			out = append(out, file)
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
