package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const usage = "usage: go run ./scripts/lintarch [--summary | --tables | --owned <module>] [<go-api dir>]\n  checks Rule 6 of apps/api/README.md (see scripts/lintarch/README.md) and exits 0 when clean, 1 on a violation, 2 on a bad argument or a folder it cannot read\n  --summary  prints the count of violations per folder that answers for them: a module, a cmd folder, migrations or scripts\n  --tables   prints each table the migrations leave, a space and its one owner (empty when none or several)\n  --owned    prints the tables that module owns, one per line"

const repoDir = "internal/adapters/persistence"

const retiringFile = "scripts/lintarch/retiring.txt"

type table string

type module string

type rule int

const (
	tableRule rule = iota
	transactionRule
	retiringRule
)

var ruleNames = [...]string{tableRule: "table", transactionRule: "transaction", retiringRule: "retiring"}

func (r rule) String() string {
	return ruleNames[r]
}

type violation struct {
	file   string
	line   int
	rule   rule
	folder string
	msg    string
}

type write struct {
	file   string
	line   int
	module module
	folder string
	table  table
	inRepo bool
}

type origin struct {
	file string
	line int
}

type repoFile struct {
	fset   *token.FileSet
	file   string
	dir    string
	module module
	ast    *ast.File
}

type retiringList struct {
	lines map[table]int
	bad   []int
}

type linter struct {
	root       string
	groups     map[string]bool
	created    map[table]origin
	consts     map[string]map[string]int
	statements map[*ast.BasicLit]int
	repos      []repoFile
	writes     []write
	owners     map[table]map[module]bool
	retiring   retiringList
	found      []violation
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

type mode int

const (
	checkMode mode = iota
	summaryMode
	tablesMode
	ownedMode
)

type options struct {
	mode  mode
	owned module
	root  string
}

func parseArgs(args []string) (options, bool) {
	o := options{root: "."}
	modes, roots := 0, 0
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--summary":
			o.mode, modes = summaryMode, modes+1
		case arg == "--tables":
			o.mode, modes = tablesMode, modes+1
		case arg == "--owned" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-"):
			i++
			o.mode, o.owned, modes = ownedMode, module(args[i]), modes+1
		case strings.HasPrefix(arg, "-"):
			return o, false
		default:
			o.root, roots = arg, roots+1
		}
	}
	return o, modes <= 1 && roots <= 1
}

func run(args []string, stdout, stderr io.Writer) int {
	o, ok := parseArgs(args)
	if !ok {
		say(stderr, "%s\n", usage)
		return 2
	}
	l, err := newLinter(o.root)
	if err != nil {
		say(stderr, "lintarch: %v\n", err)
		return 2
	}
	if err := l.scan(); err != nil {
		say(stderr, "lintarch: %v\n", err)
		return 2
	}
	l.collectOwners()
	switch o.mode {
	case tablesMode:
		for _, t := range sortedKeys(l.created) {
			say(stdout, "%s %s\n", t, l.ownerOf(t))
		}
		return 0
	case ownedMode:
		for _, t := range l.ownedBy(o.owned) {
			say(stdout, "%s\n", t)
		}
		return 0
	case checkMode, summaryMode:
	}
	l.check()
	shown := l.found
	sort.SliceStable(shown, func(i, j int) bool {
		if shown[i].file != shown[j].file {
			return shown[i].file < shown[j].file
		}
		return shown[i].line < shown[j].line
	})
	report := printViolations
	if o.mode == summaryMode {
		report = printSummary
	}
	report(stdout, shown)
	say(stdout, "table ownership violations: %d\n", len(shown))
	if len(shown) > 0 {
		return 1
	}
	return 0
}

func printViolations(w io.Writer, shown []violation) {
	for _, v := range shown {
		say(w, "%s:%d: %s: %s\n", v.file, v.line, v.rule, v.msg)
	}
}

func printSummary(w io.Writer, shown []violation) {
	counts := map[string]int{}
	for _, v := range shown {
		counts[v.folder]++
	}
	for _, k := range sortedKeys(counts) {
		say(w, "%6d  %s\n", counts[k], k)
	}
}

