package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRun_DrawsTheOutsideInsideAndPipelineViewsOfAModule(t *testing.T) {
	dir := writeExampleTree(t)

	exit, output := runIn(t, dir)

	if exit != 0 {
		t.Fatalf("exit = %d, output:\n%s", exit, output)
	}
	if got := readFile(t, filepath.Join(dir, "alpha", "diagrams.md")); got != alphaDiagrams {
		t.Errorf("alpha/diagrams.md =\n%s\nwant\n%s", got, alphaDiagrams)
	}
}

var viewsTree = map[string]string{
	"shared/text/text.go": "package text\n\nfunc Trim(s string) string { return s }\n",
	"alpha/internal/core/url.go": `package core

import "altune/api/shared/text"

const docs = "https://docs.example.com/core"

func Docs() string { return text.Trim(docs) }
`,
	"alpha/internal/adapters/web/more.go": `package web

const again = "https://dict.example.org/v2"

const reserved = "https://api.service.test/v1"

var media = "http://media.example.net/v1"
`,
	"alpha/internal/adapters/memory/memory.go": `package memory

import (
	"altune/api/alpha/internal/core"
	"context"
)

const fake = "https://fake.example.com/words"

type Words struct{}

type Same = Words

func (Words) Lookup(_ context.Context, text string) (core.Word, error) { return core.Word(fake + text), nil }
`,
	"alpha/internal/ports/more.go": `package ports

const Version = "1"

type Clock interface {
	Now() string
}

type Entry struct {
	Text string
}
`,
	"alpha/alphatest/alphatest.go": `package alphatest

import "altune/api/alpha"

func Deps() alpha.Deps { return alpha.Deps{} }
`,
	"app/app_test.go": `package app_test

import (
	"testing"

	"altune/api/alpha"
)

func TestApp_BuildsAlpha(t *testing.T) {
	if _, err := alpha.New(alpha.Deps{}); err != nil {
		t.Fatal(err)
	}
}
`,
}

type viewCase struct {
	name   string
	module string
	has    []string
	lacks  []string
}

func drawnViews(t *testing.T) map[string]string {
	t.Helper()
	dir := writeExampleTree(t)
	writeFiles(t, dir, viewsTree)
	exit, output := runIn(t, dir)
	if exit != 0 {
		t.Fatalf("exit = %d, output:\n%s", exit, output)
	}
	drawn := map[string]string{}
	for _, module := range []string{"alpha", "beta", "app"} {
		drawn[module] = readFile(t, filepath.Join(dir, module, "diagrams.md"))
	}
	return drawn
}

func assertViews(t *testing.T, cases []viewCase) {
	t.Helper()
	drawn := drawnViews(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diagram := drawn[tc.module]
			for _, text := range tc.has {
				if strings.Count(diagram, text) != 1 {
					t.Errorf("%s/diagrams.md holds %q %d times, want once; got:\n%s", tc.module, text, strings.Count(diagram, text), diagram)
				}
			}
			for _, text := range tc.lacks {
				if strings.Contains(diagram, text) {
					t.Errorf("%s/diagrams.md holds %q; got:\n%s", tc.module, text, diagram)
				}
			}
		})
	}
}

