package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestStepKinds_FitEveryBuilderOfTheRealSharedPipeline(t *testing.T) {
	cfg := &packages.Config{Context: t.Context(), Dir: filepath.Join("..", ".."), Mode: packages.NeedName | packages.NeedTypes}
	loaded, err := packages.Load(cfg, "altune/api/shared/pipeline")
	if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
		t.Fatalf("load altune/api/shared/pipeline: %v %v", err, loaded)
	}
	pipeline := loaded[0].Types

	if bad := builderMismatches(pipeline); len(bad) > 0 {
		t.Errorf("shared/pipeline has builders no step kind fits: %v", bad)
	}
	for name := range stepKinds {
		if pipeline.Scope().Lookup(name) == nil {
			t.Errorf("the step kind %s names no builder of shared/pipeline", name)
		}
	}
}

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
	exit, output := runIn(t, dir)
	if exit != 0 {
		t.Fatalf("exit = %d, output:\n%s", exit, output)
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

const shellBuilder = `package shell

import (
	"context"

	"altune/api/alpha/internal/core"
	"altune/api/shared/pipeline"
)

type Builder struct{}

func echo(_ context.Context, w core.Word) (core.Word, error) { return w, nil }

func (*Builder) Build() pipeline.Chain[core.Word, core.Word] {
	return pipeline.Start("echo", echo)
}
`

func TestRun_TitlesAChainBuiltInAMethodWithItsReceiverType(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/builder.go": shellBuilder})

	diagram := drawnAlpha(t, dir)

	if !strings.Contains(diagram, "\n## Pipeline shell.Builder.Build\n") {
		t.Errorf("alpha/diagrams.md has no pipeline titled shell.Builder.Build; got:\n%s", diagram)
	}
}

func TestRun_ReadsAStepCalledWithExplicitTypeArguments(t *testing.T) {
	cases := []struct {
		name  string
		start string
		then  string
	}{
		{name: "every type argument", start: "pipeline.Start[string, core.Word]", then: "pipeline.ThenPure[string, core.Word, core.Word]"},
		{name: "the first type argument only", start: "pipeline.Start[string]", then: "pipeline.ThenPure[string]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			shell := strings.NewReplacer("pipeline.Start", tc.start, "pipeline.ThenPure", tc.then).Replace(exampleTree["alpha/internal/shell/shell.go"])
			writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shell})

			diagram := drawnAlpha(t, dir)

			assertRows(t, diagram,
				"| ask | string | core.Word | TestClient_LooksUpAWord |",
				"| shout | core.Word | core.Word | TestShout_UpperCasesTheWord |")
		})
	}
}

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

func drawnAlphaWithin(t *testing.T, dir string) string {
	t.Helper()
	if exit, output := runWithin(t, loadLimit, []string{dir}); exit != 0 {
		t.Fatalf("exit = %d, output:\n%s", exit, output)
	}
	return readFile(t, filepath.Join(dir, "alpha", "diagrams.md"))
}

const newBody = "ask := pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(ask, \"shout\", core.Shout)"

func shellWith(extra, body string) string {
	shell := strings.Replace(exampleTree["alpha/internal/shell/shell.go"], newBody, body, 1)
	return strings.Replace(shell, "func New(", extra+"func New(", 1)
}

const holderType = "type holder struct{ steps pipeline.Chain[string, core.Word] }\n\n"

