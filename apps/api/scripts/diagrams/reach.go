package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

type funcKey string

func keyOf(f *types.Func) funcKey { return funcKey(f.FullName()) }

func literalKey(at token.Pos) funcKey {
	return funcKey(fmt.Sprintf("the function literal at %d", at))
}

type callGraph struct {
	pipeline  pipelinePackage
	concrete  []concrete
	impls     map[funcKey][]funcKey
	uses      map[funcKey]map[funcKey]bool
	builds    map[funcKey]map[funcKey]bool
	runsChain map[funcKey]bool
}

type testReach struct {
	graph       *callGraph
	portMethods map[funcKey]bool
	tests       map[funcKey][]string
}

func newTestReach(t *tree, pipeline pipelinePackage, module moduleName) testReach {
	g := &callGraph{
		pipeline:  pipeline,
		concrete:  t.concreteTypes(module, func(string) bool { return true }),
		impls:     map[funcKey][]funcKey{},
		uses:      map[funcKey]map[funcKey]bool{},
		builds:    map[funcKey]map[funcKey]bool{},
		runsChain: map[funcKey]bool{},
	}
	var tests []funcKey
	for _, pkg := range t.testPackagesOf(module) {
		tests = append(tests, g.record(pkg, testFiles(pkg))...)
	}
	for _, pkg := range t.prodOf(module) {
		g.record(pkg, pkg.Syntax)
	}
	reach := testReach{graph: g, portMethods: map[funcKey]bool{}, tests: map[funcKey][]string{}}
	for _, p := range t.ports(module) {
		for i := range p.iface.NumMethods() {
			reach.portMethods[keyOf(p.iface.Method(i))] = true
		}
	}
	for _, test := range tests {
		name := string(test[strings.LastIndex(string(test), ".")+1:])
		for key := range g.credited(test) {
			reach.tests[key] = append(reach.tests[key], name)
		}
	}
	return reach
}

func (r testReach) keysOf(s step) []funcKey {
	switch ref := s.ref.(type) {
	case funcRef:
		if r.portMethods[keyOf(ref.fn)] {
			return append([]funcKey{ref.key()}, r.graph.implementersOf(ref.fn)...)
		}
		return []funcKey{ref.key()}
	case literalRef:
		return []funcKey{ref.key()}
	}
	return nil
}

func (r testReach) namesFor(s step) string {
	keys := r.keysOf(s)
	names := map[string]bool{}
	for _, key := range keys {
		for _, name := range r.tests[key] {
			names[name] = true
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(slices.Sorted(maps.Keys(names)), ", ")
}

func (g *callGraph) record(pkg *packages.Package, files []*ast.File) []funcKey {
	var declared []funcKey
	for _, file := range files {
		for _, decl := range file.Decls {
			if fn, key, ok := g.recordFunc(pkg.TypesInfo, decl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				declared = append(declared, key)
			}
		}
	}
	return declared
}

func (g *callGraph) recordFunc(info *types.Info, decl ast.Decl) (*ast.FuncDecl, funcKey, bool) {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Body == nil {
		return nil, "", false
	}
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return nil, "", false
	}
	key := keyOf(obj)
	g.uses[key], g.builds[key], g.runsChain[key] = g.funcsUsed(info, fn.Body)
	return fn, key, true
}

func (g *callGraph) funcsUsed(info *types.Info, body *ast.BlockStmt) (map[funcKey]bool, map[funcKey]bool, bool) {
	steps, literals := g.stepRefs(info, body)
	used, built := map[funcKey]bool{}, map[funcKey]bool{}
	runs := false
	for _, key := range literals {
		built[key] = true
	}
	ast.Inspect(body, func(n ast.Node) bool {
		id, isIdent := n.(*ast.Ident)
		if !isIdent {
			return true
		}
		if g.runsAChain(info, id) {
			runs = true
			return true
		}
		into := used
		if steps[id] {
			into = built
		}
		for _, name := range g.funcsNamed(info, id) {
			into[name] = true
		}
		return true
	})
	return used, built, runs
}

func (g *callGraph) stepRefs(info *types.Info, body *ast.BlockStmt) (map[*ast.Ident]bool, []funcKey) {
	refs := map[*ast.Ident]bool{}
	var literals []funcKey
	ast.Inspect(body, func(n ast.Node) bool {
		switch ref := g.stepRefOf(info, n).(type) {
		case *ast.FuncLit:
			literals = append(literals, literalKey(ref.Pos()))
		case ast.Expr:
			if id := stepIdent(ref); id != nil {
				refs[id] = true
			}
		}
		return true
	})
	return refs, literals
}

func (g *callGraph) stepRefOf(info *types.Info, n ast.Node) ast.Expr {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return nil
	}
	kind, ok := g.pipeline.stepKindOf(info, call)
	if at := kind.funcArg(); ok && at < len(call.Args) {
		return ast.Unparen(call.Args[at])
	}
	return nil
}

func (g *callGraph) runsAChain(info *types.Info, id *ast.Ident) bool {
	f, ok := info.Uses[id].(*types.Func)
	return ok && f.Pkg() != nil && f.Pkg().Path() == g.pipeline.path && f.Name() == "Run"
}

func (g *callGraph) funcsNamed(info *types.Info, id *ast.Ident) []funcKey {
	f, ok := info.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	return append([]funcKey{keyOf(f.Origin())}, g.implementersOf(f)...)
}

func (g *callGraph) implementersOf(f *types.Func) []funcKey {
	key := keyOf(f)
	if impls, ok := g.impls[key]; ok {
		return impls
	}
	impls := g.methodsFilling(f)
	g.impls[key] = impls
	return impls
}

func (g *callGraph) methodsFilling(f *types.Func) []funcKey {
	iface := interfaceOf(f)
	if iface == nil {
		return nil
	}
	var impls []funcKey
	for _, t := range g.concrete {
		if impl, ok := methodOf(t.typ, iface, f); ok {
			impls = append(impls, impl)
		}
	}
	return impls
}

func interfaceOf(f *types.Func) *types.Interface {
	sig, ok := f.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return nil
	}
	iface, _ := sig.Recv().Type().Underlying().(*types.Interface)
	return iface
}

func methodOf(t types.Type, iface *types.Interface, f *types.Func) (funcKey, bool) {
	if !fills(t, iface) {
		return "", false
	}
	obj, _, _ := types.LookupFieldOrMethod(t, true, f.Pkg(), f.Name())
	impl, ok := obj.(*types.Func)
	if !ok {
		return "", false
	}
	return keyOf(impl), true
}

func (g *callGraph) reachedFrom(test funcKey) map[funcKey]bool {
	seen := map[funcKey]bool{test: true}
	queue := []funcKey{test}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for used := range g.uses[at] {
			if seen[used] {
				continue
			}
			seen[used] = true
			if _, declared := g.uses[used]; declared {
				queue = append(queue, used)
			}
		}
	}
	return seen
}

func (g *callGraph) credited(test funcKey) map[funcKey]bool {
	seen := g.reachedFrom(test)
	if !g.runsAChainFrom(seen) {
		return seen
	}
	credited := maps.Clone(seen)
	for at := range seen {
		for step := range g.builds[at] {
			credited[step] = true
		}
	}
	return credited
}

func (g *callGraph) runsAChainFrom(seen map[funcKey]bool) bool {
	for at := range seen {
		if g.runsChain[at] {
			return true
		}
	}
	return false
}
