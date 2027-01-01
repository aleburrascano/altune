package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const usage = `usage: go run ./scripts/lintstates [--list] <dir>
  finds every place under dir that moves a state. A transition is a function that takes a value of an enum type named ...Event and returns a value of the type of another of its inputs, the state it moves.
  A transition is fine when it ranges over a package-level table whose rows have from, event, guard and to fields and no row's guard is a func literal, else broken.
  It exits 1 when a transition in a module is broken. One in a folder that holds no module (shared, cmd, checks, deploy, migrations, scripts, _rules) is not sure and never fails.
  --list also prints each scattered field, an enum field that two or more functions set to one of its constants, by assignment or by a keyed field of a literal, where at least one sets it by assignment, as not sure: only a reader can tell a moved state from a worked-out value. It exits 0.
  It cannot see a state passed through a call argument, such as publish(StatusUp), a state set from a variable, or whether the transition sets the data of the row's to case and keeps the state when no row matches: those are for review.`

var skippedDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true}

var integerKinds = map[string]bool{
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "string": true,
}

var tableFields = []string{"from", "event", "guard", "to"}

var notModules = map[string]bool{"shared": true, "cmd": true, "checks": true, "deploy": true, "migrations": true, "scripts": true, "_rules": true}

type verdict string

const (
	fine    verdict = "fine"
	broken  verdict = "broken"
	notSure verdict = "not sure"
)

type place struct {
	path    string
	line    int
	kind    string
	name    string
	verdict verdict
	reason  string
}

type pkg struct {
	rel     string
	fset    *token.FileSet
	files   map[string]*ast.File
	enums   map[string]bool
	consts  map[string]string
	tables  map[string]bool
	lambdas map[string]token.Pos
}

type setter struct {
	pos      token.Pos
	path     string
	funcs    map[string]bool
	assigned bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func parseArgs(args []string) (dir string, list, ok bool) {
	var dirs []string
	for _, arg := range args {
		switch {
		case arg == "--list":
			list = true
		case strings.HasPrefix(arg, "-"):
			return "", false, false
		default:
			dirs = append(dirs, arg)
		}
	}
	if len(dirs) != 1 {
		return "", false, false
	}
	return dirs[0], list, true
}

func run(args []string, stdout, stderr io.Writer) int {
	dir, list, ok := parseArgs(args)
	if !ok {
		say(stderr, "%s\n", usage)
		return 2
	}
	pkgs, err := load(dir)
	if err != nil {
		say(stderr, "lintstates: %v\n", err)
		return 2
	}
	places := find(pkgs)
	failing := 0
	for _, p := range places {
		if p.verdict == broken {
			failing++
		}
		if list || p.verdict == broken {
			say(stdout, "%s:%d: %s %s: %s, %s\n", p.path, p.line, p.kind, p.name, p.verdict, p.reason)
		}
	}
	say(stdout, "state-moving places: %d, broken in modules: %d\n", len(places), failing)
	if failing > 0 && !list {
		say(stdout, "move each state through one core function that looks the move up in a declared table of from, event, named guard and to (vault: Module shape, \"Can this mistake be written?\" row 2)\n")
		return 1
	}
	return 0
}

func load(root string) (map[string]*pkg, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("eval symlinks: %w", err)
	}
	pkgs := map[string]*pkg{}
	err = filepath.WalkDir(resolved, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != resolved && skippedDirs[d.Name()] {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		return addFile(pkgs, resolved, path)
	})
	if err != nil {
		return nil, fmt.Errorf("walk directory: %w", err)
	}
	for _, p := range pkgs {
		p.collect()
	}
	return pkgs, nil
}

func addFile(pkgs map[string]*pkg, root, path string) error {
	rel, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("relative path: %w", err)
	}
	p, ok := pkgs[rel]
	if !ok {
		p = &pkg{rel: filepath.ToSlash(rel), fset: token.NewFileSet(), files: map[string]*ast.File{}, enums: map[string]bool{}, consts: map[string]string{}, tables: map[string]bool{}, lambdas: map[string]token.Pos{}}
		pkgs[rel] = p
	}
	file, err := parser.ParseFile(p.fset, path, nil, 0)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	p.files[path] = file
	return nil
}

func (p *pkg) genDecls(tok token.Token) []*ast.GenDecl {
	var out []*ast.GenDecl
	for _, file := range p.files {
		for _, decl := range file.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == tok {
				out = append(out, gen)
			}
		}
	}
	return out
}

func (p *pkg) collect() {
	basic := map[string]bool{}
	structs := map[string]*ast.StructType{}
	for _, gen := range p.genDecls(token.TYPE) {
		collectTypes(gen, basic, structs)
	}
	counts := map[string]int{}
	for _, gen := range p.genDecls(token.CONST) {
		p.collectConsts(gen, counts)
	}
	for name := range basic {
		p.enums[name] = counts[name] >= 2
	}
	for name, typ := range p.consts {
		if !p.enums[typ] {
			delete(p.consts, name)
		}
	}
	for _, gen := range p.genDecls(token.VAR) {
		p.collectTables(gen, structs)
	}
}

