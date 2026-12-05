// rewrite-paths rewrites the Go module path and the folder paths that move-api.sh moves.
// It is the single home of the rewrite rules: move-api.sh passes it files, and it prints each one it changed.
//
//	go run rewrite-paths.go -mode go|text [-modules a,b,c] file...
//
// In go mode only comment and string tokens change, so no identifier, import alias or code layout is touched,
// and a changed file is gofmt'd to re-sort its imports. In text mode the whole file changes.
// -modules lists the folders that were under the outer internal/; a bare internal/<module> path loses its
// internal/ in every file given (an outside document names it the same way as a comment does).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"go/scanner"
	"go/token"
	"os"
	"regexp"
	"strings"
)

const (
	oldName = "go-api"
	newName = "api"
)

type rule struct {
	re   *regexp.Regexp
	repl string
}

func buildRules(modules []string) []rule {
	oldMod := regexp.QuoteMeta("altune/" + oldName)
	oldDir := regexp.QuoteMeta("services/" + oldName)
	rules := []rule{
		{regexp.MustCompile(oldMod + `/internal/`), "altune/" + newName + "/"},
		{regexp.MustCompile(oldMod), "altune/" + newName},
		{regexp.MustCompile(oldDir + `/internal/(README|CLAUDE)\.md`), "apps/" + newName + "/$1.md"},
		{regexp.MustCompile(oldDir + `/internal/`), "apps/" + newName + "/"},
		{regexp.MustCompile(oldDir + `/internal($|[^/A-Za-z0-9_-])`), "apps/" + newName + "$1"},
		{regexp.MustCompile(oldDir), "apps/" + newName},
	}
	if len(modules) > 0 {
		quoted := make([]string, len(modules))
		for i, m := range modules {
			quoted[i] = regexp.QuoteMeta(m)
		}
		rules = append(rules, rule{
			regexp.MustCompile(`(^|[^A-Za-z0-9_-])internal/(` + strings.Join(quoted, "|") + `)($|[^A-Za-z0-9_-])`),
			"$1$2$3",
		})
	}
	return rules
}

// Adjacent matches share a boundary character, so the last rule runs until nothing changes.
func apply(rules []rule, s string) string {
	for i, r := range rules {
		for {
			next := r.re.ReplaceAllString(s, r.repl)
			if next == s || i != len(rules)-1 {
				s = next
				break
			}
			s = next
		}
	}
	return s
}

func rewriteGo(rules []rule, src []byte, name string) ([]byte, error) {
	fset := token.NewFileSet()
	file := fset.AddFile(name, fset.Base(), len(src))
	var s scanner.Scanner
	var scanErr error
	s.Init(file, src, func(pos token.Position, msg string) { scanErr = fmt.Errorf("%s: %s", pos, msg) }, scanner.ScanComments)

	var out bytes.Buffer
	last := 0
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.STRING && tok != token.COMMENT {
			continue
		}
		changed := apply(rules, lit)
		if changed == lit {
			continue
		}
		off := file.Offset(pos)
		out.Write(src[last:off])
		out.WriteString(changed)
		last = off + len(lit)
	}
	if scanErr != nil {
		return nil, scanErr
	}
	if last == 0 {
		return src, nil
	}
	out.Write(src[last:])
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%s: gofmt after rewrite: %w", name, err)
	}
	return formatted, nil
}

func run(mode string, modules []string, files []string) error {
	if mode != "go" && mode != "text" {
		return fmt.Errorf("-mode must be go or text, got %q", mode)
	}
	rules := buildRules(modules)
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		var out []byte
		if mode == "go" {
			out, err = rewriteGo(rules, src, name)
			if err != nil {
				return err
			}
		} else {
			out = []byte(apply(rules, string(src)))
		}
		if bytes.Equal(out, src) {
			continue
		}
		info, err := os.Stat(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(name, out, info.Mode().Perm()); err != nil {
			return err
		}
		fmt.Println(name)
	}
	return nil
}

func main() {
	mode := flag.String("mode", "", "go or text")
	modules := flag.String("modules", "", "comma-separated folders that sat under the outer internal/")
	flag.Parse()
	var mods []string
	if *modules != "" {
		mods = strings.Split(*modules, ",")
	}
	if err := run(*mode, mods, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "rewrite-paths:", err)
		os.Exit(1)
	}
}
