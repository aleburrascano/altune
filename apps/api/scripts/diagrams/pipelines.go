package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

var (
	stepNameArg = map[string]int{"Start": 0, "Then": 1, "ThenPure": 1}
	stepInputAt = map[string]int{"Start": 1, "Then": 1, "ThenPure": 0}
)

type step struct {
	name  string
	takes string
	gives string
	key   string
}

type chain struct {
	title string
	steps []step
}

type pipelineCalls struct{ path string }

type pipelineFinder struct {
	views drawer
	calls pipelineCalls
}

func newPipelineFinder(views drawer) pipelineFinder {
	return pipelineFinder{views: views, calls: pipelineCalls{path: views.modulePath + "/shared/pipeline"}}
}

func (p pipelineCalls) isPipelineCall(info *types.Info, call *ast.CallExpr) (string, bool) {
	var id *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		id = fun.Sel
	case *ast.IndexExpr:
		if sel, ok := fun.X.(*ast.SelectorExpr); ok {
			id = sel.Sel
		}
	case *ast.IndexListExpr:
		if sel, ok := fun.X.(*ast.SelectorExpr); ok {
			id = sel.Sel
		}
	}
	if id == nil {
		return "", false
	}
	fn, ok := info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != p.path {
		return "", false
	}
	if _, known := stepNameArg[fn.Name()]; !known {
		return "", false
	}
	return fn.Name(), true
}

func qualifier(p *types.Package) string { return p.Name() }

func (f pipelineFinder) pipelines(module string) []string {
	tests := f.testReach(module)
	implementers := f.implementers(module)
	var chains []chain
	for _, pkg := range f.views.prodOf(module) {
		for _, file := range productionFiles(pkg) {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && fn.Body != nil {
					chains = append(chains, f.calls.chainsIn(pkg, fn)...)
				}
			}
		}
	}
	out := make([]string, 0, len(chains))
	for _, ch := range chains {
		out = append(out, renderChain(ch, tests, implementers))
	}
	return out
}

type chainScan struct {
	pipeline pipelineCalls
	info     *types.Info
	assigned map[types.Object]ast.Expr
	calls    []*ast.CallExpr
}

func (p pipelineCalls) chainsIn(pkg *packages.Package, fn *ast.FuncDecl) []chain {
	scan := &chainScan{pipeline: p, info: pkg.TypesInfo, assigned: map[types.Object]ast.Expr{}}
	ast.Inspect(fn.Body, scan.visit)
	fed := map[*ast.CallExpr]bool{}
	for _, call := range scan.calls {
		if prev := scan.previous(call); prev != nil {
			fed[prev] = true
		}
	}
	var out []chain
	for _, call := range scan.calls {
		if !fed[call] {
			out = append(out, chain{title: funcTitle(pkg, fn), steps: scan.stepsTo(call)})
		}
	}
	return out
}

func (s *chainScan) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		s.noteAssign(n)
	case *ast.CallExpr:
		if _, ok := s.pipeline.isPipelineCall(s.info, n); ok {
			s.calls = append(s.calls, n)
		}
	}
	return true
}

func (s *chainScan) noteAssign(n *ast.AssignStmt) {
	if len(n.Lhs) != len(n.Rhs) {
		return
	}
	for i, lhs := range n.Lhs {
		id, ok := lhs.(*ast.Ident)
		if !ok {
			continue
		}
		if obj := s.info.ObjectOf(id); obj != nil {
			s.assigned[obj] = n.Rhs[i]
		}
	}
}

func (s *chainScan) previous(call *ast.CallExpr) *ast.CallExpr {
	kind, _ := s.pipeline.isPipelineCall(s.info, call)
	if kind == "Start" || len(call.Args) == 0 {
		return nil
	}
	expr := ast.Unparen(call.Args[0])
	if id, ok := expr.(*ast.Ident); ok {
		expr = s.assigned[s.info.ObjectOf(id)]
	}
	prev, _ := expr.(*ast.CallExpr)
	return prev
}

func (s *chainScan) stepsTo(last *ast.CallExpr) []step {
	var steps []step
	for at := last; at != nil; at = s.previous(at) {
		steps = append([]step{s.pipeline.stepOf(s.info, at)}, steps...)
	}
	return steps
}

