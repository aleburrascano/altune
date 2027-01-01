package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func lint(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String() + stderr.String()
}

const enums = `package core

type Phase uint8

const (
	Idle Phase = iota
	Busy
)

type Event uint8

const (
	Start Event = iota
	Stop
)

type Machine struct{ phase Phase }
`

const switchNext = `package core

func (m Machine) Next(ev Event) Machine {
	switch ev {
	case Start:
		return Machine{phase: Busy}
	case Stop:
		return Machine{}
	}
	return m
}
`

const tableNext = `package core

type guard uint8

const (
	always guard = iota
	whenIdle
)

func (g guard) holds(m Machine) bool { return g == always || m.phase == Idle }

var moves = []struct {
	from  Phase
	event Event
	guard guard
	to    Phase
}{
	{Idle, Start, whenIdle, Busy},
	{Busy, Stop, always, Idle},
}

func (m Machine) Next(ev Event) Machine {
	for _, mv := range moves {
		if mv.from == m.phase && mv.event == ev && mv.guard.holds(m) {
			return Machine{phase: mv.to}
		}
	}
	return m
}
`

const lambdaGuardNext = `package core

type move struct {
	From  Phase
	Event Event
	Guard func(Machine) bool
	To    Phase
}

var moves = []move{
	{Idle, Start, func(Machine) bool { return true }, Busy},
}

func (m Machine) Next(ev Event) Machine {
	for _, mv := range moves {
		if mv.From == m.phase && mv.Event == ev && mv.Guard(m) {
			return Machine{phase: mv.To}
		}
	}
	return m
}
`

func TestAPlantedSwitchTransitionInAModuleFailsWithItsPlace(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	writeFile(t, dir, "orders/internal/core/next.go", switchNext)

	code, out := lint(t, dir)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, out)
	}
	if !strings.Contains(out, "next.go:3: transition Machine.Next: broken") || !strings.Contains(out, "broken in modules: 1") {
		t.Fatalf("output does not name the planted place:\n%s", out)
	}
}

func TestATransitionThatLooksTheMoveUpInANamedGuardTableIsFine(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	writeFile(t, dir, "orders/internal/core/next.go", tableNext)

	code, out := lint(t, "--list", dir)

	if code != 0 || !strings.Contains(out, "transition Machine.Next: fine, looks the move up in table moves") {
		t.Fatalf("exit = %d, want 0 and a fine place; output:\n%s", code, out)
	}
	if code, out := lint(t, dir); code != 0 {
		t.Fatalf("check exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestATableWithAnUnnamedGuardIsBroken(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	writeFile(t, dir, "orders/internal/core/next.go", lambdaGuardNext)

	code, out := lint(t, dir)

	if code != 1 || !strings.Contains(out, "table moves has an unnamed guard at line 11") {
		t.Fatalf("exit = %d, want 1 naming the unnamed guard; output:\n%s", code, out)
	}
}

func TestFunctionsThatTakeAnEventButMoveNoStateAreSkipped(t *testing.T) {
	nearMisses := map[string]string{
		"returns an error":         "package core\n\nfunc (e Event) Validate() error { return nil }\n",
		"returns another type":     "package core\n\nfunc (m Machine) Label(ev Event) string { return \"\" }\n",
		"takes a struct event":     "package core\n\ntype OrderEvent struct{ ID string }\n\nfunc (m Machine) Apply(ev OrderEvent) Machine { return m }\n",
		"delegates to a core move": "package core\n\ntype moved uint8\n\nconst (\n\tstayed moved = iota\n\tbegan\n)\n\ntype Runner struct{ m Machine }\n\nfunc (r *Runner) move(ev Event) moved { return stayed }\n",
	}
	for name, body := range nearMisses {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "orders/internal/core/machine.go", enums)
			writeFile(t, dir, "orders/internal/core/other.go", body)

			code, out := lint(t, "--list", dir)

			if code != 0 || !strings.Contains(out, "state-moving places: 0,") {
				t.Fatalf("exit = %d, want 0 places; output:\n%s", code, out)
			}
		})
	}
}

func TestAFreeTransitionOverAnImportedEnumIsFound(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "shared/kinds/kinds.go", "package kinds\n\ntype Status int\n\nconst (\n\tOpen Status = iota\n\tShut\n)\n\ntype DoorEvent int\n\nconst (\n\tPush DoorEvent = iota\n\tPull\n)\n")
	writeFile(t, dir, "doors/internal/core/move.go", "package core\n\nimport \"altune/api/shared/kinds\"\n\nfunc Move(from kinds.Status, ev kinds.DoorEvent) (kinds.Status, error) {\n\tif ev == kinds.Push {\n\t\treturn kinds.Shut, nil\n\t}\n\treturn from, nil\n}\n")

	code, out := lint(t, dir)

	if code != 1 || !strings.Contains(out, "move.go:5: transition Move: broken") {
		t.Fatalf("exit = %d, want 1 naming Move; output:\n%s", code, out)
	}
}