func newLinter(root string) (*linter, error) {
	l := &linter{root: root, created: map[table]origin{}, consts: map[string]map[string]int{}, statements: map[*ast.BasicLit]int{}, owners: map[table]map[module]bool{}}
	groups, err := discoverGroups(root)
	if err != nil {
		return nil, err
	}
	l.groups = groups
	if err := l.loadTables(); err != nil {
		return nil, err
	}
	if err := l.loadRetiring(); err != nil {
		return nil, err
	}
	return l, nil
}

var retiringTicket = regexp.MustCompile(`^#\d+$`)

func (l *linter) loadRetiring() error {
	body, err := os.ReadFile(filepath.Join(l.root, retiringFile))
	l.retiring = retiringList{lines: map[table]int{}}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", retiringFile, err)
	}
	for i, text := range strings.Split(string(body), "\n") {
		text = strings.TrimSpace(text)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		words := strings.Fields(text)
		if len(words) != 2 || !retiringTicket.MatchString(words[1]) {
			l.retiring.bad = append(l.retiring.bad, i+1)
			continue
		}
		l.retiring.lines[table(words[0])] = i + 1
	}
	return nil
}

func (l *linter) isRetiring(t table) bool {
	_, listed := l.retiring.lines[t]
	return listed
}

func (l *linter) isTable(t table) bool {
	_, left := l.created[t]
	return left
}

func discoverGroups(root string) (map[string]bool, error) {
	top, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", root, err)
	}
	groups := map[string]bool{}
	for _, e := range top {
		if !e.IsDir() || !isModuleDir(e.Name()) {
			continue
		}
		group, err := isGroup(filepath.Join(root, e.Name()))
		if err != nil {
			return nil, err
		}
		groups[e.Name()] = group
	}
	return groups, nil
}

var programDirs = map[string]bool{"cmd": true, "deploy": true, "scripts": true, "checks": true, "migrations": true}

func isModuleDir(name string) bool {
	return !programDirs[name] && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
}

func isGroup(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, fmt.Errorf("read dir %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() && e.Name() == "internal" || !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			return false, nil
		}
	}
	return true, nil
}

var sqlComment = regexp.MustCompile(`(?s)--[^\n]*|/\*.*?\*/`)

var tableCreate = regexp.MustCompile(`(?i)\bCREATE\s+(?:UNLOGGED\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(?:[a-z_]+\.)?"?([a-z_][a-z0-9_]*)"?`)

var tableDrop = regexp.MustCompile(`(?i)\bDROP\s+TABLE\s+(?:IF\s+EXISTS\s+)?((?:(?:[a-z_]+\.)?"?[a-z_][a-z0-9_]*"?\s*,\s*)*(?:[a-z_]+\.)?"?[a-z_][a-z0-9_]*"?)`)

var tableName = regexp.MustCompile(`(?i)^(?:[a-z_]+\.)?"?([a-z_][a-z0-9_]*)"?$`)

var tableRename = regexp.MustCompile(`(?i)\bALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?(?:ONLY\s+)?(?:[a-z_]+\.)?"?([a-z_][a-z0-9_]*)"?\s+RENAME\s+TO\s+"?([a-z_][a-z0-9_]*)"?`)

type tableChange struct {
	pos  int
	line int
	from table
	to   table
}

func withoutComments(sql string) string {
	return sqlComment.ReplaceAllStringFunc(sql, func(comment string) string {
		return strings.Map(func(r rune) rune {
			if r == '\n' {
				return r
			}
			return ' '
		}, comment)
	})
}

func tableOf(name string) table {
	return table(strings.ToLower(name))
}

func tableChanges(migration string) []tableChange {
	body := withoutComments(migration)
	var changes []tableChange
	for _, m := range tableCreate.FindAllStringSubmatchIndex(body, -1) {
		changes = append(changes, tableChange{pos: m[0], to: tableOf(body[m[2]:m[3]])})
	}
	for _, m := range tableDrop.FindAllStringSubmatchIndex(body, -1) {
		for _, listed := range strings.Split(body[m[2]:m[3]], ",") {
			name := tableName.FindStringSubmatch(strings.TrimSpace(listed))
			changes = append(changes, tableChange{pos: m[0], from: tableOf(name[1])})
		}
	}
	for _, m := range tableRename.FindAllStringSubmatchIndex(body, -1) {
		changes = append(changes, tableChange{pos: m[0], from: tableOf(body[m[2]:m[3]]), to: tableOf(body[m[4]:m[5]])})
	}
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].pos < changes[j].pos })
	for i := range changes {
		changes[i].line = strings.Count(body[:changes[i].pos], "\n") + 1
	}
	return changes
}