func TestRun_DrawsTheOutsideView(t *testing.T) {
	assertViews(t, []viewCase{
		{name: "a module that imports the door is drawn with its import lines", module: "beta", has: []string{"  m_app[\"app\"] -->|1| m_beta[\"beta\"]\n"}},
		{name: "a module it imports is drawn with its import lines", module: "beta", has: []string{"  m_beta -->|1| m_alpha[\"alpha\"]\n"}},
		{name: "a module nobody imports is still drawn as its own box", module: "app", has: []string{"flowchart LR\n  m_app[\"app\"]\n  m_app -->|1| m_beta[\"beta\"]\n"}},
		{name: "an import in a test file is not a caller", module: "alpha", has: []string{"  m_beta[\"beta\"] -->|1| m_alpha[\"alpha\"]\n"}, lacks: []string{"m_app"}},
		{name: "the shared packages are one box with their total and a row each", module: "alpha", has: []string{"  m_alpha -->|2| shared[\"shared\"]\n", "| pipeline | 1 |\n", "| text | 1 |\n"}},
		{name: "a host in a constant of an adapter is drawn", module: "alpha", has: []string{"  m_alpha --> h_dict_2Eexample_2Eorg([\"dict.example.org\"])\n"}},
		{name: "a host in a text literal of an adapter is drawn", module: "alpha", has: []string{"  m_alpha --> h_media_2Eexample_2Enet([\"media.example.net\"])\n"}},
		{name: "a host named twice is one arrow", module: "alpha", has: []string{"h_dict_2Eexample_2Eorg"}},
		{name: "a host in the in-memory fake is left out", module: "alpha", has: []string{"adapters[\"adapters (2)\"]"}, lacks: []string{"fake.example.com"}},
		{name: "a name that never resolves is left out", module: "alpha", has: []string{"media.example.net"}, lacks: []string{"service.test"}},
		{name: "a URL outside the adapters is left out", module: "alpha", has: []string{"| text | 1 |"}, lacks: []string{"docs.example.com"}},
	})
}

func TestRun_DrawsTheInsideView(t *testing.T) {
	assertViews(t, []viewCase{
		{name: "an import between two parts is one arrow with its import lines", module: "alpha", has: []string{"  adapters -->|2| core\n"}},
		{name: "every adapter is in one box that counts them", module: "alpha", has: []string{"adapters[\"adapters (2)\"]"}},
		{name: "a port filled by two adapters names both", module: "alpha", has: []string{"| ports.Dictionary | memory.Words, web.Client |\n"}},
		{name: "a port no adapter fills says none", module: "alpha", has: []string{"| ports.Clock | none |\n"}},
		{name: "a type in ports that is not an interface is no port", module: "alpha", has: []string{"| ports.Clock |"}, lacks: []string{"ports.Entry"}},
		{name: "a name in ports that is not a type is no port", module: "alpha", has: []string{"| ports.Clock |"}, lacks: []string{"ports.Version"}},
		{name: "an alias of an adapter type is not listed again", module: "alpha", has: []string{"memory.Words"}, lacks: []string{"memory.Same"}},
		{name: "the module's test package is the test door", module: "alpha", has: []string{"  test_20door[\"test door\"] -->|1| door\n"}},
	})
}

func TestRun_DrawsTwoModulesWhoseNamesDifferOnlyInPunctuationAsTwoBoxes(t *testing.T) {
	dir := writeExampleTree(t)
	caller := "import \"altune/api/alpha\"\n\nfunc New() error { _, err := alpha.New(alpha.Deps{}); return err }\n"
	writeFiles(t, dir, map[string]string{
		"platform/gamma/gamma.go":          "package gamma\n\n" + caller,
		"platform_gamma/platform_gamma.go": "package platform_gamma\n\n" + caller,
	})

	diagram := drawnAlpha(t, dir)

	for _, label := range []string{"[\"platform/gamma\"]", "[\"platform_gamma\"]"} {
		if !strings.Contains(diagram, label) {
			t.Errorf("alpha/diagrams.md has no box %s; got:\n%s", label, diagram)
		}
	}
}

func TestRun_DrawsAHostInAnAdapterWhoseNameOnlyStartsWithMemory(t *testing.T) {
	dir := writeExampleTree(t)
	writeFiles(t, dir, map[string]string{"alpha/internal/adapters/memorycache/memorycache.go": "package memorycache\n\nconst host = \"https://cache.example.io/v1\"\n\nfunc Host() string { return host }\n"})

	diagram := drawnAlpha(t, dir)

	if hosts := hostBoxes(diagram); !slices.Contains(hosts, "cache.example.io") {
		t.Errorf("alpha/diagrams.md draws the hosts %q; want cache.example.io among them", hosts)
	}
}

func hostBoxes(diagram string) []string {
	var hosts []string
	for _, part := range strings.Split(diagram, "([\"")[1:] {
		host, _, _ := strings.Cut(part, "\"])")
		hosts = append(hosts, host)
	}
	return hosts
}
