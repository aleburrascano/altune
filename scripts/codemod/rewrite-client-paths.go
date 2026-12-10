// rewrite-client-paths rewrites the paths that name the Expo client folder, for move-client.sh.
// It is the single home of the rewrite rules: move-client.sh passes it files, and it prints each one it changed.
//
//	go run rewrite-client-paths.go file...
//
// File names are repo-relative. A file already under apps/expo also gets the rules for paths that leave the
// folder, since the folder sits one level deeper than it did.
package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	oldDir    = "client"
	newDir    = "apps/expo"
	insideDir = newDir + "/"
)

// after ends a path segment: a separator, a quote, a bracket, a space or the end of the line.
const after = "(/|[\"'`\\s)\\]};:,]|$)"

type rule struct {
	re   *regexp.Regexp
	repl string
	fn   func(string) string
	only *regexp.Regexp
}

func lit(pattern, repl string) rule {
	return rule{re: regexp.MustCompile(pattern), repl: repl}
}

func scoped(only, pattern, repl string) rule {
	r := lit(pattern, repl)
	r.only = regexp.MustCompile(only)
	return r
}

// words swaps the whole word client for the new folder inside the quoted value of an inputs= or deps= line
// of a scripts/check/checks file, where the folder is named without a slash.
func words(match string) string {
	parts := regexp.MustCompile(`^(export (?:inputs|deps)=")([^"\n]*)(")$`).FindStringSubmatch(match)
	fields := strings.Split(parts[2], " ")
	for i, f := range fields {
		if f == oldDir {
			fields[i] = newDir
		}
	}
	return parts[1] + strings.Join(fields, " ") + parts[3]
}

var rules = []rule{
	lit("(├── )client/ {14}#", "${1}"+insideDir+strings.Repeat(" ", 11)+"#"),
	lit(`\.\*/client/`, ".*/"+insideDir),
	scoped(`^apps/dashboard/[^/]+$`, `"\.\./\.\./client/`, `"../expo/`),
	lit(`(\$real_client)/\.\./scripts`, "${1}/../../scripts"),
	lit(`((?:\.\./)+)client`+after, "${1}"+newDir+"$2"),
	lit(`(\$\{?[A-Za-z_]+\}?(?:/[A-Za-z_.]+)*|\$\([^)]*\))/client`+after, "${1}/"+newDir+"$2"),
	lit(`(~/altune|/altune|/repo|/x)/client`+after, "${1}/"+newDir+"$2"),
	lit("(^|[^A-Za-z0-9_./$~-])client/", "${1}"+insideDir),
	lit(`(^|[^A-Za-z0-9_.$~-])client\\/`, `${1}apps\/expo\/`),
	lit(`(?m)(working-directory: )client$`, "${1}"+newDir),
	lit(`(deps\.sh"?) client`+after, "${1} "+newDir+"$2"),
	lit(`(\bcd )client`+after, "${1}"+newDir+"$2"),
	lit(`(--prefix )client`+after, "${1}"+newDir+"$2"),
	lit(`(changed_files )client`+after, "${1}"+newDir+"$2"),
	{re: regexp.MustCompile(`(?m)^export (?:inputs|deps)="[^"\n]*"$`), fn: words},
	scoped(`^scripts/runner/`, `( |=)client`+after, "${1}"+newDir+"$2"),
	scoped(`^scripts/runner/`, `(deps=\. )client\$`, "${1}"+newDir+"$$"),
	lit("builds `client` for web", "builds `"+newDir+"` for web"),
	lit("and in `client` by fallow", "and in `"+newDir+"` by fallow"),
	lit(`standalone npm package under client \(see ADR`, "standalone npm package under "+newDir+" (see ADR"),
	lit(`no-restricted-properties in client, and`, "no-restricted-properties in "+newDir+", and"),
	lit("a dependency of `client` or", "a dependency of `"+newDir+"` or"),
	scoped(`^`+insideDir+`eslint\.config\.test\.js$`, `cwd: join\(__dirname, '\.\.'\),`, "cwd: join(__dirname, '..', '..'),"),
	scoped(`^`+insideDir+`(scripts|jest)/[^/]+$`, `\.\./\.\./apps/api`, "../../api"),
	scoped(`^`+insideDir+`(scripts|jest)/[^/]+$`, `'\.\.', '\.\.', 'apps', 'api'`, "'..', '..', 'api'"),
}

func apply(name, s string) string {
	for _, r := range rules {
		if r.only != nil && !r.only.MatchString(name) {
			continue
		}
		if r.fn != nil {
			s = r.re.ReplaceAllStringFunc(s, r.fn)
		} else {
			s = r.re.ReplaceAllString(s, r.repl)
		}
	}
	return s
}

func run(files []string) error {
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		out := apply(name, string(src))
		if out == string(src) {
			continue
		}
		info, err := os.Stat(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(name, []byte(out), info.Mode().Perm()); err != nil {
			return err
		}
		fmt.Println(name)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "rewrite-client-paths:", err)
		os.Exit(1)
	}
}
