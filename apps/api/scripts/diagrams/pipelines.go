package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const unknownType = "?"

type stepKind struct {
	nameArg int
	inputAt int
	starts  bool
}

func (k stepKind) funcArg() int { return k.nameArg + 1 }

var stepKinds = map[string]stepKind{
	"Start":    {nameArg: 0, inputAt: 1, starts: true},
	"Then":     {nameArg: 1, inputAt: 1},
	"ThenPure": {nameArg: 1, inputAt: 0},
}

type step struct {
	name  string
	takes string
	gives string
	ref   stepRef
}

type stepRef interface{ key() funcKey }

type funcRef struct{ fn *types.Func }

func (r funcRef) key() funcKey { return keyOf(r.fn.Origin()) }

type literalRef struct{ at token.Pos }

func (r literalRef) key() funcKey { return literalKey(r.at) }

type chain struct {
	title string
	steps []step
}

type pipelinePackage struct{ path string }

func (p pipelinePackage) holdsChain(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == p.path && named.Obj().Name() == "Chain"
}

type pipelineFinder struct {
	tree     *tree
	pipeline pipelinePackage
}

func newPipelineFinder(t *tree) pipelineFinder {
	return pipelineFinder{tree: t, pipeline: pipelinePackage{path: t.pipelinePath()}}
}

func builderIdent(call *ast.CallExpr) *ast.Ident {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		return fun.Sel
	case *ast.IndexExpr:
		if sel, ok := fun.X.(*ast.SelectorExpr); ok {
			return sel.Sel
		}
	case *ast.IndexListExpr:
		if sel, ok := fun.X.(*ast.SelectorExpr); ok {
			return sel.Sel
		}
	}
	return nil
}

func (p pipelinePackage) stepKindOf(info *types.Info, call *ast.CallExpr) (stepKind, bool) {
	id := builderIdent(call)
	if id == nil {
		return stepKind{}, false
	}
	return p.builderOf(info, id)
}

func (p pipelinePackage) builderOf(info *types.Info, id *ast.Ident) (stepKind, bool) {
	fn, ok := info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != p.path {
		return stepKind{}, false
	}
	kind, known := stepKinds[fn.Name()]
	return kind, known
}

func qualifier(p *types.Package) string { return p.Name() }

func builderMismatches(pipeline *types.Package) []string {
	if pipeline == nil {
		return nil
	}
	var bad []string
	scope := pipeline.Scope()
	for _, name := range scope.Names() {
		fn, ok := scope.Lookup(name).(*types.Func)
		if !ok || !fn.Exported() || !returnsChain(fn) {
			continue
		}
		if kind, known := stepKinds[name]; !known || !kind.fits(fn.Signature()) {
			bad = append(bad, pipeline.Name()+"."+name)
		}
	}
	return bad
}

func returnsChain(fn *types.Func) bool {
	results := fn.Signature().Results()
	return results.Len() == 1 && isChain(results.At(0).Type(), fn.Pkg())
}

func isChain(t types.Type, pipeline *types.Package) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() == pipeline && named.Obj().Name() == "Chain"
}

func (k stepKind) fits(sig *types.Signature) bool {
	params := sig.Params()
	if params.Len() != k.funcArg()+1 || params.At(k.nameArg).Type().String() != "string" {
		return false
	}
	if k.starts == (params.Len() > 0 && isChain(params.At(0).Type(), params.At(0).Pkg())) {
		return false
	}
	step, ok := params.At(k.funcArg()).Type().(*types.Signature)
	if !ok || step.Params().Len() != k.inputAt+1 {
		return false
	}
	return k.inputAt == 0 || step.Params().At(0).Type().String() == "context.Context"
}

func (f pipelineFinder) pipelines(module moduleName) ([]pipelineView, error) {
	var chains []chain
	for _, pkg := range f.tree.prodOf(module) {
		found, err := f.pipeline.chainsInPackage(pkg)
		if err != nil {
			return nil, err
		}
		chains = append(chains, found...)
	}
	if len(chains) == 0 {
		return nil, nil
	}
	reach := newTestReach(f.tree, f.pipeline, module)
	out := make([]pipelineView, 0, len(chains))
	for _, ch := range chains {
		out = append(out, renderChain(ch, reach))
	}
	return out, nil
}

func (p pipelinePackage) chainsInPackage(pkg *packages.Package) ([]chain, error) {
	var out []chain
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			found, err := p.chainsInDecl(pkg, decl)
			if err != nil {
				return nil, err
			}
			out = append(out, found...)
		}
	}
	return out, nil
}

