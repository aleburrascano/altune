package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shapeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example/api\n\ngo 1.26\n")
	writeFile(t, dir, "app/app.go", "package app\n\ntype Deps struct{}\n\nfunc New(d Deps) {}\n")
	writeFile(t, dir, "app/README.md", "`app` builds every module and runs the server.\n\n## Must not\n")
	writeFile(t, dir, "app/CLAUDE.md", "@README.md\n")
	writeFile(t, dir, "app/internal/wiring/wiring.go", "package wiring\n")
	writeFile(t, dir, "shared/clock/clock.go", "package clock\n")
	writeFile(t, dir, "shared/clock/README.md", "Infrastructure: `clock` owns how code reads the time.\n")
	writeFile(t, dir, "lib/lib.go", "package lib\n\nfunc New() {}\n")
	writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers.\n\n## Must not\n")
	writeFile(t, dir, "lib/CLAUDE.md", "@README.md\n")
	writeFile(t, dir, "lib/libtest/libtest.go", "package libtest\n")
	writeFile(t, dir, "lib/internal/core/errors.go", "package core\n")
	writeFile(t, dir, "lib/internal/shell/use.go", "package shell\n")
	writeFile(t, dir, "lib/internal/ports/ports.go", "package ports\n")
	writeFile(t, dir, "lib/internal/contracttest/c.go", "package contracttest\n")
	writeFile(t, dir, "lib/internal/wiring/wiring.go", "package wiring\n")
	writeFile(t, dir, "lib/internal/learning/fit.go", "package learning\n")
	writeFile(t, dir, "lib/internal/adapters/handler/routes.go", "package handler\n\nimport _ \"github.com/go-chi/chi/v5\"\n")
	writeFile(t, dir, "lib/internal/adapters/handler/dto.go", "package handler\n\ntype trackID string\n\ntype trackDTO struct {\n\tID trackID `json:\"id\"`\n}\n")
	writeFile(t, dir, "lib/internal/adapters/handler/errors.go", "package handler\n\nimport _ \"example/api/shared/apierror\"\n")
	writeFile(t, dir, "lib/internal/adapters/persistence/track_repo.go", "package persistence\n")
	writeFile(t, dir, "lib/internal/adapters/memory/track_repo.go", "package memory\n")
	writeFile(t, dir, "lib/internal/adapters/cache/entry.go", "package cache\n\ntype entry struct {\n\tKey string `json:\"key\"`\n}\n")
	writeFile(t, dir, "platform/small/small.go", "package small\n\nfunc New() {}\n")
	writeFile(t, dir, "platform/small/README.md", "`small` owns one narrow job for the whole server.\n")
	writeFile(t, dir, "platform/small/internal/shell/run.go", "package shell\n")
	return dir
}

func shape(t *testing.T, dir string) (int, string) {
	t.Helper()
	code, out, stderr := lint(t, "--shape", dir)
	if code == 2 {
		t.Fatalf("shape scan failed: %s", stderr)
	}
	return code, out
}

const providerHomeSource = "package core\n\ntype Provider string\n\nconst (\n\tProviderUnknown Provider = \"unknown\"\n\tProviderDeezer  Provider = \"deezer\"\n\tProviderSpotify Provider = \"spotify\"\n)\n"

func writeProviderHome(t *testing.T, dir string) {
	t.Helper()
	writeFile(t, dir, "lib/internal/core/provider.go", providerHomeSource)
}

func TestShapeAcceptsProviderTextOnlyInItsHome(t *testing.T) {
	dir := shapeTree(t)
	writeProviderHome(t, dir)
	writeFile(t, dir, "lib/internal/core/other.go", "package core\n\nconst neutral = \"unknown\"\n\nvar label = ProviderDeezer\n")
	writeFile(t, dir, "lib/internal/core/other_test.go", "package core_test\n\nconst pinned = \"deezer\"\n")

	code, out := shape(t, dir)

	if code != 0 || !strings.Contains(out, "module shape violations: 0") {
		t.Fatalf("exit = %d, output:\n%s", code, out)
	}
}

