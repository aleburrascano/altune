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
	"strings"
)

const usage = "usage: go run ./scripts/lintqueryparse <dir>...\n  lists every strconv.Atoi, ParseInt, ParseUint and ParseFloat call in the non-test go files of a package named handler under each dir, and exits 1 when there are any"

const handlerDir = "handler"

var parseFuncs = map[string]bool{"Atoi": true, "ParseInt": true, "ParseUint": true, "ParseFloat": true}

var skippedDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true}

type violation struct {
	path string
	line int
	call string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		say(stderr, "%s\n", usage)
		return 2
	}
	var found []violation
	for _, dir := range args {
		if strings.HasPrefix(dir, "-") {
			say(stderr, "%s\n", usage)
			return 2
		}
		hits, err := scanDir(dir)
		if err != nil {
			say(stderr, "lintqueryparse: %v\n", err)
			return 2
		}
		found = append(found, hits...)
	}
	for _, v := range found {
		say(stdout, "%s:%d: strconv.%s in a handler: read a request number through httpserver.QueryInt, which answers 400 on garbage, decimals and out-of-range values (events.ParseEventID for the Last-Event-ID header)\n", v.path, v.line, v.call)
	}
	say(stdout, "strconv number parses in handler packages: %d\n", len(found))
	if len(found) > 0 {
		return 1
	}
	return 0
}

func scanDir(root string) ([]violation, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("eval symlinks: %w", err)
	}
	var found []violation
	err = filepath.WalkDir(resolved, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != resolved && skippedDirs[d.Name()] {
			return filepath.SkipDir
		}
		if d.IsDir() || !isHandlerSource(path) {
			return nil
		}
		hits, err := scanFile(path)
		if err != nil {
			return err
		}
		found = append(found, hits...)
		return nil
	})
	if err != nil {
		return found, fmt.Errorf("walk directory: %w", err)
	}
	return found, nil
}

func isHandlerSource(path string) bool {
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") && filepath.Base(filepath.Dir(path)) == handlerDir
}

func strconvName(file *ast.File) string {
	for _, imp := range file.Imports {
		if strings.Trim(imp.Path.Value, `"`) != "strconv" {
			continue
		}
		switch {
		case imp.Name == nil:
			return "strconv"
		case imp.Name.Name == "_" || imp.Name.Name == ".":
			return ""
		default:
			return imp.Name.Name
		}
	}
	return ""
}

func scanFile(path string) ([]violation, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	pkg := strconvName(file)
	if pkg == "" {
		return nil, nil
	}
	var found []violation
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || !parseFuncs[sel.Sel.Name] {
			return true
		}
		if id, isIdent := sel.X.(*ast.Ident); isIdent && id.Name == pkg {
			found = append(found, violation{path, fset.Position(sel.Pos()).Line, sel.Sel.Name})
		}
		return true
	})
	return found, nil
}