func (l *linter) loadTables() error {
	dir := filepath.Join(l.root, "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read dir %s: %w", dir, err)
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("no migration in %s: name the go-api folder", dir)
	}
	for _, f := range files {
		body, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}
		for _, c := range tableChanges(string(body)) {
			l.applyChange(f, c)
		}
	}
	return nil
}

func (l *linter) applyChange(file string, c tableChange) {
	at, renamed := l.created[c.from]
	delete(l.created, c.from)
	if c.to == "" {
		return
	}
	if !renamed {
		at = origin{file: file, line: c.line}
	}
	l.created[c.to] = at
}

func (l *linter) splitModule(rest string) (module, string) {
	parts := strings.Split(rest, "/")
	n := 1
	if l.groups[parts[0]] {
		n = min(2, len(parts))
	}
	return module(strings.Join(parts[:n], "/")), strings.Join(parts[n:], "/")
}

func (l *linter) scan() error {
	if err := filepath.WalkDir(l.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != l.root {
			switch d.Name() {
			case "vendor", "testdata", "node_modules", ".git", "migrations":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		return l.scanFile(p)
	}); err != nil {
		return fmt.Errorf("walk dir: %w", err)
	}
	return nil
}

var writeStatement = regexp.MustCompile(`(?i)\b(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM|MERGE\s+INTO|TRUNCATE(?:\s+TABLE)?)\s+(?:ONLY\s+)?(?:[a-z_]+\.)?"?([a-z_][a-z0-9_]*)"?`)

type sqlText struct {
	writes     []table
	statements int
}

func (l *linter) readSQL(text string) sqlText {
	var s sqlText
	for _, statement := range strings.Split(text, ";") {
		before := len(s.writes)
		for _, m := range writeStatement.FindAllStringSubmatch(statement, -1) {
			if t := tableOf(m[1]); l.isTable(t) {
				s.writes = append(s.writes, t)
			}
		}
		if len(s.writes) > before {
			s.statements++
		}
	}
	return s
}

func (l *linter) scanFile(file string) error {
	if strings.HasSuffix(file, "_test.go") {
		return nil
	}
	rel, err := filepath.Rel(l.root, filepath.Dir(file))
	if err != nil {
		return fmt.Errorf("rel: %w", err)
	}
	dir := filepath.ToSlash(rel)
	var own module
	sub := ""
	top, _, _ := strings.Cut(dir, "/")
	switch {
	case isModuleDir(top):
		own, sub = l.splitModule(dir)
	case top != "cmd":
		return nil
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("parse %s: %w", file, err)
	}
	inRepo := own != "" && sub == repoDir && strings.HasSuffix(file, "_repo.go")
	l.collectWrites(fset, f, write{file: file, module: own, folder: folderOf(own, dir), inRepo: inRepo})
	if own != "" && sub == repoDir {
		l.collectConsts(dir, f)
	}
	if inRepo {
		l.repos = append(l.repos, repoFile{fset: fset, file: file, dir: dir, module: own, ast: f})
	}
	return nil
}

func folderOf(own module, dir string) string {
	if own != "" {
		return string(own)
	}
	return dir
}

func (l *linter) collectWrites(fset *token.FileSet, f *ast.File, base write) {
	ast.Inspect(f, func(n ast.Node) bool {
		lit, isLit := n.(*ast.BasicLit)
		if !isLit {
			return true
		}
		text, ok := constText(lit)
		if !ok {
			return true
		}
		sql := l.readSQL(text)
		l.statements[lit] = sql.statements
		for _, t := range sql.writes {
			w := base
			w.line = fset.Position(lit.Pos()).Line
			w.table = t
			l.writes = append(l.writes, w)
		}
		return true
	})
}

func (l *linter) collectOwners() {
	for _, w := range l.writes {
		if !w.inRepo {
			continue
		}
		if l.owners[w.table] == nil {
			l.owners[w.table] = map[module]bool{}
		}
		l.owners[w.table][w.module] = true
	}
}

func (l *linter) ownedBy(m module) []table {
	var tables []table
	for t, owners := range l.owners {
		if len(owners) == 1 && owners[m] {
			tables = append(tables, t)
		}
	}
	slices.Sort(tables)
	return tables
}

func (l *linter) ownerOf(t table) module {
	owners := sortedKeys(l.owners[t])
	if len(owners) != 1 {
		return ""
	}
	return owners[0]
}

func (l *linter) collectConsts(dir string, f *ast.File) {
	if l.consts[dir] == nil {
		l.consts[dir] = map[string]int{}
	}
	for _, vs := range constSpecs(f) {
		for i, name := range vs.Names {
			if i >= len(vs.Values) {
				break
			}
			l.consts[dir][name.Name] = l.statementsOf(vs.Values[i])
		}
	}
}

func (l *linter) statementsOf(value ast.Expr) int {
	if lit, isLit := value.(*ast.BasicLit); isLit {
		return l.statements[lit]
	}
	text, ok := constText(value)
	if !ok {
		return 0
	}
	return l.readSQL(text).statements
}

func constSpecs(f *ast.File) []*ast.ValueSpec {
	var specs []*ast.ValueSpec
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			if vs, ok := spec.(*ast.ValueSpec); ok {
				specs = append(specs, vs)
			}
		}
	}
	return specs
}