func TestShapeAcceptsACleanTree(t *testing.T) {
	code, out := shape(t, shapeTree(t))

	if code != 0 || !strings.Contains(out, "module shape violations: 0") {
		t.Fatalf("exit = %d, output:\n%s", code, out)
	}
}

func TestShapeRefusesWhatTheTemplateForbids(t *testing.T) {
	cases := map[string]struct {
		section string
		change  func(t *testing.T, dir string)
		want    string
	}{
		"rule 1: a folder at the module root": {
			sectionRoot, func(t *testing.T, dir string) { writeFile(t, dir, "lib/shell/s.go", "package shell\n") },
			"folder shell at the module root",
		},
		"rule 1: a stray file at the module root": {
			sectionRoot, func(t *testing.T, dir string) { writeFile(t, dir, "lib/notes.txt", "x") },
			"file notes.txt at the module root",
		},
		"rule 1: no internal folder": {
			sectionRoot, func(t *testing.T, dir string) { removeAll(t, dir, "platform/small/internal") },
			"has no internal/ folder",
		},
		"rule 2: a stray go file at app's root": {
			sectionDoor, func(t *testing.T, dir string) { writeFile(t, dir, "app/alerting.go", "package app\n") },
			"second door file alerting.go",
		},
		"rule 1: a folder at app's root": {
			sectionRoot, func(t *testing.T, dir string) { writeFile(t, dir, "app/jobs/jobs.go", "package jobs\n") },
			"folder jobs at the module root",
		},
		"rule 1: app has no internal folder": {
			sectionRoot, func(t *testing.T, dir string) { removeAll(t, dir, "app/internal") },
			"module app has no internal/ folder",
		},
		"rule 23: a layer app does not have": {
			sectionApp, func(t *testing.T, dir string) {
				writeFile(t, dir, "app/internal/shell/s.go", "package shell\n")
			},
			"package folder shell under internal/",
		},
		"rule 23: a file directly in app's internal": {
			sectionApp, func(t *testing.T, dir string) {
				writeFile(t, dir, "app/internal/alerting.go", "package internal\n")
			},
			"file alerting.go directly in internal/",
		},
		"rule 23: an adapters folder that is not a bridge": {
			sectionApp, func(t *testing.T, dir string) {
				writeFile(t, dir, "app/internal/adapters/alerting/a.go", "package alerting\n")
			},
			"adapters folder alerting is not a bridge",
		},
		"rule 7: a package nested below a layer of app": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "app/internal/jobs/jobs.go", "package jobs\n")
				writeFile(t, dir, "app/internal/jobs/sub/sub.go", "package sub\n")
			},
			"package folder nested below jobs",
		},
		"rule 2: a second door file": {
			sectionDoor, func(t *testing.T, dir string) { writeFile(t, dir, "lib/lib_door.go", "package lib\n") },
			"second door file lib_door.go",
		},
		"rule 2: no door file": {
			sectionDoor, func(t *testing.T, dir string) { removeAll(t, dir, "lib/lib.go") },
			"has no door file lib.go",
		},
		"rule 2: the door has no New": {
			sectionDoor, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/lib.go", "package lib\n\nfunc Build() {}\n")
			},
			"declares no func New",
		},
		"rule 2: a method named New is not the constructor": {
			sectionDoor, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/lib.go", "package lib\n\ntype T struct{}\n\nfunc (T) New() {}\n")
			},
			"declares no func New",
		},
		"rule 2: New with loose arguments": {
			sectionDoor, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/lib.go", "package lib\n\nfunc New(key int64, name string) {}\n")
			},
			"must take one Deps value",
		},
		"rule 2: New with a context that is not first": {
			sectionDoor, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/lib.go", "package lib\n\nimport \"context\"\n\ntype Deps struct{}\n\nfunc New(d Deps, ctx context.Context) {}\n")
			},
			"must take one Deps value",
		},
		"rule 5: the shell imports an adapter": {
			sectionCore, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/wired.go", "package shell\n\nimport _ \"example/api/lib/internal/adapters/memory\"\n")
			},
			"shell imports an adapter",
		},
		"rule 5: the core imports an adapter": {
			sectionCore, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/core/wired.go", "package core\n\nimport _ \"example/api/lib/internal/adapters/cache\"\n")
			},
			"core imports an adapter",
		},
		"rule 7: a package folder beside the layers": {
			sectionLayers, func(t *testing.T, dir string) { writeFile(t, dir, "lib/internal/engine/e.go", "package engine\n") },
			"package folder engine under internal/",
		},
		"rule 7: the pure rules in a folder named domain": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/domain/d.go", "package domain\n")
			},
			"package folder domain under internal/",
		},
		"rule 7: the steps in a folder named service": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/service/s.go", "package service\n")
			},
			"package folder service under internal/",
		},
		"rule 7: a package nested below a slice of core": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/core/track/track.go", "package track\n")
				writeFile(t, dir, "lib/internal/core/track/title/title.go", "package title\n")
			},
			"package folder nested below track",
		},
		"rule 7: a package nested below a slice of shell": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/jobs/j.go", "package jobs\n")
				writeFile(t, dir, "lib/internal/shell/jobs/lease/l.go", "package lease\n")
			},
			"package folder nested below jobs",
		},
		"rule 7: a package nested below an adapter": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/adapters/cache/inner/i.go", "package inner\n")
			},
			"nested below cache",
		},
		"rule 7: a file directly in internal": {
			sectionLayers, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/ports.go", "package internal\n")
			},
			"file ports.go directly in internal/",
		},
		"rule 10: no core errors.go": {
			sectionFileMap, func(t *testing.T, dir string) { removeAll(t, dir, "lib/internal/core/errors.go") },
			"core/ has no errors.go",
		},
		"rule 10: no ports.go": {
			sectionFileMap, func(t *testing.T, dir string) { removeAll(t, dir, "lib/internal/ports/ports.go") },
			"ports/ has no ports.go",
		},
		"rule 10: the handler has no routes.go": {
			sectionFileMap, func(t *testing.T, dir string) {
				removeAll(t, dir, "lib/internal/adapters/handler/routes.go")
				writeFile(t, dir, "lib/internal/adapters/handler/mount.go", "package handler\n\nimport _ \"github.com/go-chi/chi/v5\"\n")
			},
			"has no routes.go",
		},
		"rule 10: the handler has no dto.go": {
			sectionFileMap, func(t *testing.T, dir string) {
				removeAll(t, dir, "lib/internal/adapters/handler/dto.go")
				writeFile(t, dir, "lib/internal/adapters/handler/shapes.go", "package handler\n\ntype x struct {\n\tID string `json:\"id\"`\n}\n")
			},
			"has no dto.go",
		},
		"rule 10: the handler has no errors.go": {
			sectionFileMap, func(t *testing.T, dir string) { removeAll(t, dir, "lib/internal/adapters/handler/errors.go") },
			"has no errors.go",
		},
		"rule 10: a repository without its memory fake": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/adapters/persistence/album_repo.go", "package persistence\n")
			},
			"has no adapters/memory/album_repo.go",
		},
		"rule 10: a json tag in the core": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/core/track.go", "package core\n\ntype Track struct {\n\tID string `json:\"id\"`\n}\n")
			},
			"json tag outside a wire or stored shape",
		},
		"rule 10: a json tag in the door": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/lib.go", "package lib\n\nfunc New() {}\n\ntype Out struct {\n\tID string `json:\"id\"`\n}\n")
			},
			"json tag outside a wire or stored shape",
		},
		"rule 10: a json tag in a handler file that is not dto.go": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/adapters/handler/other.go", "package handler\n\ntype x struct {\n\tID string `json:\"id\"`\n}\n")
			},
			"json tag outside a wire or stored shape",
		},
		"rule 10: a provider text spelled in an adapter": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeProviderHome(t, dir)
				writeFile(t, dir, "lib/internal/adapters/memory/label.go", "package memory\n\nconst label = \"deezer\"\n")
			},
			`the provider text "deezer" is spelled here by hand`,
		},
		"rule 10: a second provider type with its own text": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeProviderHome(t, dir)
				writeFile(t, dir, "lib/internal/core/source.go", "package core\n\ntype Source string\n\nconst SourceSpotify Source = \"spotify\"\n")
			},
			`the provider text "spotify" is spelled here by hand`,
		},
		"rule 10: apierror imported by the shell": {
			sectionFileMap, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/err.go", "package shell\n\nimport _ \"example/api/shared/apierror\"\n")
			},
			"imports apierror outside adapters/handler",
		},
		"rule 13: a setter on a pointer receiver": {
			sectionSetters, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/limits.go", "package shell\n\ntype S struct{ n int }\n\nfunc (s *S) WithRateLimits(n int) *S { s.n = n; return s }\n")
			},
			"exported method WithRateLimits",
		},
		"rule 18: a package-level var that is reassigned": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/state.go", "package shell\n\nvar current = 1\n\nfunc Bump() { current++ }\n")
			},
			"package-level var current is assigned or written to in code",
		},
		"rule 18: a package-level map written to": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/cache.go", "package shell\n\nvar seen = map[string]bool{}\n\nfunc Mark(k string) { seen[k] = true }\n")
			},
			"package-level var seen is assigned or written to in code",
		},
		"rule 18: a package-level sync.Once": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/once.go", "package shell\n\nimport \"sync\"\n\nvar once sync.Once\n")
			},
			"package-level once holds runtime state",
		},
		"rule 18: a package-level var changed from another file": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/a.go", "package shell\n\nvar level = 1\n")
				writeFile(t, dir, "lib/internal/shell/b.go", "package shell\n\nfunc Raise() { level = 2 }\n")
			},
			"package-level var level is assigned or written to in code",
		},
		"rule 18: a package-level var written from another package of the module": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/limits.go", "package shell\n\nvar Limit = 1\n\nvar Cache = map[string]int{}\n")
				writeFile(t, dir, "lib/lib.go", "package lib\n\nimport \"example/api/lib/internal/shell\"\n\nfunc New() { shell.Limit = 5; shell.Cache[\"k\"] = 1 }\n")
			},
			"package-level var Limit is assigned or written to in code",
		},
		"rule 18: a package-level var written through an aliased import": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/limits.go", "package shell\n\nvar Limit = 1\n")
				writeFile(t, dir, "lib/lib.go", "package lib\n\nimport svc \"example/api/lib/internal/shell\"\n\nfunc New() { svc.Limit++ }\n")
			},
			"package-level var Limit is assigned or written to in code",
		},
		"rule 18: a package-level var changed inside a package-level func literal": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/shell/hits.go", "package shell\n\nvar hits int\n\nvar Bump = func() { hits++ }\n")
			},
			"package-level var hits is assigned or written to in code",
		},
		"rule 18: a package-level slice appended to in a shared package": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "shared/registry/registry.go", "package registry\n\nvar names []string\n\nfunc Add(n string) { names = append(names, n) }\n")
			},
			"package-level var names is assigned or written to in code",
		},
		"rule 18: a package-level sync.Once in a command": {
			sectionGlobals, func(t *testing.T, dir string) {
				writeFile(t, dir, "cmd/tool/once.go", "package main\n\nimport \"sync\"\n\nvar once sync.Once\n")
			},
			"package-level once holds runtime state",
		},
		"rule 20: a util package": {
			sectionNames, func(t *testing.T, dir string) { writeFile(t, dir, "shared/util/u.go", "package util\n") },
			`"util" says nothing`,
		},
		"rule 20: a helpers package in a module": {
			sectionNames, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/internal/adapters/helpers/h.go", "package helpers\n")
			},
			`"helpers" says nothing`,
		},
		"rule 20: a common package": {
			sectionNames, func(t *testing.T, dir string) { writeFile(t, dir, "shared/common/c.go", "package common\n") },
			`"common" says nothing`,
		},
		"rule 20: a misc package": {
			sectionNames, func(t *testing.T, dir string) { writeFile(t, dir, "shared/misc/m.go", "package misc\n") },
			`"misc" says nothing`,
		},
		"rule 20: a package name with an underscore": {
			sectionNames, func(t *testing.T, dir string) {
				writeFile(t, dir, "shared/track_ids/t.go", "package track_ids\n")
			},
			"is not one plain lowercase word",
		},
		"rule 20: a package name in camel case": {
			sectionNames, func(t *testing.T, dir string) {
				writeFile(t, dir, "shared/trackIDs/t.go", "package trackIDs\n")
			},
			"is not one plain lowercase word",
		},
		"rule 21: no README": {
			sectionReadme, func(t *testing.T, dir string) { removeAll(t, dir, "lib/README.md") },
			"has no README.md",
		},
		"rule 21: line 1 is a heading": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "# lib\n\nIt owns the one thing it does.\n")
			},
			"line 1 is not a sentence",
		},
		"rule 21: line 1 has no full stop": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers\n")
			},
			"line 1 is not a sentence",
		},
		"rule 21: line 1 is too short to say a job": {
			sectionReadme, func(t *testing.T, dir string) { writeFile(t, dir, "lib/README.md", "Library.\n") },
			"line 1 is not a sentence",
		},
		"rule 21: a module README over 15 lines": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers.\n"+strings.Repeat("a rule\n", 15))
			},
			"README has 16 lines, over the limit of 15",
		},
		"rule 21: a shared README over 15 lines": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "shared/clock/README.md", "Infrastructure: `clock` owns how code reads the time.\n"+strings.Repeat("a rule\n", 15))
			},
			"README has 16 lines, over the limit of 15",
		},
		"rule 21: the go-api README over 60 lines": {
			sectionReadme, func(t *testing.T, dir string) { writeFile(t, dir, "README.md", strings.Repeat("a rule\n", 61)) },
			"README has 61 lines, over the limit of 60",
		},
		"rule 21: a path to a platform module that is gone": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers.\n\n- Import `platform/gone`.\n")
			},
			`names "platform/gone" as a module folder`,
		},
		"rule 21: a path to a top-level folder that is gone": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers.\n\nSee apps/api/catalog/README.md.\n")
			},
			`names "catalog" as a module folder`,
		},
		"rule 21: a module named next to the word module": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers.\n\nServes the `acquisition` module.\n")
			},
			`names "acquisition" as a module folder`,
		},
		"rule 21: a bridge that is gone": {
			sectionReadme, func(t *testing.T, dir string) {
				writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers.\n\nIt is served by `libfromgone`.\n")
			},
			`names "app/internal/adapters/libfromgone" as a module folder`,
		},
		"rule 24: a shared README that opens with no kind": {
			sectionShared, func(t *testing.T, dir string) {
				writeFile(t, dir, "shared/clock/README.md", "`clock` owns how code reads the time.\n")
			},
			"line 1 does not open with the package's kind",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := shapeTree(t)
			tc.change(t, dir)

			code, out := shape(t, dir)

			if code != 1 || !strings.Contains(out, tc.want) {
				t.Fatalf("exit = %d, want 1 with %q; output:\n%s", code, tc.want, out)
			}
			if !strings.Contains(out, `read apps/api/README.md, section "`+tc.section+`"`) {
				t.Fatalf("the message does not name the README section %q:\n%s", tc.section, out)
			}
		})
	}
}

