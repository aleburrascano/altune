package main

import (
	"altune/api/shared/background"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var exampleTree = map[string]string{
	"go.mod": "module altune/api\n\ngo 1.22\n",
	"shared/pipeline/pipeline.go": `package pipeline

import "context"

type Chain[In, Out any] struct {
	run func(context.Context, In) (Out, error)
}

func Start[In, Out any](name string, step func(context.Context, In) (Out, error)) Chain[In, Out] {
	return Chain[In, Out]{run: step}
}

func ThenPure[In, Mid, Out any](chain Chain[In, Mid], name string, step func(Mid) Out) Chain[In, Out] {
	return Chain[In, Out]{run: func(ctx context.Context, in In) (Out, error) {
		mid, err := chain.run(ctx, in)
		if err != nil {
			var out Out
			return out, err
		}
		return step(mid), nil
	}}
}
`,
	"alpha/alpha.go": `package alpha

import "altune/api/alpha/internal/wiring"

type Deps = wiring.Deps

func New(d Deps) (*wiring.Module, error) { return wiring.New(d) }
`,
	"alpha/internal/core/core.go": `package core

import "strings"

type Word string

func Shout(w Word) Word { return Word(strings.ToUpper(string(w))) }
`,
	"alpha/internal/core/core_test.go": `package core_test

import (
	"altune/api/alpha/internal/core"
	"testing"
)

func TestShout_UpperCasesTheWord(t *testing.T) {
	if core.Shout("hi") != "HI" {
		t.Error("not shouted")
	}
}
`,
	"alpha/internal/ports/ports.go": `package ports

import (
	"altune/api/alpha/internal/core"
	"context"
)

type Dictionary interface {
	Lookup(ctx context.Context, text string) (core.Word, error)
}
`,
	"alpha/internal/adapters/web/web.go": `package web

import (
	"altune/api/alpha/internal/core"
	"context"
)

const base = "https://dict.example.org/v1/words"

type Client struct{}

func (Client) Lookup(_ context.Context, text string) (core.Word, error) {
	return core.Word(base + "/" + text), nil
}
`,
	"alpha/internal/adapters/web/web_test.go": `package web_test

import (
	"altune/api/alpha/internal/adapters/web"
	"testing"
)

func TestClient_LooksUpAWord(t *testing.T) {
	if _, err := (web.Client{}).Lookup(t.Context(), "hi"); err != nil {
		t.Error(err)
	}
}
`,
	"alpha/internal/shell/shell.go": `package shell

import (
	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/ports"
	"altune/api/shared/pipeline"
)

func New(dictionary ports.Dictionary) pipeline.Chain[string, core.Word] {
	ask := pipeline.Start("ask", dictionary.Lookup)
	return pipeline.ThenPure(ask, "shout", core.Shout)
}
`,
	"alpha/internal/wiring/wiring.go": `package wiring

import (
	"altune/api/alpha/internal/adapters/web"
	"altune/api/alpha/internal/shell"
)

type Deps struct{}

type Module struct{}

func New(Deps) (*Module, error) {
	shell.New(web.Client{})
	return &Module{}, nil
}
`,
	"beta/beta.go": `package beta

import "altune/api/alpha"

type Deps struct{}

func New(Deps) error {
	_, err := alpha.New(alpha.Deps{})
	return err
}
`,
	"app/app.go": `package app

import "altune/api/beta"

type Deps struct{}

func New(Deps) error { return beta.New(beta.Deps{}) }
`,
}

const alphaDiagrams = "# alpha diagrams\n" +
	"\n" +
	"Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.\n" +
	"\n" +
	"## Outside\n" +
	"\n" +
	"```mermaid\n" +
	"flowchart LR\n" +
	"  m_beta[\"beta\"] -->|1| m_alpha[\"alpha\"]\n" +
	"  m_alpha -->|1| shared[\"shared\"]\n" +
	"  m_alpha --> h_dict_2Eexample_2Eorg([\"dict.example.org\"])\n" +
	"```\n" +
	"\n" +
	"| Shared package | Import lines |\n" +
	"|---|---|\n" +
	"| pipeline | 1 |\n" +
	"\n" +
	"## Inside\n" +
	"\n" +
	"```mermaid\n" +
	"flowchart LR\n" +
	"  door[\"door\"] -->|1| wiring[\"wiring\"]\n" +
	"  wiring -->|1| shell[\"shell\"]\n" +
	"  wiring -->|1| adapters[\"adapters (1)\"]\n" +
	"  shell -->|1| ports[\"ports\"]\n" +
	"  shell -->|1| core[\"core\"]\n" +
	"  ports -->|1| core\n" +
	"  adapters -->|1| core\n" +
	"```\n" +
	"\n" +
	"| Port | Filled by |\n" +
	"|---|---|\n" +
	"| ports.Dictionary | web.Client |\n" +
	"\n" +
	"## Pipeline shell.New\n" +
	"\n" +
	"```mermaid\n" +
	"flowchart LR\n" +
	"  p0(( )) -->|\"string\"| p1[\"ask\"]\n" +
	"  p1 -->|\"core.Word\"| p2[\"shout\"]\n" +
	"  p2 -->|\"core.Word\"| p3(( ))\n" +
	"```\n" +
	"\n" +
	"| Step | Takes | Gives | Tests |\n" +
	"|---|---|---|---|\n" +
	"| ask | string | core.Word | TestClient_LooksUpAWord |\n" +
	"| shout | core.Word | core.Word | TestShout_UpperCasesTheWord |\n"

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func writeExampleTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, exampleTree)
	return dir
}

