package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func lint(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func newTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example/api\n\ngo 1.26\n")
	writeFile(t, dir, "internal/lib/lib.go", "package lib\n\nconst Door = 1\n\nconst hidden = 2\n\nfunc Open() {}\n\ntype Thing struct{}\n\nfunc (Thing) Method() {}\n")
	writeFile(t, dir, "internal/lib/second_door.go", "package lib\n")
	writeFile(t, dir, "internal/lib/service/track/track.go", "package track\n")
	writeFile(t, dir, "internal/lib/internal/core/core.go", "package core\n")
	writeFile(t, dir, "internal/app/app.go", "package app\n")
	return dir
}

func TestSummaryListsEachModulesDoorAndHowMuchOfItIsUsed(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir, "internal/platform/clock/clock.go", "package clock\n\nfunc Now() {}\n")
	writeFile(t, dir, "internal/platform/ids/ids.go", "package ids\n")

	code, out, _ := lint(t, "--summary", dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
	for _, want := range []string{
		"lib: 3 exported at the root, 0 used outside by production code, 0 used outside only by tests, 3 unused outside; 0 production imports of test support",
		"platform/clock: 1 exported at the root",
		"platform/ids: 0 exported at the root",
		"app: 0 exported at the root",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("summary missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "platform: ") {
		t.Fatalf("the grouping directory itself is not a module:\n%s", out)
	}
}

func TestTheTestDoorIsOnlyForTestFiles(t *testing.T) {
	cases := map[string]struct {
		name, body string
		want       int
	}{
		"app's test file":                        {"internal/app/o_test.go", "package app\n\nimport _ \"example/api/internal/lib/libtest\"\n", 0},
		"app's production":                       {"internal/app/o.go", "package app\n\nimport _ \"example/api/internal/lib/libtest\"\n", 1},
		"its own production code":                {"internal/lib/l2.go", "package lib\n\nimport _ \"example/api/internal/lib/libtest\"\n", 1},
		"its own test file":                      {"internal/lib/l2_test.go", "package lib\n\nimport _ \"example/api/internal/lib/libtest\"\n", 0},
		"a test-prefixed module in product":      {"internal/app/o.go", "package app\n\nimport _ \"example/api/internal/shared/testdb\"\n", 0},
		"a nested test package in a test":        {"internal/lib/l2_test.go", "package lib\n\nimport _ \"example/api/internal/lib/internal/adapters/contracttest\"\n", 0},
		"a nested test package in product":       {"internal/lib/l2.go", "package lib\n\nimport _ \"example/api/internal/lib/internal/adapters/contracttest\"\n", 1},
		"a nested one from another test package": {"internal/lib/libtest/t2.go", "package libtest\n\nimport _ \"example/api/internal/lib/internal/adapters/contracttest\"\n", 0},
		"a test-suffixed module in a test":       {"internal/app/o_test.go", "package app\n\nimport _ \"example/api/internal/shared/slowclienttest\"\n", 0},
		"a test-suffixed module in product":      {"internal/app/o.go", "package app\n\nimport _ \"example/api/internal/shared/slowclienttest\"\n", 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir, "internal/lib/libtest/libtest.go", "package libtest\n")
			writeFile(t, dir, "internal/shared/testdb/testdb.go", "package testdb\n")
			writeFile(t, dir, "internal/lib/internal/adapters/contracttest/c.go", "package contracttest\n")
			writeFile(t, dir, "internal/shared/slowclienttest/s.go", "package slowclienttest\n")
			writeFile(t, dir, tc.name, tc.body)

			code, out, _ := lint(t, dir)

			if (code == 1) != (tc.want == 1) || !strings.Contains(out, "unused root exports: "+strconv.Itoa(tc.want)) {
				t.Fatalf("exit = %d, want %d violations; output:\n%s", code, tc.want, out)
			}
		})
	}
}