func collectTypes(gen *ast.GenDecl, basic map[string]bool, structs map[string]*ast.StructType) {
	for _, spec := range gen.Specs {
		ts := spec.(*ast.TypeSpec)
		if id, ok := ts.Type.(*ast.Ident); ok && integerKinds[id.Name] {
			basic[ts.Name.Name] = true
		}
		if st, ok := ts.Type.(*ast.StructType); ok {
			structs[ts.Name.Name] = st
		}
	}
}

func (p *pkg) collectConsts(gen *ast.GenDecl, counts map[string]int) {
	typ := ""
	for _, spec := range gen.Specs {
		vs := spec.(*ast.ValueSpec)
		if vs.Type != nil {
			typ = identName(vs.Type)
		}
		if vs.Type == nil && len(vs.Values) > 0 {
			typ = ""
		}
		for _, n := range vs.Names {
			if typ != "" {
				p.consts[n.Name] = typ
				counts[typ]++
			}
		}
	}
}

func (p *pkg) collectTables(gen *ast.GenDecl, structs map[string]*ast.StructType) {
	for _, spec := range gen.Specs {
		vs := spec.(*ast.ValueSpec)
		for i, value := range vs.Values {
			if i < len(vs.Names) {
				p.addTable(vs.Names[i].Name, value, structs)
			}
		}
	}
}

func (p *pkg) addTable(name string, value ast.Expr, structs map[string]*ast.StructType) {
	lit, ok := value.(*ast.CompositeLit)
	if !ok {
		return
	}
	rows, ok := lit.Type.(*ast.ArrayType)
	if !ok || !hasTableFields(structOf(rows.Elt, structs)) {
		return
	}
	p.tables[name] = true
	if pos := guardLambda(lit); pos.IsValid() {
		p.lambdas[name] = pos
	}
}

func structOf(elt ast.Expr, structs map[string]*ast.StructType) *ast.StructType {
	if st, ok := elt.(*ast.StructType); ok {
		return st
	}
	if id, ok := elt.(*ast.Ident); ok && id.Name != "_" {
		return structs[id.Name]
	}
	return nil
}

func hasTableFields(st *ast.StructType) bool {
	if st == nil {
		return false
	}
	have := map[string]bool{}
	for _, f := range st.Fields.List {
		for _, n := range f.Names {
			have[strings.ToLower(n.Name)] = true
		}
	}
	for _, want := range tableFields {
		if !have[want] {
			return false
		}
	}
	return true
}

func guardLambda(lit *ast.CompositeLit) token.Pos {
	var found token.Pos
	ast.Inspect(lit, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok && !found.IsValid() {
			found = n.Pos()
		}
		return !found.IsValid()
	})
	return found
}

func identName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return identName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

func importedPkg(file *ast.File, pkgs map[string]*pkg, qualifier string) *pkg {
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == qualifier {
			return pkgAt(pkgs, path)
		}
	}
	return nil
}

func pkgAt(pkgs map[string]*pkg, importPath string) *pkg {
	for _, p := range pkgs {
		if p.rel != "." && (importPath == p.rel || strings.HasSuffix(importPath, "/"+p.rel)) {
			return p
		}
	}
	return nil
}

func (p *pkg) owner(e ast.Expr, file *ast.File, pkgs map[string]*pkg) (*pkg, string) {
	if star, ok := e.(*ast.StarExpr); ok {
		e = star.X
	}
	if id, ok := e.(*ast.Ident); ok {
		return p, id.Name
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	q, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil, ""
	}
	return importedPkg(file, pkgs, q.Name), sel.Sel.Name
}

func (p *pkg) isEnum(e ast.Expr, file *ast.File, pkgs map[string]*pkg) bool {
	other, name := p.owner(e, file, pkgs)
	return other != nil && other.enums[name]
}

func (p *pkg) enumConst(e ast.Expr, file *ast.File, pkgs map[string]*pkg) string {
	if _, isStar := e.(*ast.StarExpr); isStar {
		return ""
	}
	other, name := p.owner(e, file, pkgs)
	if other == nil {
		return ""
	}
	typ, ok := other.consts[name]
	if !ok {
		return ""
	}
	return other.rel + "." + typ
}

func find(pkgs map[string]*pkg) []place {
	var places []place
	for _, p := range pkgs {
		places = append(places, p.places(pkgs)...)
	}
	sort.Slice(places, func(i, j int) bool {
		if places[i].path != places[j].path {
			return places[i].path < places[j].path
		}
		return places[i].line < places[j].line
	})
	return places
}

func (p *pkg) places(pkgs map[string]*pkg) []place {
	var out []place
	setters := map[string]*setter{}
	for path, file := range p.files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if pl, isTransition := p.transition(fn, file, path, pkgs); isTransition {
				out = append(out, pl)
			}
			p.recordSetters(fn, file, path, pkgs, setters)
		}
	}
	return append(out, p.scattered(setters)...)
}