func runIn(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := run(args, terminal{out: &stdout, err: &stderr}, loadLimit)
	return exit, stdout.String() + stderr.String()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}

func TestRun_WritesADiagramForEveryModule(t *testing.T) {
	dir := writeExampleTree(t)

	exit, output := runIn(t, dir)

	if exit != 0 {
		t.Fatalf("exit = %d, output:\n%s", exit, output)
	}
	for _, module := range []string{"alpha", "beta", "app"} {
		if _, err := os.Stat(filepath.Join(dir, module, "diagrams.md")); err != nil {
			t.Errorf("%s/diagrams.md: %v", module, err)
		}
	}
}

func TestRun_StopsWithExit2WhenADiagramCannotBeWritten(t *testing.T) {
	dir := writeExampleTree(t)
	if err := os.MkdirAll(filepath.Join(dir, "alpha", "diagrams.md", "inside"), 0o750); err != nil {
		t.Fatal(err)
	}

	exit, output := runIn(t, dir)

	if exit != 2 || !strings.Contains(output, "alpha/diagrams.md") {
		t.Errorf("exit = %d, output:\n%s\nwant 2, naming alpha/diagrams.md", exit, output)
	}
}

func TestRun_CheckPassesWhenEveryDiagramIsFresh(t *testing.T) {
	dir := writeExampleTree(t)
	if exit, output := runIn(t, dir); exit != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", exit, output)
	}

	exit, output := runIn(t, "--check", dir)

	if exit != 0 || !strings.Contains(output, "3 diagrams are fresh") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 0, saying the 3 diagrams are fresh", exit, output)
	}
}

func TestRun_CheckFailsOnAStaleDiagramAndNamesItAndTheFix(t *testing.T) {
	dir := writeExampleTree(t)
	if exit, output := runIn(t, dir); exit != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", exit, output)
	}
	stale := filepath.Join(dir, "alpha", "diagrams.md")
	if err := os.WriteFile(stale, []byte(strings.Replace(alphaDiagrams, "|1| m_alpha", "|2| m_alpha", 1)), 0o600); err != nil {
		t.Fatal(err)
	}

	exit, output := runIn(t, "--check", dir)

	if exit != 1 || !strings.Contains(output, "alpha/diagrams.md") || !strings.Contains(output, "go run ./scripts/diagrams .") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 1, naming alpha/diagrams.md and the command that regenerates it", exit, output)
	}
	if !strings.Contains(output, "1 of 3 diagrams is stale; regenerate it with") {
		t.Errorf("--check does not count the one stale diagram of three in the singular; output:\n%s", output)
	}
	if n := strings.Count(output, "go run ./scripts/diagrams"); n != 1 {
		t.Errorf("--check names the command %d times, want once; output:\n%s", n, output)
	}
	if readFile(t, stale) == alphaDiagrams {
		t.Error("--check rewrote the stale file")
	}
}

func TestRun_CheckFailsOnAMissingDiagram(t *testing.T) {
	dir := writeExampleTree(t)
	if exit, output := runIn(t, dir); exit != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", exit, output)
	}
	if err := os.Remove(filepath.Join(dir, "beta", "diagrams.md")); err != nil {
		t.Fatal(err)
	}

	exit, output := runIn(t, "--check", dir)

	if exit != 1 || !strings.Contains(output, "beta/diagrams.md") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 1, naming beta/diagrams.md", exit, output)
	}
}

func TestRun_RefusesWhatItCannotRunAndNamesIt(t *testing.T) {
	cases := []struct {
		name string
		args []string
		says string
	}{
		{name: "an unknown flag", args: []string{"--draw"}, says: "unknown flag --draw"},
		{name: "two folders", args: []string{"one", "two"}, says: "one folder, got one and two"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exit, output := runIn(t, tc.args...)

			if exit != 2 || !strings.Contains(output, tc.says) || !strings.Contains(output, "usage:") {
				t.Errorf("exit = %d, output:\n%s\nwant 2 with the usage, saying %q", exit, output, tc.says)
			}
		})
	}
}

func TestRun_HelpPrintsAShortUsageAndExits0(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exit := run([]string{"--help"}, terminal{out: &stdout, err: &stderr}, loadLimit)

	usageLines := strings.Count(stdout.String(), "\n")
	if exit != 0 || !strings.HasPrefix(stdout.String(), "usage:") || usageLines > 12 || stderr.Len() > 0 {
		t.Errorf("exit = %d, stdout (%d lines):\n%s\nstderr:\n%s\nwant 0 with a usage of at most 12 lines on stdout", exit, usageLines, stdout.String(), stderr.String())
	}
}

