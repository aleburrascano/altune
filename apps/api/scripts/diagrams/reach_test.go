package main

import (
	"slices"
	"strings"
	"testing"
)

const helperTests = `package shell_test

import (
	"testing"

	"altune/api/alpha/internal/shell"
)

func countDown(n int) int {
	if n == 0 {
		return 0
	}
	return countDown(n - 1)
}

func TestNew_RunsTheChainAfterAHelperThatCallsItself(t *testing.T) {
	if countDown(2) != 0 {
		t.Fatal("not zero")
	}
	if _, err := shell.New(words{}).Run(t.Context(), "hi"); err != nil {
		t.Fatal(err)
	}
}
`

const rootTests = `package alpha_test

import (
	"context"
	"testing"

	"altune/api/alpha/internal/core"
	"altune/api/alpha/internal/shell"
)

type words struct{}

func (words) Lookup(_ context.Context, text string) (core.Word, error) { return core.Word(text), nil }

func TestAlpha_RunsTheChainFromTheModuleFolder(t *testing.T) {
	if _, err := shell.New(words{}).Run(t.Context(), "hi"); err != nil {
		t.Fatal(err)
	}
}
`

func testsCell(t *testing.T, diagram, step string) []string {
	t.Helper()
	for line := range strings.Lines(diagram) {
		if rest, ok := strings.CutPrefix(line, "| "+step+" | "); ok {
			cells := strings.Split(strings.TrimSuffix(strings.TrimSpace(rest), " |"), " | ")
			return strings.Split(cells[len(cells)-1], ", ")
		}
	}
	t.Fatalf("alpha/diagrams.md has no row for the step %s; got:\n%s", step, diagram)
	return nil
}

func TestRun_CreditsAStepToTheTestsThatReachIt(t *testing.T) {
	dir := writeTreeWithShellTests(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/helper_test.go": helperTests, "alpha/alpha_test.go": rootTests})
	diagram := drawnAlpha(t, dir)
	cases := []struct {
		name  string
		step  string
		test  string
		named bool
	}{
		{name: "a test that calls the step's function is named", step: "shout", test: "TestShout_UpperCasesTheWord", named: true},
		{name: "a test of a type that fills the port the step calls is named", step: "ask", test: "TestClient_LooksUpAWord", named: true},
		{name: "a test that only builds the chain is not named", step: "ask", test: "TestNew_OnlyBuildsTheChain", named: false},
		{name: "a test whose helper calls itself is named", step: "ask", test: "TestNew_RunsTheChainAfterAHelperThatCallsItself", named: true},
		{name: "an outside test in the module's own folder is named", step: "shout", test: "TestAlpha_RunsTheChainFromTheModuleFolder", named: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tests := testsCell(t, diagram, tc.step)
			if slices.Contains(tests, tc.test) != tc.named {
				t.Errorf("the %s step names %v; want %s named: %v", tc.step, tests, tc.test, tc.named)
			}
		})
	}
}

const genericBox = `package core

type Box[T any] struct{}

func (Box[T]) Keep(v T) T { return v }
`

const genericBoxTest = `package core_test

import (
	"testing"

	"altune/api/alpha/internal/core"
)

func TestBox_KeepsTheValue(t *testing.T) {
	if (core.Box[core.Word]{}).Keep("a") != "a" {
		t.Fatal("changed the value")
	}
}
`

func TestRun_NamesTheTestOfAStepThatIsAMethodOfAGenericType(t *testing.T) {
	dir := writeExampleTree(t)
	shell := strings.Replace(exampleTree["alpha/internal/shell/shell.go"], `"shout", core.Shout)`, `"keep", core.Box[core.Word]{}.Keep)`, 1)
	writeFiles(t, dir, map[string]string{
		"alpha/internal/shell/shell.go":   shell,
		"alpha/internal/core/box.go":      genericBox,
		"alpha/internal/core/box_test.go": genericBoxTest,
	})

	diagram := drawnAlpha(t, dir)

	assertRows(t, diagram, "| keep | core.Word | core.Word | TestBox_KeepsTheValue |")
}

const concreteStepShell = `package shell

import (
	"altune/api/alpha/internal/adapters/web"
	"altune/api/alpha/internal/core"
	"altune/api/shared/pipeline"
)

func New(client web.Client) pipeline.Chain[string, core.Word] {
	ask := pipeline.Start("ask", client.Lookup)
	return pipeline.ThenPure(ask, "shout", core.Shout)
}
`

const throughThePortTest = `package shell_test

import (
	"testing"

	"altune/api/alpha/internal/adapters/web"
	"altune/api/alpha/internal/ports"
)

func lookUp(t *testing.T, d ports.Dictionary) {
	t.Helper()
	if _, err := d.Lookup(t.Context(), "hi"); err != nil {
		t.Fatal(err)
	}
}

func TestDictionary_LooksUpThroughThePort(t *testing.T) {
	lookUp(t, web.Client{})
}
`

func TestRun_NamesATestThatReachesAConcreteStepThroughThePortItFills(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{
		"alpha/internal/shell/shell.go":     concreteStepShell,
		"alpha/internal/shell/port_test.go": throughThePortTest,
	})

	diagram := drawnAlpha(t, dir)

	if tests := testsCell(t, diagram, "ask"); !slices.Contains(tests, "TestDictionary_LooksUpThroughThePort") {
		t.Errorf("the ask step names %v; want TestDictionary_LooksUpThroughThePort among them", tests)
	}
}

func TestRun_NamesTheTestsThatRunAStepGivenAsAFunctionLiteral(t *testing.T) {
	dir := writeTreeWithShellTests(t)
	shell := strings.Replace(exampleTree["alpha/internal/shell/shell.go"], "core.Shout)", "func(w core.Word) core.Word { return w })", 1)
	writeFiles(t, dir, map[string]string{"alpha/internal/shell/shell.go": shell})

	diagram := drawnAlpha(t, dir)

	assertRows(t, diagram, "| shout | core.Word | core.Word | TestNew_RunsTheChain |")
}