func (p pipelinePackage) chainsInDecl(pkg *packages.Package, decl ast.Decl) ([]chain, error) {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok {
		return nil, p.builderOutside(pkg, decl)
	}
	if fn.Body == nil {
		return nil, nil
	}
	return p.chainsIn(pkg, fn)
}

func (p pipelinePackage) builderOutside(pkg *packages.Package, decl ast.Decl) error {
	var err error
	ast.Inspect(decl, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if _, builder := p.builderOf(pkg.TypesInfo, id); ok && builder {
			err = fmt.Errorf("%s: the shared/pipeline builder %s is named outside any function, so the chain it builds is never drawn; build the chain inside a function", pkg.Fset.Position(id.Pos()), id.Name)
		}
		return err == nil
	})
	return err
}

type assignment struct {
	end  token.Pos
	expr ast.Expr
}

type write struct {
	plain bool
	list  ast.Node
	end   token.Pos
	value ast.Expr
}

type chainScan struct {
	pipeline pipelinePackage
	info     *types.Info
	fset     *token.FileSet
	assigned map[types.Object][]assignment
	lists    map[types.Object]ast.Node
	literals map[types.Object]ast.Node
	calls    []*ast.CallExpr
	called   map[*ast.Ident]bool
	open     []ast.Node
	err      error
	stray    error
}

func (p pipelinePackage) chainsIn(pkg *packages.Package, fn *ast.FuncDecl) ([]chain, error) {
	scan := &chainScan{pipeline: p, info: pkg.TypesInfo, fset: pkg.Fset, assigned: map[types.Object][]assignment{}, lists: map[types.Object]ast.Node{}, literals: map[types.Object]ast.Node{}, called: map[*ast.Ident]bool{}}
	ast.Inspect(fn.Body, scan.visit)
	if len(scan.calls) == 0 {
		return nil, scan.stray
	}
	fed := map[*ast.CallExpr]bool{}
	for _, call := range scan.calls {
		if prev := scan.previous(call); prev != nil {
			fed[prev] = true
		}
	}
	if scan.err == nil {
		scan.err = scan.stray
	}
	if scan.err != nil {
		return nil, scan.err
	}
	var out []chain
	for _, call := range scan.calls {
		if !fed[call] {
			out = append(out, chain{title: funcTitle(pkg, fn), steps: scan.stepsTo(call)})
		}
	}
	return out, nil
}

func (s *chainScan) visit(n ast.Node) bool {
	if n == nil {
		s.open = s.open[:len(s.open)-1]
		return true
	}
	s.open = append(s.open, n)
	switch n := n.(type) {
	case *ast.LabeledStmt:
		s.fail(n.Pos(), "this function has the label %s, so a goto may run its statements again or skip them, and the steps of its chains cannot be read; build the chain in a function with no label", n.Label.Name)
	case *ast.Ident:
		s.checkBuilder(n)
		if obj, ok := s.info.ObjectOf(n).(*types.Var); ok && !obj.IsField() && s.pipeline.holdsChain(obj.Type()) {
			s.checkName(n, obj)
		}
	case *ast.CallExpr:
		if _, ok := s.pipeline.stepKindOf(s.info, n); ok {
			s.calls = append(s.calls, n)
			s.called[builderIdent(n)] = true
			s.checkUse("that " + types.ExprString(n.Fun) + " builds")
		}
	}
	return true
}

func (s *chainScan) checkBuilder(id *ast.Ident) {
	if _, builder := s.pipeline.builderOf(s.info, id); builder && !s.called[id] && s.stray == nil {
		s.stray = fmt.Errorf("%s: the shared/pipeline builder %s is named here without a call at once, so the steps it adds cannot be read; call pipeline.%s(...) where the chain is built", s.fset.Position(id.Pos()), id.Name, id.Name)
	}
}

func (s *chainScan) parentAt() int {
	at := len(s.open) - 2
	for isParen(s.open[at]) {
		at--
	}
	return at
}

func isParen(n ast.Node) bool {
	_, ok := n.(*ast.ParenExpr)
	return ok
}

func isList(n ast.Node) bool {
	switch n.(type) {
	case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
		return true
	}
	return false
}

func indexOf(exprs []ast.Expr, n ast.Node) int {
	return slices.IndexFunc(exprs, func(e ast.Expr) bool { return e == n })
}

