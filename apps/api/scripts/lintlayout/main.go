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
	"slices"
	"sort"
	"strings"
)

const usage = "usage: go run ./scripts/lintlayout <dir>...\n  checks the non-test go files under each dir (folders named vendor, testdata or node_modules, and folders starting with a dot, are not go packages and are skipped) and exits 1 on any violation:\n  rule 1: a method lives in the file that declares its receiver type, for value, pointer and generic receivers;\n  rule 3: no folder holds 3 or more files that share a name prefix, the text before the first underscore"

const prefixLimit = 3

const goExt = ".go"

const readmeSection = "read File layout in apps/api/README.md"

var skippedDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true}

type violation struct {
	path    string
	line    int
	message string
}

func (v violation) location() string {
	if v.line == 0 {
		return v.path
	}
	return fmt.Sprintf("%s:%d", v.path, v.line)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func run(args []string, stdout, stderr io.Writer) int {
	var dirs []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			say(stderr, "%s\n", usage)
			return 2
		}
		dirs = append(dirs, arg)
	}
	if len(dirs) == 0 {
		say(stderr, "%s\n", usage)
		return 2
	}
	var found []violation
	for _, dir := range dirs {
		hits, err := scanTree(dir)
		if err != nil {
			say(stderr, "lintlayout: %v\n", err)
			return 2
		}
		found = append(found, hits...)
	}
	for _, v := range found {
		say(stdout, "%s: %s\n", v.location(), v.message)
	}
	say(stdout, "file layout violations: %d\n", len(found))
	if len(found) > 0 {
		return 1
	}
	return 0
}

func scanTree(root string) ([]violation, error) {
	var found []violation
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (skippedDirs[name] || strings.HasPrefix(name, ".")) {
			return filepath.SkipDir
		}
		hits, err := scanDir(path)
		found = append(found, hits...)
		return err
	})
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].path != found[j].path {
			return found[i].path < found[j].path
		}
		return found[i].line < found[j].line
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return found, nil
}

func scanDir(dir string) ([]violation, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasSuffix(name, goExt) && !strings.HasSuffix(name, "_test.go") {
			files = append(files, name)
		}
	}
	if len(files) == 0 {
		return nil, nil
	}
	methods, err := methodViolations(dir, files)
	if err != nil {
		return nil, err
	}
	return append(methods, prefixViolations(dir, files)...), nil
}

func methodViolations(dir string, files []string) ([]violation, error) {
	fset := token.NewFileSet()
	typeFile := map[string][]string{}
	parsed := make([]*ast.File, 0, len(files))
	for _, name := range files {
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", filepath.Join(dir, name), err)
		}
		parsed = append(parsed, file)
		for _, decl := range file.Decls {
			collectTypes(decl, name, typeFile)
		}
	}
	var found []violation
	for i, file := range parsed {
		found = append(found, misplacedMethods(fset, file, filepath.Join(dir, files[i]), files[i], typeFile)...)
	}
	return found, nil
}

func misplacedMethods(fset *token.FileSet, file *ast.File, path, name string, typeFile map[string][]string) []violation {
	var found []violation
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
			continue
		}
		recv := receiverTypeName(fn.Recv.List[0].Type)
		homes := typeFile[recv]
		if len(homes) == 0 || slices.Contains(homes, name) {
			continue
		}
		home := strings.Join(homes, " or ")
		found = append(found, violation{
			path:    path,
			line:    fset.Position(fn.Pos()).Line,
			message: fmt.Sprintf("file layout rule 1: method %s.%s is declared away from type %s; move it to %s, or split the type when its methods do different jobs (%s)", recv, fn.Name.Name, recv, home, readmeSection),
		})
	}
	return found
}

func collectTypes(decl ast.Decl, file string, typeFile map[string][]string) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.TYPE {
		return
	}
	for _, spec := range gen.Specs {
		if typeSpec, ok := spec.(*ast.TypeSpec); ok {
			typeFile[typeSpec.Name.Name] = append(typeFile[typeSpec.Name.Name], file)
		}
	}
}

func receiverTypeName(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}

func prefixViolations(dir string, files []string) []violation {
	byPrefix := map[string][]string{}
	for _, name := range files {
		prefix, _, _ := strings.Cut(strings.TrimSuffix(name, goExt), "_")
		byPrefix[prefix] = append(byPrefix[prefix], name)
	}
	prefixes := make([]string, 0, len(byPrefix))
	for prefix := range byPrefix {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)
	var found []violation
	for _, prefix := range prefixes {
		group := byPrefix[prefix]
		if len(group) < prefixLimit {
			continue
		}
		found = append(found, violation{
			path:    filepath.Join(dir, group[0]),
			message: prefixMessage(dir, prefix, group),
		})
	}
	return found
}

func prefixMessage(dir, prefix string, group []string) string {
	base := filepath.Base(filepath.Clean(dir))
	files := fmt.Sprintf("file layout rule 3: %d files share the prefix %q (%s)", len(group), prefix, strings.Join(group, ", "))
	if prefix == base {
		return files + "; drop the repeated folder name from the file names (" + readmeSection + ")"
	}
	return files + "; move the group into its own package, merge it, or name each file for what it does (" + readmeSection + ")"
}
