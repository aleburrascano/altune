package contracttest_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func tokenUserDirs(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-f", "{{.Dir}}", "altune/go-api/internal/overseer/internal/service", "altune/go-api/internal/overseer/internal/adapters/env").Output()
	if err != nil {
		t.Fatalf("go list service and env: %v", err)
	}
	dirs := strings.Fields(string(out))
	if len(dirs) == 0 {
		t.Fatal("go list returned no service or env packages")
	}
	return dirs
}

func TestBucketsDoNotConstructStaticTokenSource(t *testing.T) {
	var (
		scanned    int
		usesStatic []string
		fset       = token.NewFileSet()
	)

	for _, dir := range tokenUserDirs(t) {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatalf("glob %s: %v", dir, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, file, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", file, err)
			}
			scanned++
			ast.Inspect(f, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok || pkg.Name != "domain" {
					return true
				}
				switch sel.Sel.Name {
				case "StaticTokenSource":
					usesStatic = append(usesStatic, fset.Position(sel.Pos()).String())
				}
				return true
			})
		}
	}

	if scanned == 0 {
		t.Fatal("scanned no service or env source files; guard would pass vacuously")
	}
	for _, at := range usesStatic {
		t.Errorf("domain.StaticTokenSource is constructed directly at %s; take the one token source the door builds so the whole fleet shares it", at)
	}
}
