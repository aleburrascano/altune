package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	"  m_alpha --> h_dict_example_org([\"dict.example.org\"])\n" +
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

func writeExampleTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range exampleTree {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func runIn(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String() + stderr.String()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}

func TestRun_DrawsTheOutsideInsideAndPipelineViewsOfAModule(t *testing.T) {
	dir := writeExampleTree(t)

	code, output := runIn(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, output:\n%s", code, output)
	}
	if got := readFile(t, filepath.Join(dir, "alpha", "diagrams.md")); got != alphaDiagrams {
		t.Errorf("alpha/diagrams.md =\n%s\nwant\n%s", got, alphaDiagrams)
	}
}

func TestRun_WritesADiagramForEveryModule(t *testing.T) {
	dir := writeExampleTree(t)

	code, output := runIn(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, output:\n%s", code, output)
	}
	for _, module := range []string{"alpha", "beta", "app"} {
		if _, err := os.Stat(filepath.Join(dir, module, "diagrams.md")); err != nil {
			t.Errorf("%s/diagrams.md: %v", module, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "shared", "pipeline", "diagrams.md")); err == nil {
		t.Error("shared/pipeline got a diagram, but a shared package is not a module")
	}
}

func TestRun_CheckPassesWhenEveryDiagramIsFresh(t *testing.T) {
	dir := writeExampleTree(t)
	if code, output := runIn(t, dir); code != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", code, output)
	}

	code, output := runIn(t, "--check", dir)

	if code != 0 || !strings.Contains(output, "3 diagrams are fresh") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 0, saying the 3 diagrams are fresh", code, output)
	}
}

func TestRun_CheckFailsOnAStaleDiagramAndNamesItAndTheFix(t *testing.T) {
	dir := writeExampleTree(t)
	if code, output := runIn(t, dir); code != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", code, output)
	}
	stale := filepath.Join(dir, "alpha", "diagrams.md")
	if err := os.WriteFile(stale, []byte(strings.Replace(alphaDiagrams, "|1| m_alpha", "|2| m_alpha", 1)), 0o600); err != nil {
		t.Fatal(err)
	}

	code, output := runIn(t, "--check", dir)

	if code != 1 || !strings.Contains(output, "alpha/diagrams.md") || !strings.Contains(output, "go run ./scripts/diagrams .") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 1, naming alpha/diagrams.md and the command that regenerates it", code, output)
	}
	if readFile(t, stale) == alphaDiagrams {
		t.Error("--check rewrote the stale file")
	}
}

func TestRun_CheckFailsOnAMissingDiagram(t *testing.T) {
	dir := writeExampleTree(t)
	if code, output := runIn(t, dir); code != 0 {
		t.Fatalf("write: exit = %d, output:\n%s", code, output)
	}
	if err := os.Remove(filepath.Join(dir, "beta", "diagrams.md")); err != nil {
		t.Fatal(err)
	}

	code, output := runIn(t, "--check", dir)

	if code != 1 || !strings.Contains(output, "beta/diagrams.md") {
		t.Errorf("--check exit = %d, output:\n%s\nwant 1, naming beta/diagrams.md", code, output)
	}
}

func TestRun_RefusesAnUnknownFlag(t *testing.T) {
	code, output := runIn(t, "--draw")

	if code != 2 || !strings.Contains(output, "usage:") {
		t.Errorf("exit = %d, output:\n%s\nwant 2 with the usage", code, output)
	}
}