func TestRun_DrawsAChainKeptInAVariableWhole(t *testing.T) {
	cases := []struct {
		name      string
		extra     string
		body      string
		more      map[string]string
		steps     []string
		pipelines int
	}{
		{name: "a chain read, not given a step, inside a later loop", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tfor range []int{1} {\n\t\treturn pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}\n\tpanic(\"no pass\")", steps: []string{"ask", "shout"}},
		{name: "a chain kept in a struct's field by a composite literal", extra: holderType, body: "ask := pipeline.Start(\"ask\", dictionary.Lookup)\n\th := holder{steps: pipeline.ThenPure(ask, \"shout\", core.Shout)}\n\treturn h.steps", steps: []string{"ask", "shout"}},
		{name: "a chain whose Run is taken as a method value", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tb := pipeline.ThenPure(a, \"shout\", core.Shout)\n\t_ = b.Run\n\treturn b", more: map[string]string{"shared/pipeline/run.go": pipelineRun}, steps: []string{"ask", "shout"}},
		{name: "a function literal that builds its own chain whole", body: "build := func() pipeline.Chain[string, core.Word] {\n\t\ta := pipeline.Start(\"ask\", dictionary.Lookup)\n\t\treturn pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}\n\treturn build()", steps: []string{"ask", "shout"}},
		{name: "a statement that reads a chain before it gives it a new value", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tb := a\n\ta, b = pipeline.ThenPure(a, \"shout\", core.Shout), pipeline.ThenPure(a, \"keep\", core.Shout)\n\t_ = a\n\treturn pipeline.ThenPure(b, \"last\", core.Shout)", steps: []string{"ask", "keep", "last"}, pipelines: 2},
		{name: "a chain declared with var and no value, then given one", body: "var a pipeline.Chain[string, core.Word]\n\ta = pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(a, \"shout\", core.Shout)", steps: []string{"ask", "shout"}},
		{name: "a chain given to a step in parentheses", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure((a), \"shout\", core.Shout)", steps: []string{"ask", "shout"}},
		{name: "a function with no step that passes a chain on", extra: "func kept(cs []pipeline.Chain[string, core.Word], c pipeline.Chain[string, core.Word]) []pipeline.Chain[string, core.Word] {\n\treturn append(cs, c)\n}\n\n", body: newBody, steps: []string{"ask", "shout"}},
		{name: "a variable given the chain again feeds the next step", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\treturn pipeline.ThenPure(a, \"again\", core.Shout)", steps: []string{"ask", "shout", "again"}},
		{name: "a chain returned from the variable it was given to", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\treturn a", steps: []string{"ask", "shout"}},
		{name: "a variable given another variable's chain", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tb := a\n\treturn pipeline.ThenPure(b, \"shout\", core.Shout)", steps: []string{"ask", "shout"}},
		{name: "a chain given its steps after an if that ended", body: "if dictionary == nil {\n\t\tpanic(\"no dictionary\")\n\t}\n\ta := pipeline.Start(\"ask\", dictionary.Lookup)\n\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\treturn a", steps: []string{"ask", "shout"}},
		{name: "a chain built whole inside one pass of a loop", body: "for range []int{1} {\n\t\ta := pipeline.Start(\"ask\", dictionary.Lookup)\n\t\treturn pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}\n\tpanic(\"no pass\")", steps: []string{"ask", "shout"}},
		{name: "a chain built whole inside one switch case", body: "switch {\n\tcase dictionary != nil:\n\t\ta := pipeline.Start(\"ask\", dictionary.Lookup)\n\t\treturn pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}\n\tpanic(\"no case\")", steps: []string{"ask", "shout"}},
		{name: "a chain built whole inside one select case", body: "select {\n\tdefault:\n\t\ta := pipeline.Start(\"ask\", dictionary.Lookup)\n\t\treturn pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}", steps: []string{"ask", "shout"}},
		{name: "a chain declared with var", body: "var ask = pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(ask, \"shout\", core.Shout)", steps: []string{"ask", "shout"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			writeFiles(t, dir, tc.more)
			writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shellWith(tc.extra, tc.body)})

			diagram := drawnAlphaWithin(t, dir)

			if n, want := strings.Count(diagram, "\n## Pipeline "), max(tc.pipelines, 1); n != want {
				t.Errorf("alpha/diagrams.md has %d pipelines, want %d; got:\n%s", n, want, diagram)
			}
			for i, name := range tc.steps {
				if box := fmt.Sprintf("p%d[%q]", i+1, name); !strings.Contains(diagram, box) {
					t.Errorf("alpha/diagrams.md does not draw %s as step %d; got:\n%s", name, i+1, diagram)
				}
			}
		})
	}
}

const builderFile = `package pipeline

import "context"

var _ context.Context

func %s {
	var out Chain[In, Out]
	return out
}
`

func TestRun_StopsWhenSharedPipelineHasABuilderItCannotRead(t *testing.T) {
	cases := []struct {
		name    string
		builder string
		says    string
	}{
		{name: "a builder no step kind is named for", builder: "Fork[In, Out any](chain Chain[In, Out], name string, step func(context.Context, Out) (Out, error)) Chain[In, Out]", says: "pipeline.Fork"},
		{name: "a kind's builder whose name is not text", builder: "Then[In, Mid, Out any](chain Chain[In, Mid], name int, step func(context.Context, Mid) (Out, error)) Chain[In, Out]", says: "pipeline.Then"},
		{name: "a kind's builder that takes no chain first", builder: "Then[In, Mid, Out any](from int, name string, step func(context.Context, Mid) (Out, error)) Chain[In, Out]", says: "pipeline.Then"},
		{name: "a kind's builder whose step takes no context", builder: "Then[In, Mid, Out any](chain Chain[In, Mid], name string, step func(Mid) (Out, error)) Chain[In, Out]", says: "pipeline.Then"},
		{name: "a kind's builder whose step takes another first input", builder: "Then[In, Mid, Out any](chain Chain[In, Mid], name string, step func(int, Mid) (Out, error)) Chain[In, Out]", says: "pipeline.Then"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			writeFiles(t, dir, map[string]string{"shared/pipeline/builder.go": fmt.Sprintf(builderFile, tc.builder)})

			exit, output := runIn(t, dir)

			if exit != 2 || !strings.Contains(output, tc.says) {
				t.Errorf("exit = %d, output:\n%s\nwant 2, naming %s", exit, output, tc.says)
			}
		})
	}
}

func TestRun_EscapesAStepNameInItsBoxAndRow(t *testing.T) {
	dir := writeExampleTree(t)
	shell := strings.Replace(exampleTree["alpha/internal/shell/shell.go"], `"shout"`, `"say \"hi\" | now"`, 1)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shell})

	diagram := drawnAlpha(t, dir)

	assertRows(t, diagram, "| say \"hi\" \\| now | core.Word | core.Word | TestShout_UpperCasesTheWord |")
	if !strings.Contains(diagram, `p2["say #quot;hi#quot; | now"]`) {
		t.Errorf("alpha/diagrams.md does not draw the step's box with its quotes escaped; got:\n%s", diagram)
	}
}

const taggedShell = `package shell

import (
	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/ports"
	"altune/api/shared/pipeline"
)

func tag(core.Word) struct {
	A int "json:\"a|b\""
} {
	return struct {
		A int "json:\"a|b\""
	}{}
}

func New(dictionary ports.Dictionary) pipeline.Chain[string, struct {
	A int "json:\"a|b\""
}] {
	ask := pipeline.Start("ask", dictionary.Lookup)
	return pipeline.ThenPure(ask, "tag", tag)
}
`

func TestRun_EscapesAQuoteAndABarInAnArrowLabel(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": taggedShell})

	diagram := drawnAlpha(t, dir)

	want := `p2 -->|"struct{A int #quot;json:\#quot;a#124;b\#quot;#quot;}"| p3(( ))`
	if !strings.Contains(diagram, want) {
		t.Errorf("alpha/diagrams.md does not draw the arrow %s; got:\n%s", want, diagram)
	}
}

const wrapHelper = "func wrap(c pipeline.Chain[string, core.Word], n int) pipeline.Chain[string, core.Word] { return c }\n\n"

func TestRun_StopsWhenAChainGoesThroughACallThatIsNoStep(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "the call given straight to the next step", body: "ask := pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(wrap(pipeline.ThenPure(ask, \"inner\", core.Shout), 1), \"shout\", core.Shout)"},
		{name: "the call kept in a variable first", body: "ask := pipeline.Start(\"ask\", dictionary.Lookup)\n\tw := wrap(ask, 1)\n\treturn pipeline.ThenPure(w, \"shout\", core.Shout)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			old := "func New(dictionary ports.Dictionary) pipeline.Chain[string, core.Word] {\n\task := pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(ask, \"shout\", core.Shout)"
			shell := strings.Replace(exampleTree["alpha/internal/shell/shell.go"], old, wrapHelper+"func New(dictionary ports.Dictionary) pipeline.Chain[string, core.Word] {\n\t"+tc.body, 1)
			writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shell})

			exit, output := runIn(t, dir)

			if exit != 2 || !strings.Contains(output, "wrap") || !strings.Contains(output, "no shared/pipeline step") {
				t.Errorf("exit = %d, output:\n%s\nwant 2, naming the call wrap as no shared/pipeline step", exit, output)
			}
		})
	}
}