func TestRun_FailsWhenItFindsNoModule(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "a write run"},
		{name: "a check run", args: []string{"--check"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"go.mod": exampleTree["go.mod"], "shared/text/text.go": "package text\n"})

			exit, output := runIn(t, append(tc.args, dir)...)

			if exit != 2 || !strings.Contains(output, "no module in "+dir) {
				t.Errorf("exit = %d, output:\n%s\nwant 2, saying it found no module in %s", exit, output, dir)
			}
		})
	}
}

const leftover = "# gamma diagrams\n\nDrawn from the code by `go run ./scripts/diagrams .` in `apps/api`.\n"

func TestRun_NamesADiagramLeftInAFolderThatIsNoModule(t *testing.T) {
	cases := []struct {
		name   string
		folder string
		args   []string
		stale  bool
	}{
		{name: "a root folder, on a write", folder: "gamma"},
		{name: "a root folder, on a check", folder: "gamma", args: []string{"--check"}},
		{name: "a platform folder, on a write", folder: "platform/delta"},
		{name: "a platform folder, on a check", folder: "platform/delta", args: []string{"--check"}},
		{name: "a root folder, on a check that also finds a stale diagram", folder: "gamma", args: []string{"--check"}, stale: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			runIn(t, dir)
			writeFiles(t, dir, map[string]string{tc.folder + "/diagrams.md": leftover})
			if tc.stale {
				writeFiles(t, dir, map[string]string{"alpha/diagrams.md": "# alpha diagrams\n"})
			}

			exit, output := runIn(t, append(tc.args, dir)...)

			if exit != 1 || !strings.Contains(output, tc.folder+"/diagrams.md") || !strings.Contains(output, "no module") {
				t.Errorf("exit = %d, output:\n%s\nwant 1, naming %s/diagrams.md as left in a folder that is no module", exit, output, tc.folder)
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(tc.folder), "diagrams.md")); err != nil {
				t.Errorf("it removed %s/diagrams.md: %v", tc.folder, err)
			}
		})
	}
}

func TestRun_CheckNamesADiagramItCannotReadApartFromAMissingOne(t *testing.T) {
	dir := writeExampleTree(t)
	if exit, output := runIn(t, dir); exit != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", exit, output)
	}
	beta := filepath.Join(dir, "beta", "diagrams.md")
	if err := os.Remove(beta); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(beta, 0o750); err != nil {
		t.Fatal(err)
	}

	exit, output := runIn(t, "--check", dir)

	if exit != 1 || !strings.Contains(output, "cannot read beta/diagrams.md") || strings.Contains(output, "missing") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 1, saying it cannot read beta/diagrams.md and not that it is missing", exit, output)
	}
}

func writeOneModuleTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	tree := map[string]string{}
	for name, body := range exampleTree {
		if !strings.HasPrefix(name, "beta/") && !strings.HasPrefix(name, "app/") {
			tree[name] = body
		}
	}
	writeFiles(t, dir, tree)
	return dir
}

func TestRun_CountsOneDiagramInTheSingular(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		stale bool
		says  string
	}{
		{name: "a write run says it wrote 1 diagram", says: "wrote 1 diagram\n"},
		{name: "a check of a fresh diagram", args: []string{"--check"}, says: "1 diagram is fresh\n"},
		{name: "a check of a stale diagram", args: []string{"--check"}, stale: true, says: "1 of 1 diagram is stale; regenerate it with"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeOneModuleTree(t)
			runIn(t, dir)
			if tc.stale {
				writeFiles(t, dir, map[string]string{"alpha/diagrams.md": "# alpha diagrams\n"})
			}

			_, output := runIn(t, append(tc.args, dir)...)

			if !strings.Contains(output, tc.says) {
				t.Errorf("the run said %q; want %q", output, tc.says)
			}
		})
	}
}

func TestRun_StopsWhenTheLoadPassesItsLimit(t *testing.T) {
	dir := writeExampleTree(t)
	driver := filepath.Join(t.TempDir(), "driver.sh")
	if err := os.WriteFile(driver, []byte("#!/bin/sh\nexec sleep 30\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPACKAGESDRIVER", driver)

	exit, output := runWithin(t, time.Nanosecond, []string{dir})

	if exit != 2 || !strings.Contains(output, "within 1ns") {
		t.Errorf("exit = %d, output:\n%s\nwant 2, naming the 1ns limit", exit, output)
	}
}

const runBound = 20 * time.Second

func runWithin(t *testing.T, limit time.Duration, args []string) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), runBound)
	defer cancel()
	var stdout, stderr bytes.Buffer
	exit := 0
	if !background.WaitWithin(ctx, func() { exit = run(args, terminal{out: &stdout, err: &stderr}, limit) }) {
		t.Fatalf("the run did not end within %s", runBound)
	}
	return exit, stdout.String() + stderr.String()
}