func valueAt(values []ast.Expr, i int) ast.Expr {
	if i < len(values) {
		return values[i]
	}
	return nil
}

func (s *chainScan) innerLiteral() ast.Node {
	for _, n := range slices.Backward(s.open) {
		if _, ok := n.(*ast.FuncLit); ok {
			return n
		}
	}
	return nil
}

func (s *chainScan) checkName(id *ast.Ident, obj *types.Var) {
	at := s.parentAt()
	switch p := s.open[at].(type) {
	case *ast.Field:
		s.literals[obj] = s.innerLiteral()
		return
	case *ast.AssignStmt:
		if i := indexOf(p.Lhs, s.open[at+1]); i >= 0 {
			s.noteWrite(id, obj, write{plain: len(p.Lhs) == len(p.Rhs), list: s.open[at-1], end: p.End(), value: valueAt(p.Rhs, i)})
			return
		}
	case *ast.ValueSpec:
		if i := slices.Index(p.Names, id); i >= 0 {
			s.noteWrite(id, obj, write{plain: len(p.Values) == 0 || len(p.Values) == len(p.Names), list: s.open[at-3], end: p.End(), value: valueAt(p.Values, i)})
			return
		}
	}
	if s.innerLiteral() != s.literals[obj] {
		s.fail(id.Pos(), "a function literal reads the chain %s, which it does not declare, so the steps the chain holds when the literal runs cannot be read; build the chain inside the literal, or give it to no literal", id.Name)
		return
	}
	s.checkUse(id.Name)
}

func (s *chainScan) noteWrite(id *ast.Ident, obj *types.Var, w write) {
	if s.info.Defs[id] != nil && isList(w.list) {
		s.lists[obj] = w.list
		s.literals[obj] = s.innerLiteral()
	}
	if !w.plain || s.lists[obj] != w.list {
		s.fail(id.Pos(), "the chain %s is given a value inside a branch, a loop or a function literal, or by a statement that is no plain :=, = or var in the statement list that declares it, so the code may give it that value any number of times or none; give the chain each step in the statement list that declares it", id.Name)
		return
	}
	if w.value != nil {
		s.assigned[obj] = append(s.assigned[obj], assignment{end: w.end, expr: w.value})
	}
}

func (s *chainScan) checkUse(name string) {
	at := s.parentAt()
	if !s.carries(s.open[at], s.open[at+1]) {
		s.fail(s.open[len(s.open)-1].Pos(), "the chain %s goes into %s, which is no shared/pipeline step, plain :=, = or var, return, composite literal or value method, so the diagram cannot follow it; pass the chain only from step to step, through a variable or out by return", name, describe(s.open[at]))
	}
}

func describe(n ast.Node) string {
	if e, ok := n.(ast.Expr); ok {
		return types.ExprString(e)
	}
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
}

func (s *chainScan) carries(parent, child ast.Node) bool {
	switch p := parent.(type) {
	case *ast.CallExpr:
		_, step := s.pipeline.stepKindOf(s.info, p)
		return step && p.Args[0] == child
	case *ast.AssignStmt:
		return len(p.Lhs) == len(p.Rhs) && indexOf(p.Rhs, child) >= 0
	case *ast.ValueSpec:
		return len(p.Values) == len(p.Names) && indexOf(p.Values, child) >= 0
	case *ast.KeyValueExpr:
		return p.Value == child
	case *ast.SelectorExpr:
		return p.X == child && s.valueMethod(p)
	case *ast.ReturnStmt, *ast.CompositeLit:
		return true
	}
	return false
}

func (s *chainScan) valueMethod(sel *ast.SelectorExpr) bool {
	selection, ok := s.info.Selections[sel]
	if !ok {
		return false
	}
	fn, ok := selection.Obj().(*types.Func)
	if !ok {
		return false
	}
	_, pointer := fn.Signature().Recv().Type().(*types.Pointer)
	return !pointer
}

func (s *chainScan) valueBefore(id *ast.Ident) ast.Expr {
	var latest assignment
	for _, a := range s.assigned[s.info.ObjectOf(id)] {
		if a.end <= id.Pos() && a.end > latest.end {
			latest = a
		}
	}
	return latest.expr
}

