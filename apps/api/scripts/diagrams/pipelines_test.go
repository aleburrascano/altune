package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pipelineRun = `package pipeline

import "context"

func (c Chain[In, Out]) Run(ctx context.Context, in In) (Out, error) { return c.run(ctx, in) }
`

const shellTests = `package shell_test

import (
	"context"
	"testing"

	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/shell"
)

type words struct{}

func (words) Lookup(_ context.Context, text string) (core.Word, error) { return core.Word(text), nil }

func TestNew_RunsTheChain(t *testing.T) {
	if _, err := shell.New(words{}).Run(t.Context(), "hi"); err != nil {
		t.Fatal(err)
	}
}

func TestNew_OnlyBuildsTheChain(t *testing.T) {
	_ = shell.New(words{})
}
`

func writeTreeWithShellTests(t *testing.T) string {
	t.Helper()
	dir := writeExampleTree(t)
	extra := map[string]string{
		"shared/pipeline/run.go":             pipelineRun,
		"alpha/internal/shell/shell_test.go": shellTests,
	}
	for name, body := range extra {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func drawnAlpha(t *testing.T, dir string) string {
	t.Helper()
	code, output := runIn(t, dir)
	if code != 0 {
		t.Fatalf("exit = %d, output:\n%s", code, output)
	}
	return readFile(t, filepath.Join(dir, "alpha", "diagrams.md"))
}

func assertRows(t *testing.T, diagram string, rows ...string) {
	t.Helper()
	for _, row := range rows {
		if !strings.Contains(diagram, row+"\n") {
			t.Errorf("alpha/diagrams.md lacks the row %q; got:\n%s", row, diagram)
		}
	}
}

func TestRun_NamesATestThatRunsTheChainThroughTheCodeThatBuildsIt(t *testing.T) {
	diagram := drawnAlpha(t, writeTreeWithShellTests(t))

	assertRows(t, diagram,
		"| ask | string | core.Word | TestClient_LooksUpAWord, TestNew_RunsTheChain |",
		"| shout | core.Word | core.Word | TestNew_RunsTheChain, TestShout_UpperCasesTheWord |")
}

func TestRun_SaysNoneForAStepThatNoTestRuns(t *testing.T) {
	dir := writeTreeWithShellTests(t)
	for _, name := range []string{"alpha/internal/core/core_test.go", "alpha/internal/adapters/web/web_test.go"} {
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "alpha", "internal", "shell", "shell_test.go"), []byte(strings.ReplaceAll(shellTests, "shell.New(words{}).Run(t.Context(), \"hi\")", "(words{}).Lookup(t.Context(), \"hi\")")), 0o600); err != nil {
		t.Fatal(err)
	}

	diagram := drawnAlpha(t, dir)

	assertRows(t, diagram,
		"| ask | string | core.Word | none |",
		"| shout | core.Word | core.Word | none |")
}

const pipelineThen = `package pipeline

import "context"

func Then[In, Mid, Out any](chain Chain[In, Mid], name string, step func(context.Context, Mid) (Out, error)) Chain[In, Out] {
	return Chain[In, Out]{run: func(ctx context.Context, in In) (Out, error) {
		mid, err := chain.run(ctx, in)
		if err != nil {
			var out Out
			return out, err
		}
		return step(ctx, mid)
	}}
}
`

const shellWithThen = `package shell

import (
	"context"

	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/ports"
	"altune/api/shared/pipeline"
)

func keep(_ context.Context, w core.Word) (core.Word, error) { return w, nil }

func New(dictionary ports.Dictionary) pipeline.Chain[string, core.Word] {
	ask := pipeline.Start("ask", dictionary.Lookup)
	shout := pipeline.ThenPure(ask, "shout", core.Shout)
	return pipeline.Then(shout, "keep", keep)
}
`

func TestRun_DrawsAStepThatTakesTheRequestWithTheTypeItTakesAfterTheContext(t *testing.T) {
	dir := writeExampleTree(t)
	for name, body := range map[string]string{"shared/pipeline/then.go": pipelineThen, "alpha/internal/shell/shell.go": shellWithThen} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	diagram := drawnAlpha(t, dir)

	assertRows(t, diagram, "| keep | core.Word | core.Word | none |")
}