func TestShapeAcceptsWhatTheTemplateAllows(t *testing.T) {
	cases := map[string]func(t *testing.T, dir string){
		"a door test at the root": func(t *testing.T, dir string) { writeFile(t, dir, "lib/lib_test.go", "package lib_test\n") },
		"a parts list at the root": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/parts.json", "{\"core\": [\"internal/core\"]}\n")
		},
		"a folder of built assets inside an adapter": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/adapters/cache/dist/assets/app.js", "x")
		},
		"a testdata folder inside an adapter": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/adapters/cache/testdata/a/b.json", "{}")
		},
		"a stored shape with tags in a cache adapter": func(t *testing.T, dir string) {},
		"a repository pair": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/adapters/persistence/album_repo.go", "package persistence\n")
			writeFile(t, dir, "lib/internal/adapters/memory/album_repo.go", "package memory\n")
		},
		"a handler without routes or wire shapes": func(t *testing.T, dir string) {
			removeAll(t, dir, "lib/internal/adapters/handler/routes.go")
			removeAll(t, dir, "lib/internal/adapters/handler/dto.go")
			writeFile(t, dir, "lib/internal/adapters/handler/mw.go", "package handler\n")
		},
		"a stdlib With method on a pointer receiver": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/shell/h.go", "package shell\n\ntype H struct{}\n\nfunc (h *H) WithAttrs(a []int) *H { return h }\n\nfunc (h *H) WithGroup(n string) *H { return h }\n")
		},
		"a With method that returns a changed copy": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/core/r.go", "package core\n\ntype R struct{ n int }\n\nfunc (r R) WithExtra(n int) R { r.n = n; return r }\n")
		},
		"a package-level table that is only read": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/core/table.go", "package core\n\nvar kinds = map[string]int{\"a\": 1}\n\nfunc Kind(k string) int { return kinds[k] }\n")
		},
		"a local that shadows a package-level name": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/core/shadow.go", "package core\n\nvar level = 1\n\nfunc Count() int { level := 0; level++; return level }\n")
		},
		"a package-level var changed only in a test": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/core/seam.go", "package core\n\nvar hook = func() {}\n")
			writeFile(t, dir, "lib/internal/core/seam_test.go", "package core\n\nfunc init() { hook = nil }\n")
		},
		"a sync.Once held by a struct that New builds": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/shell/closer.go", "package shell\n\nimport \"sync\"\n\ntype closer struct{ once sync.Once }\n")
		},
		"a slice folder one level inside shell": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/shell/jobs/j.go", "package jobs\n")
			writeFile(t, dir, "lib/internal/shell/jobs/testdata/a/b.json", "{}")
		},
		"a slice folder one level inside core": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/core/track/track.go", "package track\n")
			writeFile(t, dir, "lib/internal/core/track/testdata/a/b.json", "{}")
		},
		"a folder with a banned name that holds no code": func(t *testing.T, dir string) {
			writeFile(t, dir, "lib/internal/adapters/cache/testdata/util/data.json", "{}")
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			dir := shapeTree(t)
			change(t, dir)

			code, out := shape(t, dir)

			if code != 0 {
				t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
			}
		})
	}
}