func constText(e ast.Expr) (string, bool) {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		text, err := strconv.Unquote(v.Value)
		return text, err == nil
	case *ast.BinaryExpr:
		left, leftOK := constText(v.X)
		right, rightOK := constText(v.Y)
		return left + right, v.Op == token.ADD && leftOK && rightOK
	}
	return "", false
}

func isInTx(call *ast.CallExpr) bool {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fn.Sel.Name == "InTx"
	case *ast.Ident:
		return fn.Name == "InTx"
	}
	return false
}

func takesTx(fn *ast.FuncType) bool {
	for _, p := range fn.Params.List {
		t := p.Type
		if star, ok := t.(*ast.StarExpr); ok {
			t = star.X
		}
		if sel, ok := t.(*ast.SelectorExpr); ok && sel.Sel.Name == "Tx" {
			return true
		}
	}
	return false
}

type writeCounter struct {
	l      *linter
	dir    string
	seen   map[string]bool
	locals map[string]bool
}

func (l *linter) countWrites(dir string, fn *ast.FuncDecl) int {
	return (&writeCounter{l: l, dir: dir, seen: map[string]bool{}, locals: localNames(fn)}).count(fn.Body)
}

func localNames(root ast.Node) map[string]bool {
	names := map[string]bool{}
	ast.Inspect(root, func(node ast.Node) bool {
		for _, id := range declaredIdents(node) {
			names[id.Name] = true
		}
		return true
	})
	return names
}

func declaredIdents(node ast.Node) []*ast.Ident {
	switch v := node.(type) {
	case *ast.AssignStmt:
		if v.Tok == token.DEFINE {
			return identsOf(v.Lhs)
		}
	case *ast.ValueSpec:
		return v.Names
	case *ast.Field:
		return v.Names
	case *ast.RangeStmt:
		if v.Tok == token.DEFINE {
			return identsOf([]ast.Expr{v.Key, v.Value})
		}
	}
	return nil
}