func importTree(t *testing.T) string {
	t.Helper()
	dir := newTree(t)
	writeFile(t, dir, "internal/search/search.go", "package search\n")
	writeFile(t, dir, "internal/search/internal/domain/d.go", "package domain\n")
	writeFile(t, dir, "internal/platform/auth/auth.go", "package auth\n")
	writeFile(t, dir, "internal/platform/leader/leader.go", "package leader\n")
	writeFile(t, dir, "internal/platform/outbound/outbound.go", "package outbound\n")
	writeFile(t, dir, "internal/platform/outbound/internal/egress/e.go", "package egress\n")
	writeFile(t, dir, "internal/shared/clock/clock.go", "package clock\n")
	writeFile(t, dir, "internal/shared/clock/clocktest/clocktest.go", "package clocktest\n")
	writeFile(t, dir, "internal/shared/clock/sub/sub.go", "package sub\n")
	writeFile(t, dir, "internal/shared/ids/ids.go", "package ids\n")
	writeFile(t, dir, "cmd/api/main.go", "package main\n")
	return dir
}

func TestModulesImportOnlyThemselvesAndShared(t *testing.T) {
	const pre = "example/api/internal/"
	cases := map[string]struct {
		file, imports string
		want          string
	}{
		"a feature imports another feature's door":        {"internal/lib/l2.go", pre + "search", "lib imports module search"},
		"a feature imports a platform module":             {"internal/lib/l2.go", pre + "platform/auth", "lib imports module platform/auth"},
		"a platform module imports a feature":             {"internal/platform/auth/a2.go", pre + "lib", "platform/auth imports module lib"},
		"a platform module imports another platform one":  {"internal/platform/auth/a2.go", pre + "platform/leader", "platform/auth imports module platform/leader"},
		"a test file of a feature imports another":        {"internal/lib/l2_test.go", pre + "search", "lib imports module search"},
		"a test door imports another module":              {"internal/lib/libtest/t2.go", pre + "search", "internal/lib/libtest imports module search"},
		"a feature imports shared":                        {"internal/lib/l2.go", pre + "shared/ids", ""},
		"a feature imports outbound":                      {"internal/lib/l2.go", pre + "platform/outbound", ""},
		"a platform module imports outbound":              {"internal/platform/auth/a2.go", pre + "platform/outbound", ""},
		"a module imports its own inner package":          {"internal/lib/l2.go", pre + "lib/internal/core", ""},
		"app imports a feature":                           {"internal/app/a2.go", pre + "lib", ""},
		"app imports a platform module":                   {"internal/app/a2.go", pre + "platform/auth", ""},
		"a bridge imports two features":                   {"internal/app/internal/adapters/libfromsearch/b.go", pre + "search", ""},
		"cmd imports a door":                              {"cmd/api/m2.go", pre + "lib", ""},
		"a shared package imports a feature":              {"internal/shared/ids/i2.go", pre + "lib", "shared package internal/shared/ids imports module lib"},
		"a shared package imports a platform module":      {"internal/shared/ids/i2.go", pre + "platform/auth", "shared package internal/shared/ids imports module platform/auth"},
		"a shared package imports another shared package": {"internal/shared/ids/i2.go", pre + "shared/clock", ""},
		"app imports an inner package":                    {"internal/app/a2.go", pre + "lib/internal/core", "an inner package of module lib"},
		"cmd imports an inner package":                    {"cmd/api/m2.go", pre + "search/internal/domain", "an inner package of module search"},
		"anyone imports a shared sub-package":             {"internal/app/a2.go", pre + "shared/clock/sub", "an inner package of module shared/clock"},
		"anyone imports the test door":                    {"internal/app/a2_test.go", pre + "shared/clock/clocktest", ""},
		"anyone imports an inner package of outbound":     {"internal/app/a2.go", pre + "platform/outbound/internal/egress", "an inner package of module platform/outbound"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := importTree(t)
			writeFile(t, dir, tc.file, "package x\n\nimport _ \""+tc.imports+"\"\n")

			code, out, _ := lint(t, dir)

			switch {
			case tc.want == "" && code != 0:
				t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
			case tc.want != "" && (code != 1 || !strings.Contains(out, tc.want) || !strings.Contains(out, "unused root exports: 1")):
				t.Fatalf("exit = %d, want 1 with %q; output:\n%s", code, tc.want, out)
			}
		})
	}
}

func TestAGroupIsAFolderWithNoDoorAndNoInternal(t *testing.T) {
	dir := importTree(t)
	writeFile(t, dir, "internal/infra/db/db.go", "package db\n")
	writeFile(t, dir, "internal/lib/l2.go", "package lib\n\nimport _ \"example/api/internal/infra/db\"\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "lib imports module infra/db") {
		t.Fatalf("exit = %d, want a violation naming the module infra/db:\n%s", code, out)
	}
}