func funcTitle(pkg *packages.Package, fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return pkg.Types.Name() + "." + fn.Name.Name
	}
	recv := fn.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}
	name := "?"
	if id, ok := recv.(*ast.Ident); ok {
		name = id.Name
	}
	return pkg.Types.Name() + "." + name + "." + fn.Name.Name
}

func (p pipelineCalls) stepOf(info *types.Info, call *ast.CallExpr) step {
	kind, _ := p.isPipelineCall(info, call)
	s := step{name: "?", takes: "?", gives: "?"}
	at := stepNameArg[kind]
	if at+1 >= len(call.Args) {
		return s
	}
	if name, ok := stepName(call.Args[at]); ok {
		s.name = name
	}
	fnExpr := ast.Unparen(call.Args[at+1])
	if sig, ok := info.TypeOf(fnExpr).(*types.Signature); ok {
		s.takes, s.gives = signatureTypes(sig, stepInputAt[kind], s.takes)
	}
	s.key = stepKey(info, fnExpr)
	return s
}

func stepName(arg ast.Expr) (string, bool) {
	lit, ok := arg.(*ast.BasicLit)
	if !ok {
		return "", false
	}
	name, err := strconv.Unquote(lit.Value)
	return name, err == nil
}

func signatureTypes(sig *types.Signature, in int, unknown string) (string, string) {
	takes, gives := unknown, unknown
	if sig.Params().Len() > in {
		takes = types.TypeString(sig.Params().At(in).Type(), qualifier)
	}
	if sig.Results().Len() > 0 {
		gives = types.TypeString(sig.Results().At(0).Type(), qualifier)
	}
	return takes, gives
}

func stepIdent(fnExpr ast.Expr) *ast.Ident {
	switch e := fnExpr.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

func stepKey(info *types.Info, fnExpr ast.Expr) string {
	id := stepIdent(fnExpr)
	if id == nil {
		return ""
	}
	if fn, ok := info.Uses[id].(*types.Func); ok {
		return fn.Origin().FullName()
	}
	return ""
}

func (f pipelineFinder) implementers(module string) map[string][]string {
	out := map[string][]string{}
	all := f.views.concreteTypes(module, func(string) bool { return true })
	for _, p := range f.views.ports(module) {
		for i := range p.iface.NumMethods() {
			method := p.iface.Method(i)
			for _, t := range all {
				if !fills(t.typ, p.iface) {
					continue
				}
				obj, _, _ := types.LookupFieldOrMethod(t.typ, true, method.Pkg(), method.Name())
				if impl, ok := obj.(*types.Func); ok {
					out[method.FullName()] = append(out[method.FullName()], impl.FullName())
				}
			}
		}
	}
	return out
}

const runsAChain = "a pipeline chain is run"

type callGraph struct {
	pipeline pipelineCalls
	concrete []concrete
	impls    map[string][]string
	uses     map[string]map[string]bool
	builds   map[string]map[string]bool
}

func (g *callGraph) record(pkg *packages.Package, files []*ast.File) []string {
	var declared []string
	for _, file := range files {
		for _, decl := range file.Decls {
			if fn, key, ok := g.recordFunc(pkg.TypesInfo, decl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				declared = append(declared, key)
			}
		}
	}
	return declared
}

func (g *callGraph) recordFunc(info *types.Info, decl ast.Decl) (*ast.FuncDecl, string, bool) {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Body == nil {
		return nil, "", false
	}
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return nil, "", false
	}
	key := obj.FullName()
	g.uses[key], g.builds[key] = g.funcsUsed(info, fn.Body)
	return fn, key, true
}

func (g *callGraph) funcsUsed(info *types.Info, body *ast.BlockStmt) (map[string]bool, map[string]bool) {
	steps := g.pipeline.stepRefs(info, body)
	used, built := map[string]bool{}, map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		id, isIdent := n.(*ast.Ident)
		if !isIdent {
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
	return used, built
}

func (p pipelineCalls) stepRefs(info *types.Info, body *ast.BlockStmt) map[*ast.Ident]bool {
	refs := map[*ast.Ident]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if id := p.stepRefOf(info, n); id != nil {
			refs[id] = true
		}
		return true
	})
	return refs
}