const jobsChain = `package jobs

import (
	"context"

	"altune/api/alpha/internal/core"
	"altune/api/shared/pipeline"
)

func keep(_ context.Context, w core.Word) (core.Word, error) { return w, nil }

func New() pipeline.Chain[core.Word, core.Word] { return pipeline.Start("keep", keep) }
`

func TestRun_DrawsThePipelinesOfAModuleInTheOrderOfTheirPackagePaths(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/jobs/jobs.go": jobsChain})

	diagram := drawnAlpha(t, dir)

	jobs, shell := strings.Index(diagram, "## Pipeline jobs.New"), strings.Index(diagram, "## Pipeline shell.New")
	if jobs < 0 || shell < 0 || jobs > shell {
		t.Errorf("alpha/diagrams.md has jobs.New at %d and shell.New at %d; want both, jobs.New first; got:\n%s", jobs, shell, diagram)
	}
}

func TestRun_EscapesANewlineInAStepNameInItsBoxAndRow(t *testing.T) {
	dir := writeExampleTree(t)
	shell := strings.Replace(exampleTree["alpha/internal/shell/shell.go"], `pipeline.Start("ask"`, `pipeline.Start("ask\nfirst"`, 1)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shell})

	diagram := drawnAlpha(t, dir)

	assertRows(t, diagram, "| ask#10;first | string | core.Word | TestClient_LooksUpAWord |")
	if !strings.Contains(diagram, `p1["ask#10;first"]`) {
		t.Errorf("alpha/diagrams.md does not draw the step's box with its newline escaped; got:\n%s", diagram)
	}
}