func TestATransitionOutsideAModuleIsNotSureAndNeverFails(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "shared/core/machine.go", enums)
	writeFile(t, dir, "shared/core/next.go", switchNext)

	code, out := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
	if _, listed := lint(t, "--list", dir); !strings.Contains(listed, "transition Machine.Next: not sure, in a folder that holds no module") {
		t.Fatalf("list does not show the shared place as not sure:\n%s", listed)
	}
}

func TestAFieldTwoFunctionsSetToAStateConstantIsListedAsNotSure(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	writeFile(t, dir, "orders/internal/core/set.go", "package core\n\nfunc (m *Machine) begin() { m.phase = Busy }\n\nfunc (m *Machine) end() { m.phase = Idle }\n\nfunc (m *Machine) once() { m.phase = Busy; m.phase = Idle }\n")
	writeFile(t, dir, "orders/internal/core/one.go", "package core\n\ntype Other struct{ p Phase }\n\nfunc (o *Other) only() { o.p = Busy; o.p = Idle }\n")

	code, out := lint(t, "--list", dir)

	if code != 0 || !strings.Contains(out, "scattered field phase (orders/internal/core.Phase): not sure, set to a state constant in Machine.begin, Machine.end, Machine.once") {
		t.Fatalf("exit = %d, want the scattered field listed; output:\n%s", code, out)
	}
	if strings.Contains(out, "field p ") || !strings.Contains(out, "state-moving places: 1,") {
		t.Fatalf("a field one function sets was listed:\n%s", out)
	}
	if code, out := lint(t, dir); code != 0 {
		t.Fatalf("a scattered field failed the check: exit %d\n%s", code, out)
	}
}

func TestAFieldOneFunctionBuildsAndAnotherSetsIsListedButOneOnlyEverBuiltIsNot(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	writeFile(t, dir, "orders/internal/shell/log.go", "package shell\n\nimport \"altune/api/orders/internal/core\"\n\ntype job struct {\n\tState core.Phase\n\tKind  core.Phase\n}\n\nfunc register() *job { return &job{State: core.Idle, Kind: core.Idle} }\n\nfunc start(j *job) { j.State = core.Busy }\n\nfunc other() job { return job{Kind: core.Busy} }\n")

	code, out := lint(t, "--list", dir)

	if code != 0 || !strings.Contains(out, "scattered field State (orders/internal/core.Phase): not sure, set to a state constant in register, start") {
		t.Fatalf("exit = %d, want the built-then-set field listed; output:\n%s", code, out)
	}
	if strings.Contains(out, "field Kind ") || !strings.Contains(out, "state-moving places: 1,") {
		t.Fatalf("a field only literals set was listed:\n%s", out)
	}
}

func TestALoopOverTheTableThatDecidesNothingIsBroken(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	body := strings.Replace(tableNext, "func (m Machine) Next(ev Event) Machine {\n\tfor _, mv := range moves {\n\t\tif mv.from == m.phase && mv.event == ev && mv.guard.holds(m) {\n\t\t\treturn Machine{phase: mv.to}\n\t\t}\n\t}\n\treturn m\n}", "func (m Machine) Next(ev Event) Machine {\n\tfor range moves {\n\t}\n\tif ev == Start {\n\t\treturn Machine{phase: Busy}\n\t}\n\treturn m\n}", 1)
	if body == tableNext {
		t.Fatal("the fixture did not change")
	}
	writeFile(t, dir, "orders/internal/core/next.go", body)

	code, out := lint(t, dir)

	if code != 1 || !strings.Contains(out, "transition Machine.Next: broken") {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, out)
	}
}

func TestTheSameTreeGivesTheSameListTwice(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "orders/internal/core/machine.go", enums)
	writeFile(t, dir, "orders/internal/core/next.go", switchNext)
	writeFile(t, dir, "shared/core/machine.go", enums)
	writeFile(t, dir, "shared/core/next.go", tableNext)

	_, first := lint(t, "--list", dir)
	_, second := lint(t, "--list", dir)

	if first != second || !strings.Contains(first, "state-moving places: 2, broken in modules: 1") {
		t.Fatalf("runs differ or miscount:\n%s\n---\n%s", first, second)
	}
}

func TestBadArgumentsExitTwo(t *testing.T) {
	for name, args := range map[string][]string{"no dir": nil, "two dirs": {"a", "b"}, "unknown flag": {"--x", "a"}, "missing dir": {"/does/not/exist"}} {
		t.Run(name, func(t *testing.T) {
			if code, out := lint(t, args...); code != 2 {
				t.Fatalf("exit = %d, want 2; output:\n%s", code, out)
			}
		})
	}
}