func (p *pkg) scattered(setters map[string]*setter) []place {
	var out []place
	for key, s := range setters {
		if !s.assigned {
			continue
		}
		if len(s.funcs) < 2 {
			continue
		}
		funcs := make([]string, 0, len(s.funcs))
		for f := range s.funcs {
			funcs = append(funcs, f)
		}
		sort.Strings(funcs)
		out = append(out, place{path: s.path, line: p.fset.Position(s.pos).Line, kind: "scattered field", name: key, verdict: notSure, reason: "set to a state constant in " + strings.Join(funcs, ", ")})
	}
	return out
}

func (p *pkg) inModule() bool {
	top, _, _ := strings.Cut(p.rel, "/")
	return !notModules[top]
}

func funcName(fn *ast.FuncDecl) string {
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		return identName(fn.Recv.List[0].Type) + "." + fn.Name.Name
	}
	return fn.Name.Name
}

func (p *pkg) movesAState(fn *ast.FuncDecl, file *ast.File, pkgs map[string]*pkg) bool {
	if fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
		return false
	}
	var inputs []*ast.Field
	if fn.Recv != nil {
		inputs = append(inputs, fn.Recv.List...)
	}
	inputs = append(inputs, fn.Type.Params.List...)
	hasEvent := false
	states := map[string]bool{}
	for _, f := range inputs {
		name := identName(f.Type)
		isEvent := strings.HasSuffix(name, "Event") && p.isEnum(f.Type, file, pkgs)
		hasEvent = hasEvent || isEvent
		states[name] = states[name] || !isEvent
	}
	return hasEvent && states[identName(fn.Type.Results.List[0].Type)]
}

func (p *pkg) transition(fn *ast.FuncDecl, file *ast.File, path string, pkgs map[string]*pkg) (place, bool) {
	if !p.movesAState(fn, file, pkgs) {
		return place{}, false
	}
	v, reason := p.tableVerdict(fn)
	if v == broken && !p.inModule() {
		v, reason = notSure, "in a folder that holds no module: "+reason
	}
	return place{path: path, line: p.fset.Position(fn.Pos()).Line, kind: "transition", name: funcName(fn), verdict: v, reason: reason}, true
}

func (p *pkg) tableVerdict(fn *ast.FuncDecl) (verdict, string) {
	table := p.rangedTable(fn)
	if table == "" {
		return broken, "moves by code, not by a declared table of from, event, guard and to"
	}
	if pos := p.lambdas[table]; pos.IsValid() {
		return broken, fmt.Sprintf("table %s has an unnamed guard at line %d", table, p.fset.Position(pos).Line)
	}
	return fine, "looks the move up in table " + table
}

func (p *pkg) rangedTable(fn *ast.FuncDecl) string {
	found := ""
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if r, ok := n.(*ast.RangeStmt); ok && found == "" {
			found = p.tableName(r.X, r.Body)
		}
		return found == ""
	})
	return found
}

func returns(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		_, isReturn := n.(*ast.ReturnStmt)
		found = found || isReturn
		return !found
	})
	return found
}

func (p *pkg) tableName(e ast.Expr, body *ast.BlockStmt) string {
	if !returns(body) {
		return ""
	}
	if id, ok := e.(*ast.Ident); ok && p.tables[id.Name] {
		return id.Name
	}
	return ""
}

func (p *pkg) recordSetters(fn *ast.FuncDecl, file *ast.File, path string, pkgs map[string]*pkg, setters map[string]*setter) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if lit, isLit := n.(*ast.CompositeLit); isLit {
			p.recordLiteral(lit, funcName(fn), file, path, pkgs, setters)
		}
		as, ok := n.(*ast.AssignStmt)
		if as == nil {
			return true
		}
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, lhs := range as.Lhs {
			p.recordSetter(lhs, as.Rhs[i], as.Pos(), funcName(fn), file, path, pkgs, setters)
		}
		return true
	})
}

func (p *pkg) recordLiteral(lit *ast.CompositeLit, fn string, file *ast.File, path string, pkgs map[string]*pkg, setters map[string]*setter) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if field, isIdent := kv.Key.(*ast.Ident); isIdent {
			p.recordSetter(literalField(field), kv.Value, kv.Pos(), fn, file, path, pkgs, setters)
		}
	}
}

func (p *pkg) recordSetter(lhs, rhs ast.Expr, pos token.Pos, fn string, file *ast.File, path string, pkgs map[string]*pkg, setters map[string]*setter) {
	sel, ok := lhs.(*ast.SelectorExpr)
	if !ok || sel.Sel == nil {
		return
	}
	typ := p.enumConst(rhs, file, pkgs)
	if typ == "" {
		return
	}
	key := sel.Sel.Name + " (" + typ + ")"
	s, ok := setters[key]
	if !ok || pos < s.pos {
		s = &setter{pos: pos, path: path, funcs: mergeFuncs(s)}
		setters[key] = s
	}
	s.funcs[fn] = true
	s.assigned = s.assigned || sel.X != nil
}

func literalField(field *ast.Ident) *ast.SelectorExpr {
	return &ast.SelectorExpr{Sel: field}
}

func mergeFuncs(s *setter) map[string]bool {
	if s == nil {
		return map[string]bool{}
	}
	return s.funcs
}