func identsOf(exprs []ast.Expr) []*ast.Ident {
	var ids []*ast.Ident
	for _, e := range exprs {
		if id, ok := e.(*ast.Ident); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func (c *writeCounter) count(root ast.Node) int {
	n := 0
	ast.Inspect(root, func(node ast.Node) bool {
		switch v := node.(type) {
		case *ast.CallExpr:
			if !isInTx(v) {
				return true
			}
			n += c.outsideClosures(v.Args)
			return false
		case *ast.FuncLit:
			return !takesTx(v.Type)
		case *ast.SelectorExpr:
			n += c.count(v.X)
			return false
		case *ast.KeyValueExpr:
			n += c.count(v.Value)
			return false
		default:
			n += c.literalWrites(node)
		}
		return true
	})
	return n
}

func (c *writeCounter) literalWrites(node ast.Node) int {
	switch v := node.(type) {
	case *ast.BasicLit:
		return c.l.statements[v]
	case *ast.Ident:
		return c.namedConstWrites(v)
	}
	return 0
}

func (c *writeCounter) namedConstWrites(id *ast.Ident) int {
	if c.locals[id.Name] || c.seen[id.Name] {
		return 0
	}
	n := c.l.consts[c.dir][id.Name]
	if n > 0 {
		c.seen[id.Name] = true
	}
	return n
}

func (c *writeCounter) outsideClosures(args []ast.Expr) int {
	n := 0
	for _, arg := range args {
		if _, closure := arg.(*ast.FuncLit); !closure {
			n += c.count(arg)
		}
	}
	return n
}

func (l *linter) add(v violation) {
	l.found = append(l.found, v)
}

func (l *linter) checkTransactions() {
	for _, r := range l.repos {
		for _, decl := range r.ast.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || takesTx(fn.Type) {
				continue
			}
			if n := l.countWrites(r.dir, fn); n >= 2 {
				l.add(violation{r.file, r.fset.Position(fn.Pos()).Line, transactionRule, string(r.module), fmt.Sprintf("%s runs %d write statements outside one transaction; run them in database.InTx so they commit or roll back together, or take the pgx.Tx of the caller that does", fn.Name.Name, n)})
			}
		}
	}
}

func (l *linter) checkCreatedTables() {
	for _, t := range sortedKeys(l.created) {
		if len(l.owners[t]) > 0 || l.isRetiring(t) {
			continue
		}
		at := l.created[t]
		l.add(violation{at.file, at.line, tableRule, "migrations", fmt.Sprintf("a migration creates table %s, but no module has an adapters/persistence/*_repo.go that writes it; give the module that owns the table a repo file there, or drop the table", t)})
	}
}

func (l *linter) checkRetiring() {
	file := filepath.Join(l.root, retiringFile)
	for _, line := range l.retiring.bad {
		l.add(violation{file, line, retiringRule, "scripts", "a line is a table and the ticket that stops its writes, such as `search_models #4481`"})
	}
	for t, line := range l.retiring.lines {
		switch writers := sortedKeys(l.owners[t]); {
		case !l.isTable(t):
			l.add(violation{file, line, retiringRule, "scripts", fmt.Sprintf("%s is listed as kept for a rollback, but no migration leaves it; remove the line", t)})
		case len(writers) > 0:
			l.add(violation{file, line, retiringRule, "scripts", fmt.Sprintf("%s is listed as kept for a rollback, but %s writes it; remove the line", t, joinNames(writers))})
		}
	}
}

func (l *linter) check() {
	l.checkRetiring()
	l.checkCreatedTables()
	l.checkTransactions()
	reported := map[table]bool{}
	for _, w := range l.writes {
		owners := sortedKeys(l.owners[w.table])
		switch {
		case len(owners) == 0:
			l.add(violation{w.file, w.line, tableRule, w.folder, fmt.Sprintf("%s writes table %s, but no module has an adapters/persistence/*_repo.go that writes it; give the module that owns the table a repo file there and move the write into it", w.folder, w.table)})
		case len(owners) > 1:
			if !reported[w.table] && w.inRepo {
				reported[w.table] = true
				l.add(violation{w.file, w.line, tableRule, w.folder, fmt.Sprintf("table %s is written by the repo files of %d modules (%s); one module owns a table, so move the write into one repo file and have the others ask its door", w.table, len(owners), joinNames(owners))})
			}
		case owners[0] != w.module:
			l.add(violation{w.file, w.line, tableRule, w.folder, fmt.Sprintf("%s writes table %s, which module %s owns; ask %s through its door", w.folder, w.table, owners[0], owners[0])})
		}
	}
}

func sortedKeys[K ~string, V any](set map[K]V) []K {
	return slices.Sorted(maps.Keys(set))
}

func joinNames[K ~string](names []K) string {
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = string(name)
	}
	return strings.Join(parts, ", ")
}