func TestSummaryCountsRootIdentifiersUsedOutsideTheModule(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir, "internal/app/o.go", "package app\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Open\n")
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport l \"example/api/internal/lib\"\n\nvar _ = l.Thing{}\n")
	writeFile(t, dir, "internal/lib/lib2.go", "package lib\n\nvar _ = Door\n")

	code, out, _ := lint(t, "--summary", dir)

	want := "lib: 3 exported at the root, 1 used outside by production code, 1 used outside only by tests, 1 unused outside"
	if code != 0 || !strings.Contains(out, want) {
		t.Fatalf("exit = %d, missing %q:\n%s", code, want, out)
	}
}

func TestCleanTreeExitsZero(t *testing.T) {
	code, out, _ := lint(t, newTree(t))

	if code != 0 || !strings.Contains(out, "unused root exports: 0") {
		t.Fatalf("exit = %d, output:\n%s", code, out)
	}
}

func TestBadInputExitsTwo(t *testing.T) {
	if code, _, _ := lint(t, "--nope"); code != 2 {
		t.Fatalf("unknown flag: exit = %d, want 2", code)
	}
	if code, _, stderr := lint(t, t.TempDir()); code != 2 || !strings.Contains(stderr, "lintdoors:") {
		t.Fatalf("no go.mod: exit = %d, stderr %q", code, stderr)
	}
}

func TestAShadowedPackageNameIsNotAUse(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir, "internal/app/o.go", "package app\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Open\n\nfunc f() {\n\tlib := struct{ Door int }{}\n\t_ = lib.Door\n}\n")

	_, out, _ := lint(t, "--summary", dir)

	want := "lib: 3 exported at the root, 1 used outside by production code, 0 used outside only by tests, 2 unused outside"
	if !strings.Contains(out, want) {
		t.Fatalf("missing %q:\n%s", want, out)
	}
}

func TestExportsListsRootNamesNoFileOutsideTheModuleUses(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir, "internal/lib/lib_test.go", "package lib_test\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Thing{}\n")
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Open\n")

	code, out, _ := lint(t, "--exports", dir)

	if code != 1 {
		t.Fatalf("exit = %d, want 1:\n%s", code, out)
	}
	if !strings.Contains(out, filepath.Join(dir, "internal", "lib", "lib.go")+":3:7: Door is exported by module lib") {
		t.Fatalf("Door is not listed with its position:\n%s", out)
	}
	if !strings.Contains(out, filepath.Join(dir, "internal", "lib", "lib.go")+":9:6: Thing is exported by module lib") {
		t.Fatalf("a name only the module's own tests use is not listed:\n%s", out)
	}
	if strings.Contains(out, "Open is exported") {
		t.Fatalf("a name another module's test uses must stay:\n%s", out)
	}
	if !strings.Contains(out, "unused root exports: 2") {
		t.Fatalf("count missing:\n%s", out)
	}
	if code, _, _ := lint(t, dir); code != 0 {
		t.Fatalf("without --exports the rule is off, exit = %d", code)
	}
}

func TestExportsKeepsNamesTheModulesOwnSubpackagesAndTestDoorUse(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir, "internal/lib/libtest/libtest.go", "package libtest\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Door\n")

	_, out, _ := lint(t, "--exports", dir)

	if strings.Contains(out, "Door is exported") {
		t.Fatalf("Door is used by the module's own test door and must stay exported:\n%s", out)
	}
	if !strings.Contains(out, "Open is exported") {
		t.Fatalf("Open is used by nobody and must be listed:\n%s", out)
	}
}