func TestShapeAcceptsTheModulesGeneratedDiagramsAtItsRoot(t *testing.T) {
	dir := shapeTree(t)
	writeFile(t, dir, "lib/diagrams.md", "# lib diagrams\n")
	writeFile(t, dir, "platform/small/diagrams.md", "# small diagrams\n")

	code, out := shape(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestShapeLetsAppHoldItsLayersAndBridges(t *testing.T) {
	dir := shapeTree(t)
	for _, layer := range []string{"jobs", "server", "shutdown"} {
		writeFile(t, dir, "app/internal/"+layer+"/"+layer+".go", "package "+layer+"\n")
	}
	writeFile(t, dir, "app/app_test.go", "package app_test\n")
	writeFile(t, dir, "app/internal/wiring/export_test.go", "package wiring\n")
	writeFile(t, dir, "app/internal/wiring/testdata/contract/x.json", "{}")
	writeFile(t, dir, "app/internal/adapters/libfromlib/b.go", "package libfromlib\n")
	writeFile(t, dir, "lib/README.md", "`lib` owns the one thing it does for its callers and is served by `libfromlib`.\n\n## Must not\n")

	code, out := shape(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestShapeLeavesSharedOutOfTheModuleRules(t *testing.T) {
	dir := shapeTree(t)
	writeFile(t, dir, "shared/clock/extra.go", "package clock\n")

	code, out := shape(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestEveryCitedSectionExistsInTheREADME(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("read the go-api README: %v", err)
	}
	for _, section := range allSections {
		if !strings.Contains(string(body), "\n### "+section+"\n") {
			t.Errorf("the go-api README has no heading %q", section)
		}
	}
}

func TestShapeReportsBadInput(t *testing.T) {
	if code, _, stderr := lint(t, "--shape", t.TempDir()); code != 2 || !strings.Contains(stderr, "lintdoors:") {
		t.Fatalf("no go.mod: exit = %d, stderr %q", code, stderr)
	}
}

func removeAll(t *testing.T, dir, rel string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
		t.Fatal(err)
	}
}