func (p pipelineCalls) stepRefOf(info *types.Info, n ast.Node) *ast.Ident {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return nil
	}
	kind, ok := p.isPipelineCall(info, call)
	if at := stepNameArg[kind] + 1; ok && at < len(call.Args) {
		return stepIdent(ast.Unparen(call.Args[at]))
	}
	return nil
}

func (g *callGraph) funcsNamed(info *types.Info, id *ast.Ident) []string {
	f, ok := info.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	if f.Pkg() != nil && f.Pkg().Path() == g.pipeline.path && f.Name() == "Run" {
		return []string{runsAChain}
	}
	return append([]string{f.Origin().FullName()}, g.implementersOf(f)...)
}

func (g *callGraph) implementersOf(f *types.Func) []string {
	key := f.FullName()
	if impls, ok := g.impls[key]; ok {
		return impls
	}
	impls := g.methodsFilling(f)
	g.impls[key] = impls
	return impls
}

func (g *callGraph) methodsFilling(f *types.Func) []string {
	iface := interfaceOf(f)
	if iface == nil {
		return nil
	}
	var impls []string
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

func methodOf(t types.Type, iface *types.Interface, f *types.Func) (string, bool) {
	if !fills(t, iface) {
		return "", false
	}
	obj, _, _ := types.LookupFieldOrMethod(t, true, f.Pkg(), f.Name())
	impl, ok := obj.(*types.Func)
	if !ok {
		return "", false
	}
	return impl.FullName(), true
}

func (g *callGraph) reachedFrom(test string) map[string]bool {
	seen := map[string]bool{test: true}
	queue := []string{test}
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

func (g *callGraph) credited(test string) map[string]bool {
	seen := g.reachedFrom(test)
	if !seen[runsAChain] {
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

func (f pipelineFinder) testReach(module string) map[string][]string {
	g := &callGraph{
		pipeline: f.calls,
		concrete: f.views.concreteTypes(module, func(string) bool { return true }),
		impls:    map[string][]string{},
		uses:     map[string]map[string]bool{},
		builds:   map[string]map[string]bool{},
	}
	var tests []string
	for _, pkg := range f.views.testsOf(module) {
		tests = append(tests, g.record(pkg, testFiles(pkg))...)
	}
	for _, pkg := range f.views.prodOf(module) {
		g.record(pkg, productionFiles(pkg))
	}
	reach := map[string][]string{}
	for _, test := range tests {
		name := test[strings.LastIndex(test, ".")+1:]
		for key := range g.credited(test) {
			reach[key] = append(reach[key], name)
		}
	}
	return reach
}

func renderChain(ch chain, tests, implementers map[string][]string) string {
	m := newMermaid()
	if len(ch.steps) > 0 {
		m.edge("p0", "(( ))", `"`+ch.steps[0].takes+`"`, "p1", box(ch.steps[0].name))
	}
	for i := 1; i < len(ch.steps); i++ {
		m.edge(fmt.Sprintf("p%d", i), "", `"`+ch.steps[i-1].gives+`"`, fmt.Sprintf("p%d", i+1), box(ch.steps[i].name))
	}
	if n := len(ch.steps); n > 0 {
		m.edge(fmt.Sprintf("p%d", n), "", `"`+ch.steps[n-1].gives+`"`, fmt.Sprintf("p%d", n+1), "(( ))")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## Pipeline %s\n\n%s\n| Step | Takes | Gives | Tests |\n|---|---|---|---|\n", ch.title, m.block())
	for _, s := range ch.steps {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", s.name, s.takes, s.gives, testsOf(s, tests, implementers))
	}
	return b.String()
}

func testsOf(s step, tests, implementers map[string][]string) string {
	names := map[string]bool{}
	for _, key := range append([]string{s.key}, implementers[s.key]...) {
		for _, name := range tests[key] {
			names[name] = true
		}
	}
	if s.key == "" || len(names) == 0 {
		return "none"
	}
	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}