func flatTree(t *testing.T) string {
	t.Helper()
	dir := newTree(t)
	if err := os.Remove(filepath.Join(dir, "internal", "lib", "second_door.go")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestExportsOnAFlattenedModuleCountOnlyProductionCallersOutsideIt(t *testing.T) {
	dir := flatTree(t)
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Open\n")
	writeFile(t, dir, "internal/lib/lib_test.go", "package lib_test\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Thing{}\n")
	writeFile(t, dir, "internal/lib/libtest/libtest.go", "package libtest\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Door\n")
	writeFile(t, dir, "internal/app/apptest/apptest.go", "package apptest\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Thing{}\n")

	code, out, _ := lint(t, "--exports", dir)

	if code != 1 {
		t.Fatalf("exit = %d, want 1:\n%s", code, out)
	}
	for _, name := range []string{"Open", "Thing", "Door"} {
		if !strings.Contains(out, name+" is exported by module lib but no production code outside it uses it") {
			t.Fatalf("%s is used only by tests and must be listed:\n%s", name, out)
		}
	}
	if !strings.Contains(out, "unused root exports: 3") {
		t.Fatalf("count missing:\n%s", out)
	}
}

func TestExportsOnAFlattenedModuleKeepANameAProductionCallerUses(t *testing.T) {
	dir := flatTree(t)
	writeFile(t, dir, "internal/app/app.go", "package app\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Open\n\nvar _ = lib.Door\n\nvar _ lib.Thing\n")

	code, out, _ := lint(t, "--exports", dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0 when production code uses every name:\n%s", code, out)
	}
}

func TestExportsKeepTestOnlyNamesOnAModuleWithMoreThanItsDoorFile(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport \"example/api/internal/lib\"\n\nvar _ = lib.Open\n")

	_, out, _ := lint(t, "--exports", dir)

	if strings.Contains(out, "Open is exported") {
		t.Fatalf("a module with a second root file keeps the older rule, where a test use counts:\n%s", out)
	}
}

func TestExportsOnAFlattenedPlatformModuleCountOnlyProductionCallersOutsideIt(t *testing.T) {
	dir := flatTree(t)
	writeFile(t, dir, "internal/platform/clock/clock.go", "package clock\n\nfunc Now() {}\n\nfunc Sleep() {}\n")
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport \"example/api/internal/platform/clock\"\n\nvar _ = clock.Now\n")
	writeFile(t, dir, "internal/app/app.go", "package app\n\nimport \"example/api/internal/platform/clock\"\n\nvar _ = clock.Sleep\n")

	code, out, _ := lint(t, "--exports", dir)

	if code != 1 {
		t.Fatalf("exit = %d, want 1:\n%s", code, out)
	}
	if !strings.Contains(out, "Now is exported by module platform/clock but no production code outside it uses it") {
		t.Fatalf("Now is used only by a test and must be listed:\n%s", out)
	}
	if strings.Contains(out, "Sleep is exported") {
		t.Fatalf("Sleep has a production caller and must not be listed:\n%s", out)
	}
}

func TestExportsKeepTestOnlyNamesOnAPlatformModuleWithMoreThanItsDoorFile(t *testing.T) {
	dir := flatTree(t)
	writeFile(t, dir, "internal/platform/clock/clock.go", "package clock\n\nfunc Now() {}\n")
	writeFile(t, dir, "internal/platform/clock/second.go", "package clock\n")
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport \"example/api/internal/platform/clock\"\n\nvar _ = clock.Now\n")

	_, out, _ := lint(t, "--exports", dir)

	if strings.Contains(out, "Now is exported") {
		t.Fatalf("a platform module with a second root file keeps the older rule, where a test use counts:\n%s", out)
	}
}

func TestExportsKeepTestOnlyNamesOnAOneFileModuleUnderShared(t *testing.T) {
	dir := flatTree(t)
	writeFile(t, dir, "internal/shared/clock/clock.go", "package clock\n\nfunc Now() {}\n")
	writeFile(t, dir, "internal/app/o_test.go", "package app\n\nimport \"example/api/internal/shared/clock\"\n\nvar _ = clock.Now\n")

	_, out, _ := lint(t, "--exports", dir)

	if strings.Contains(out, "Now is exported") {
		t.Fatalf("the production-only rule is for feature and platform modules, a shared package keeps the older rule:\n%s", out)
	}
}

func TestUsageStatesTheFlattenedModuleScope(t *testing.T) {
	_, _, stderr := lint(t, "--nope")

	if !strings.Contains(stderr, "flattened module is a feature module (internal/<module>) or a platform module (internal/platform/<module>), never one under shared") {
		t.Fatalf("usage does not state the scope of the production-only rule:\n%s", stderr)
	}
}
