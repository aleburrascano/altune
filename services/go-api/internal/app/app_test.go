package app_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	ruleRuntimeMethod  = "runtime-method"
	ruleRecover        = "recover-call"
	ruleSelectInFor    = "select-in-for"
	ruleSyncStateField = "sync-state-field"
)

var wiringOnlyAllowlist = map[string]string{}

func wiringViolations(fset *token.FileSet, files map[string]*ast.File) map[string][]string {
	_ = fset
	out := map[string][]string{}
	for name, f := range files {
		if rules := fileViolations(f); len(rules) > 0 {
			out[name] = rules
		}
	}
	return out
}

func fileViolations(f *ast.File) []string {
	set := map[string]bool{}
	syncNames, atomicNames := importNames(f)
	ast.Inspect(f, func(n ast.Node) bool {
		if rule := violatedRule(n, syncNames, atomicNames); rule != "" {
			set[rule] = true
		}
		return true
	})
	rules := make([]string, 0, len(set))
	for r := range set {
		rules = append(rules, r)
	}
	sort.Strings(rules)
	return rules
}

func violatedRule(n ast.Node, syncNames, atomicNames map[string]bool) string {
	switch n := n.(type) {
	case *ast.FuncDecl:
		if n.Recv != nil && (n.Name.Name == "ServeHTTP" || n.Name.Name == "RoundTrip") {
			return ruleRuntimeMethod
		}
	case *ast.CallExpr:
		if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "recover" && id.Obj == nil {
			return ruleRecover
		}
	case *ast.ForStmt:
		if containsSelect(n.Body) {
			return ruleSelectInFor
		}
	case *ast.RangeStmt:
		if containsSelect(n.Body) {
			return ruleSelectInFor
		}
	case *ast.StructType:
		if slices.ContainsFunc(n.Fields.List, func(fld *ast.Field) bool {
			return isSyncStateType(fld.Type, syncNames, atomicNames)
		}) {
			return ruleSyncStateField
		}
	}
	return ""
}

func importNames(f *ast.File) (syncNames, atomicNames map[string]bool) {
	syncNames, atomicNames = map[string]bool{}, map[string]bool{}
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		var target map[string]bool
		var local string
		switch path {
		case "sync":
			target, local = syncNames, "sync"
		case "sync/atomic":
			target, local = atomicNames, "atomic"
		default:
			continue
		}
		if imp.Name != nil {
			local = imp.Name.Name
		}
		target[local] = true
	}
	return syncNames, atomicNames
}

func containsSelect(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.SelectStmt:
			found = true
		}
		return !found
	})
	return found
}

func isSyncStateType(expr ast.Expr, syncNames, atomicNames map[string]bool) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return isSyncStateType(t.X, syncNames, atomicNames)
	case *ast.IndexExpr:
		return isSyncStateType(t.X, syncNames, atomicNames)
	case *ast.IndexListExpr:
		return isSyncStateType(t.X, syncNames, atomicNames)
	case *ast.ArrayType:
		return isSyncStateType(t.Elt, syncNames, atomicNames)
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return false
		}
		if syncNames[pkg.Name] {
			return t.Sel.Name == "Mutex" || t.Sel.Name == "RWMutex"
		}
		return atomicNames[pkg.Name]
	}
	return false
}

func parseSources(t *testing.T, srcs map[string]string) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for name, src := range srcs {
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		files[name] = f
	}
	return fset, files
}

func parseAppPackage(t *testing.T) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "adapters" {
			return filepath.SkipDir
		}
		if d.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		files[filepath.ToSlash(path)] = f
		return nil
	})
	if err != nil {
		t.Fatalf("parse the app tree: %v", err)
	}
	return fset, files
}

func TestWiringOnly_PackageHasNoRuntimeOutsideAllowlist(t *testing.T) {
	fset, files := parseAppPackage(t)
	got := wiringViolations(fset, files)

	for name, rules := range got {
		if _, ok := wiringOnlyAllowlist[name]; !ok {
			t.Errorf("%s holds runtime code (%s) but is not on the wiring-only allowlist; move it out of internal/app", name, strings.Join(rules, ", "))
		}
	}
	for name, reason := range wiringOnlyAllowlist {
		if _, ok := files[name]; !ok {
			t.Errorf("allowlist entry %s (%s) names a file that no longer exists; remove it", name, reason)
			continue
		}
		if len(got[name]) == 0 {
			t.Errorf("allowlist entry %s (%s) no longer violates anything; remove it", name, reason)
		}
	}
}