func (s *chainScan) callBehind(expr ast.Expr) *ast.CallExpr {
	for expr != nil {
		switch e := ast.Unparen(expr).(type) {
		case *ast.CallExpr:
			if _, ok := s.pipeline.stepKindOf(s.info, e); ok {
				return e
			}
			s.fail(e.Pos(), "a chain goes through %s, a call that is no shared/pipeline step, so the steps before it cannot be read; pass the chain from step to step, or through a variable", types.ExprString(e.Fun))
			return nil
		case *ast.Ident:
			expr = s.valueOf(e)
		default:
			s.fail(e.Pos(), "a step takes its chain from %s, which is neither a shared/pipeline step nor a chain variable this function gives a value, so the steps before it cannot be read; pass the chain from step to step, or through a variable", types.ExprString(e))
			return nil
		}
	}
	return nil
}

func (s *chainScan) valueOf(id *ast.Ident) ast.Expr {
	value := s.valueBefore(id)
	if value == nil {
		s.fail(id.Pos(), "the chain %s has no value this function gives it before this step, such as a parameter, so the steps before it cannot be read; build the chain where it starts", id.Name)
	}
	return value
}

func (s *chainScan) fail(at token.Pos, format string, args ...any) {
	if s.err == nil {
		s.err = fmt.Errorf("%s: "+format, append([]any{s.fset.Position(at)}, args...)...)
	}
}

func (s *chainScan) previous(call *ast.CallExpr) *ast.CallExpr {
	kind, _ := s.pipeline.stepKindOf(s.info, call)
	if kind.starts || len(call.Args) == 0 {
		return nil
	}
	return s.callBehind(call.Args[0])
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
	name := unknownType
	if id, ok := recv.(*ast.Ident); ok {
		name = id.Name
	}
	return pkg.Types.Name() + "." + name + "." + fn.Name.Name
}

func (p pipelinePackage) stepOf(info *types.Info, call *ast.CallExpr) step {
	kind, _ := p.stepKindOf(info, call)
	s := step{name: unknownType, takes: unknownType, gives: unknownType}
	if kind.funcArg() >= len(call.Args) {
		return s
	}
	if name, ok := stepName(call.Args[kind.nameArg]); ok {
		s.name = name
	}
	fnExpr := ast.Unparen(call.Args[kind.funcArg()])
	if sig, ok := info.TypeOf(fnExpr).(*types.Signature); ok {
		s.takes, s.gives = signatureTypes(sig, kind.inputAt)
	}
	s.ref = refOf(info, fnExpr)
	return s
}

func refOf(info *types.Info, fnExpr ast.Expr) stepRef {
	if lit, ok := fnExpr.(*ast.FuncLit); ok {
		return literalRef{at: lit.Pos()}
	}
	if fn := stepFunc(info, fnExpr); fn != nil {
		return funcRef{fn: fn}
	}
	return nil
}

func stepName(arg ast.Expr) (string, bool) {
	lit, ok := arg.(*ast.BasicLit)
	if !ok {
		return "", false
	}
	name, err := strconv.Unquote(lit.Value)
	return name, err == nil
}

func signatureTypes(sig *types.Signature, in int) (string, string) {
	takes, gives := unknownType, unknownType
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

func stepFunc(info *types.Info, fnExpr ast.Expr) *types.Func {
	id := stepIdent(fnExpr)
	if id == nil {
		return nil
	}
	fn, _ := info.Uses[id].(*types.Func)
	return fn
}

type pipelineView struct {
	title string
	body  string
}

func stepNode(at int, s step) node {
	return node{id: fmt.Sprintf("p%d", at), label: s.name}
}

func endNode(at int) node {
	return node{id: fmt.Sprintf("p%d", at), shape: endShape}
}

func renderChain(ch chain, reach testReach) pipelineView {
	f := newFlowchart()
	n := len(ch.steps)
	if n > 0 {
		f.link(edge{from: endNode(0), to: stepNode(1, ch.steps[0]), label: ch.steps[0].takes})
	}
	for i := 1; i < n; i++ {
		f.link(edge{from: stepNode(i, ch.steps[i-1]), to: stepNode(i+1, ch.steps[i]), label: ch.steps[i-1].gives})
	}
	if n > 0 {
		f.link(edge{from: stepNode(n, ch.steps[n-1]), to: endNode(n + 1), label: ch.steps[n-1].gives})
	}
	t := table{header: []string{"Step", "Takes", "Gives", "Tests"}}
	for _, s := range ch.steps {
		t.rows = append(t.rows, []string{s.name, s.takes, s.gives, reach.namesFor(s)})
	}
	return pipelineView{title: ch.title, body: f.text() + t.text()}
}