func TestRun_StopsWhenAChainDependsOnABranch(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "a step added inside an if", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tif dictionary == nil {\n\t\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}\n\treturn pipeline.ThenPure(a, \"keep\", core.Shout)"},
		{name: "a step added in a switch case", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tswitch {\n\tcase dictionary == nil:\n\t\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\t}\n\treturn pipeline.ThenPure(a, \"keep\", core.Shout)"},
		{name: "a step added in one switch case and read in another", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tswitch {\n\tcase dictionary == nil:\n\t\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\tdefault:\n\t\treturn pipeline.ThenPure(a, \"keep\", core.Shout)\n\t}\n\treturn a"},
		{name: "a step added in one select case and read in another", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tvar ready chan int\n\tselect {\n\tcase <-ready:\n\t\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\tdefault:\n\t\treturn pipeline.ThenPure(a, \"keep\", core.Shout)\n\t}\n\treturn a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			old := "ask := pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(ask, \"shout\", core.Shout)"
			writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": strings.Replace(exampleTree["alpha/internal/shell/shell.go"], old, tc.body, 1)})

			exit, output := runIn(t, dir)

			if exit != 2 || !strings.Contains(output, "branch") {
				t.Errorf("exit = %d, output:\n%s\nwant 2, saying the chain depends on a branch", exit, output)
			}
		})
	}
}

func TestRun_StopsWhenAChainGetsAStepInALoop(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "a range loop", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tfor range []int{1, 2} {\n\t\ta = pipeline.ThenPure(a, \"keep\", core.Shout)\n\t}\n\treturn a"},
		{name: "a for loop", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tfor i := 0; i < 2; i++ {\n\t\ta = pipeline.ThenPure(a, \"keep\", core.Shout)\n\t}\n\treturn a"},
		{name: "a function literal", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tagain := func() { a = pipeline.ThenPure(a, \"keep\", core.Shout) }\n\tagain()\n\treturn a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			old := "ask := pipeline.Start(\"ask\", dictionary.Lookup)\n\treturn pipeline.ThenPure(ask, \"shout\", core.Shout)"
			writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": strings.Replace(exampleTree["alpha/internal/shell/shell.go"], old, tc.body, 1)})

			exit, output := runIn(t, dir)

			if exit != 2 || !strings.Contains(output, "loop") {
				t.Errorf("exit = %d, output:\n%s\nwant 2, saying the chain gets a step in a loop", exit, output)
			}
		})
	}
}

const parameterShell = `package shell

import (
	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/ports"
	"altune/api/shared/pipeline"
)

func extend(chain pipeline.Chain[string, core.Word]) pipeline.Chain[string, core.Word] {
	return pipeline.ThenPure(chain, "keep", core.Shout)
}

func New(dictionary ports.Dictionary) pipeline.Chain[string, core.Word] {
	return extend(pipeline.Start("ask", dictionary.Lookup))
}
`

func TestRun_StopsWhenAChainComesInThroughAParameter(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": parameterShell})

	exit, output := runIn(t, dir)

	if exit != 2 || !strings.Contains(output, "chain") || !strings.Contains(output, "no value") {
		t.Errorf("exit = %d, output:\n%s\nwant 2, naming chain as a variable with no value this function gives it", exit, output)
	}
}

const (
	growHelper   = "func grow(c *pipeline.Chain[string, core.Word]) {\n\t*c = pipeline.ThenPure(*c, \"keep\", core.Shout)\n}\n\n"
	blankHelper  = "func blank(c *pipeline.Chain[string, core.Word]) { *c = pipeline.Chain[string, core.Word]{} }\n\n"
	freshHelper  = "func fresh() (int, pipeline.Chain[string, core.Word]) { return 0, pipeline.Chain[string, core.Word]{} }\n\n"
	sharedChain  = "var shared pipeline.Chain[string, core.Word]\n\nfunc reset() { shared = pipeline.Chain[string, core.Word]{} }\n\n"
	pipelineSelf = "package pipeline\n\nfunc (c *Chain[In, Out]) Reset() { *c = Chain[In, Out]{} }\n"
)

func TestRun_StopsWhenAChainCanHoldStepsTheCodeDoesNotShowInOrder(t *testing.T) {
	cases := []struct {
		name  string
		extra string
		body  string
		more  map[string]string
		at    string
	}{
		{name: "a goto that runs a step again with no if", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\ti := 0\nagain:\n\ta = pipeline.ThenPure(a, \"keep\", core.Shout)\n\ti++\n\tif i < 2 {\n\t\tgoto again\n\t}\n\treturn pipeline.ThenPure(a, \"last\", core.Shout)", at: "again:"},
		{name: "a goto that skips a step", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tif dictionary == nil {\n\t\tgoto end\n\t}\n\ta = pipeline.ThenPure(a, \"keep\", core.Shout)\nend:\n\treturn a", at: "end:"},
		{name: "a step given through a pointer in a loop", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tp := &a\n\tfor range []int{1, 2} {\n\t\t*p = pipeline.ThenPure(*p, \"keep\", core.Shout)\n\t}\n\treturn pipeline.ThenPure(a, \"last\", core.Shout)", at: "p := &a"},
		{name: "a helper that gives a step through a pointer", extra: growHelper, body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tfor range []int{1, 2} {\n\t\tgrow(&a)\n\t}\n\treturn pipeline.ThenPure(a, \"last\", core.Shout)", at: "*c = pipeline"},
		{name: "a chain's address given once to a helper with no step", extra: blankHelper, body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tblank(&a)\n\treturn pipeline.ThenPure(a, \"last\", core.Shout)", at: "blank(&a)"},
		{name: "a step given to a struct's field", extra: holderType, body: "h := holder{steps: pipeline.Start(\"ask\", dictionary.Lookup)}\n\th.steps = pipeline.ThenPure(h.steps, \"keep\", core.Shout)\n\treturn pipeline.ThenPure(h.steps, \"last\", core.Shout)", at: "h.steps = pipeline"},
		{name: "a step given to a slice's element", body: "cs := []pipeline.Chain[string, core.Word]{pipeline.Start(\"ask\", dictionary.Lookup)}\n\tcs[0] = pipeline.ThenPure(cs[0], \"keep\", core.Shout)\n\treturn cs[0]", at: "cs[0] = pipeline"},
		{name: "a function literal that reads a chain given a step after it", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\tlater := func() pipeline.Chain[string, core.Word] { return pipeline.ThenPure(a, \"keep\", core.Shout) }\n\ta = pipeline.ThenPure(a, \"shout\", core.Shout)\n\t_ = a\n\treturn later()", at: "later := func()"},
		{name: "a step called through a function value", body: "then := pipeline.ThenPure[string, core.Word, core.Word]\n\treturn then(pipeline.Start(\"ask\", dictionary.Lookup), \"keep\", core.Shout)", at: "return then("},
		{name: "every step called through a function value", body: "start := pipeline.Start[string, core.Word]\n\tthen := pipeline.ThenPure[string, core.Word, core.Word]\n\treturn then(start(\"ask\", dictionary.Lookup), \"keep\", core.Shout)", at: "start :="},
		{name: "a builder kept in a variable and never called", body: "unused := pipeline.ThenPure[string, core.Word, core.Word]\n\t_ = unused\n\t" + newBody, at: "unused :="},
		{name: "a builder passed to a function that calls no step", extra: "func use(any) {}\n\nfunc hand() { use(pipeline.ThenPure[string, core.Word, core.Word]) }\n\n", body: newBody, at: "func hand"},
		{name: "a builder put in a struct", body: "b := struct{ start any }{start: pipeline.Start[string, core.Word]}\n\t_ = b\n\t" + newBody, at: "b := struct"},
		{name: "a builder put in a slice", body: "fs := []any{pipeline.ThenPure[string, core.Word, core.Word]}\n\t_ = fs\n\t" + newBody, at: "fs := []any"},
		{name: "a builder named outside any function", extra: "var builders = []any{pipeline.Start[string, core.Word]}\n\n", body: newBody, at: "var builders"},
		{name: "a step called outside any function", extra: "var early = pipeline.ThenPure(pipeline.Chain[string, core.Word]{}, \"early\", core.Shout)\n\n", body: newBody, at: "var early"},
		{name: "a chain given two values by one call", extra: freshHelper, body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\t_, a = fresh()\n\treturn pipeline.ThenPure(a, \"last\", core.Shout)", at: "_, a = fresh()"},
		{name: "a step in a for loop's post statement", body: "for a := pipeline.Start(\"ask\", dictionary.Lookup); dictionary != nil; a = pipeline.ThenPure(a, \"keep\", core.Shout) {\n\t\treturn a\n\t}\n\tpanic(\"no pass\")", at: "for a :="},
		{name: "a package variable that another call may change", extra: sharedChain, body: "shared = pipeline.Start(\"ask\", dictionary.Lookup)\n\treset()\n\treturn pipeline.ThenPure(shared, \"last\", core.Shout)", at: "shared = pipeline.Start"},
		{name: "a method that takes the chain's address", body: "a := pipeline.Start(\"ask\", dictionary.Lookup)\n\ta.Reset()\n\treturn pipeline.ThenPure(a, \"last\", core.Shout)", more: map[string]string{"shared/pipeline/reset.go": pipelineSelf}, at: "a.Reset()"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeExampleTree(t)
			writeFiles(t, dir, tc.more)
			shell := shellWith(tc.extra, tc.body)
			writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shell})
			before, _, found := strings.Cut(shell, tc.at)
			if !found {
				t.Fatalf("shell.go has no %q", tc.at)
			}
			place := fmt.Sprintf("shell.go:%d:", strings.Count(before, "\n")+1)

			exit, output := runIn(t, dir)

			if exit != 2 || !strings.Contains(output, place) {
				t.Errorf("exit = %d, output:\n%s\nwant 2, naming %s", exit, output, place)
			}
		})
	}
}

const lookalikeThen = `package core

func Then(n int, name string, f func(int) int) int { return f(n) }
`

const lookalikeCall = `package shell

import "altune/api/alpha/internal/core"

func twice(n int) int { return 2 * n }

func Doubled() int { return core.Then(1, "lookalike", twice) }
`

func TestRun_ReadsAStepOnlyFromACallToSharedPipeline(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/core/then.go": lookalikeThen, "alpha/internal/shell/double.go": lookalikeCall})

	diagram := drawnAlpha(t, dir)

	if strings.Contains(diagram, "lookalike") {
		t.Errorf("alpha/diagrams.md draws a call to core.Then as a step of a chain; got:\n%s", diagram)
	}
	assertRows(t, diagram, "| shout | core.Word | core.Word | TestShout_UpperCasesTheWord |")
}
