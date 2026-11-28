package contracttest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

var needle = "/" + "admin"

func AdminPathLiterals(root string) (map[string][]string, error) {
	hits := map[string][]string{}
	fset := token.NewFileSet()
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return fmt.Errorf("contracttest admin path literals: %w", perr)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			if strings.Contains(lit.Value, needle) {
				hits[path] = append(hits[path], lit.Value)
			}
			return true
		})
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("contracttest admin path literals: %w", walkErr)
	}
	return hits, nil
}
