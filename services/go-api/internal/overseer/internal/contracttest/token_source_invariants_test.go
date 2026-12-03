package contracttest_test

import (
	"altune/go-api/internal/shared/childprocess"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func tokenUserDirs(t *testing.T) []string {
	t.Helper()
	out, _, err := childprocess.Run(t.Context(), "go", "list", "-f", "{{.Dir}}", "altune/go-api/internal/overseer/internal/service", "altune/go-api/internal/overseer/internal/adapters/env")
	if err != nil {
		t.Fatalf("go list service and env: %v", err)
	}
	dirs := strings.Fields(out)
	if len(dirs) == 0 {
		t.Fatal("go list returned no service or env packages")
	}
	return dirs
}

func staticTokenSites(fset *token.FileSet, f *ast.File) []string {
	var sites []string
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if ok && pkg.Name == "domain" && sel.Sel.Name == "StaticTokenSource" {
			sites = append(sites, fset.Position(sel.Pos()).String())
		}
		return true
	})
	return sites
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
			usesStatic = append(usesStatic, staticTokenSites(fset, f)...)
		}
	}

	if scanned == 0 {
		t.Fatal("scanned no service or env source files; guard would pass vacuously")
	}
	for _, at := range usesStatic {
		t.Errorf("domain.StaticTokenSource is constructed directly at %s; take the one token source the door builds so the whole fleet shares it", at)
	}
}