func declaresVar(t *testing.T, dir, name string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".go" || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", e.Name(), err)
		}
		if fileDeclaresVar(f, name) {
			return true
		}
	}
	return false
}

func fileDeclaresVar(f *ast.File, name string) bool {
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, s := range g.Specs {
			if slices.ContainsFunc(s.(*ast.ValueSpec).Names, func(id *ast.Ident) bool { return id.Name == name }) {
				return true
			}
		}
	}
	return false
}

func TestBuildCommit_TheDockerfileStampsAVariableThatExists(t *testing.T) {
	dockerfile, err := os.ReadFile(filepath.Join("..", "..", "deploy", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`-X (altune/go-api/[^ =]+)\.([A-Za-z_]+)=`).FindSubmatch(dockerfile)
	if m == nil {
		t.Fatal("the Dockerfile stamps no build commit with -X")
	}
	dir := filepath.Join("..", "..", strings.TrimPrefix(string(m[1]), "altune/go-api/"))
	if !declaresVar(t, dir, string(m[2])) {
		t.Errorf("the Dockerfile stamps %s.%s, but %s declares no such var, so a release would report the commit as unknown", m[1], m[2], dir)
	}
}

func TestWiringOnly_Rules(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"empty file", "package app\n", nil},
		{"ServeHTTP method", "package app\nimport \"net/http\"\ntype x struct{}\nfunc (h *x) ServeHTTP(w http.ResponseWriter, r *http.Request) {}\n", []string{ruleRuntimeMethod}},
		{"RoundTrip method", "package app\nimport \"net/http\"\ntype x struct{}\nfunc (h *x) RoundTrip(r *http.Request) (*http.Response, error) { return nil, nil }\n", []string{ruleRuntimeMethod}},
		{"next.ServeHTTP call", "package app\nimport \"net/http\"\nfunc mw(next http.Handler) http.Handler {\n\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) })\n}\n", nil},
		{"serveHTTPLater function", "package app\nfunc serveHTTPLater() {}\n", nil},
		{"sync.WaitGroup field", "package app\nimport \"sync\"\ntype x struct{ wg sync.WaitGroup }\n", nil},
		{"sync.OnceValue", "package app\nimport \"sync\"\nvar v = sync.OnceValue(func() int { return 1 })\n", nil},
		{"select outside for", "package app\nfunc f(c chan int) {\n\tselect {\n\tcase <-c:\n\t}\n}\n", nil},
		{"method named recover", "package app\ntype x struct{}\nfunc (x) recover() {}\n", nil},
		{"recover call", "package app\nfunc f() {\n\tdefer func() { _ = recover() }()\n}\n", []string{ruleRecover}},
		{"for select", "package app\nfunc f() {\n\tfor {\n\t\tselect {}\n\t}\n}\n", []string{ruleSelectInFor}},
		{"for if select", "package app\nfunc f(ok bool) {\n\tfor {\n\t\tif ok {\n\t\t\tselect {}\n\t\t}\n\t}\n}\n", []string{ruleSelectInFor}},
		{"range select", "package app\nfunc f(xs []int) {\n\tfor range xs {\n\t\tselect {}\n\t}\n}\n", []string{ruleSelectInFor}},
		{"sync.Mutex field", "package app\nimport \"sync\"\ntype x struct{ mu sync.Mutex }\n", []string{ruleSyncStateField}},
		{"sync.RWMutex pointer field", "package app\nimport \"sync\"\ntype x struct{ mu *sync.RWMutex }\n", []string{ruleSyncStateField}},
		{"embedded Mutex", "package app\nimport \"sync\"\ntype x struct{ sync.Mutex }\n", []string{ruleSyncStateField}},
		{"atomic.Int64 field", "package app\nimport \"sync/atomic\"\ntype x struct{ n atomic.Int64 }\n", []string{ruleSyncStateField}},
		{"atomic.Pointer generic field", "package app\nimport \"sync/atomic\"\ntype x struct{ p atomic.Pointer[int] }\n", []string{ruleSyncStateField}},
		{"aliased sync import", "package app\nimport s \"sync\"\ntype x struct{ mu s.Mutex }\n", []string{ruleSyncStateField}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fset, files := parseSources(t, map[string]string{"f.go": tc.src})
			got := wiringViolations(fset, files)["f.go"]
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("violations = %v, want %v", got, tc.want)
			}
		})
	}
}
