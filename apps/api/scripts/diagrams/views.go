package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var hostPattern = regexp.MustCompile(`^https?://([A-Za-z0-9][A-Za-z0-9.-]*\.[A-Za-z]{2,})`)

var partOrder = []string{"door", "wiring", "jobs", "server", "shutdown", "shell", "ports", "core", "adapters", "contracttest", "learning", "test door"}

type drawer struct {
	*tree
	imports map[moduleName]moduleImports
}

func newDrawer(t *tree) drawer {
	return drawer{tree: t, imports: importsByModule(t)}
}

func (d drawer) draw(module moduleName) (string, error) {
	pipelines, err := newPipelineFinder(d.tree).pipelines(module)
	if err != nil {
		return "", err
	}
	doc := newDocument(string(module))
	doc.section("Outside", d.outside(module))
	doc.section("Inside", d.inside(module))
	for _, p := range pipelines {
		doc.section("Pipeline "+p.title, p.body)
	}
	return doc.text(), nil
}

func moduleNode(module moduleName) node {
	return node{id: nodeID("m_", string(module)), label: string(module)}
}

type counted[K ~string] map[K]int

func (n counted[K]) sorted() []K {
	keys := slices.Collect(maps.Keys(n))
	slices.Sort(keys)
	return keys
}

func (n counted[K]) total() int {
	sum := 0
	for _, count := range n {
		sum += count
	}
	return sum
}

type moduleImports struct {
	module  moduleName
	callers counted[moduleName]
	uses    counted[moduleName]
	shared  counted[string]
}

func importsByModule(t *tree) map[moduleName]moduleImports {
	out := map[moduleName]moduleImports{}
	for _, m := range t.modules {
		out[m] = moduleImports{module: m, callers: counted[moduleName]{}, uses: counted[moduleName]{}, shared: counted[string]{}}
	}
	for path, pkg := range t.prod {
		from := t.moduleOf(path)
		if from == "" {
			continue
		}
		for _, toPath := range productionImports(pkg) {
			to := t.moduleOf(toPath)
			switch {
			case to != "" && to != from:
				out[from].uses[to]++
				out[to].callers[from]++
			case to == "":
				if name, ok := t.sharedName(toPath); ok {
					out[from].shared[name]++
				}
			}
		}
	}
	return out
}

func (d drawer) outside(module moduleName) string {
	found := d.imports[module]
	f := newFlowchart()
	self := moduleNode(module)
	for _, caller := range found.callers.sorted() {
		f.link(edge{from: moduleNode(caller), to: self, label: strconv.Itoa(found.callers[caller])})
	}
	f.alone(self)
	for _, used := range found.uses.sorted() {
		f.link(edge{from: self, to: moduleNode(used), label: strconv.Itoa(found.uses[used])})
	}
	if len(found.shared) > 0 {
		f.link(edge{from: self, to: node{id: "shared", label: "shared"}, label: strconv.Itoa(found.shared.total())})
	}
	for _, host := range d.hosts(module) {
		f.link(edge{from: self, to: node{id: nodeID("h_", host), label: host, shape: hostShape}})
	}
	return f.text() + sharedTable(found.shared).text()
}

func sharedTable(shared counted[string]) table {
	t := table{header: []string{"Shared package", "Import lines"}}
	for _, name := range shared.sorted() {
		t.rows = append(t.rows, []string{name, strconv.Itoa(shared[name])})
	}
	return t
}

func isAdapter(rel string) bool { return strings.Contains(rel, "/internal/adapters/") }

var reservedTopLevel = []string{".test", ".invalid", ".localhost", ".example"}

func neverResolves(host string) bool {
	return slices.ContainsFunc(reservedTopLevel, func(tld string) bool { return strings.HasSuffix(host, tld) })
}

func callsOut(rel string) bool {
	name, ok := adapterName(rel)
	return ok && name != "memory"
}

func (d drawer) hosts(module moduleName) []string {
	found := counted[string]{}
	for _, pkg := range d.prodOf(module) {
		if rel, _ := d.rel(importPath(pkg.PkgPath)); !callsOut(rel) {
			continue
		}
		for _, file := range pkg.Syntax {
			for _, text := range stringsIn(pkg.TypesInfo, file) {
				noteHost(text, found)
			}
		}
	}
	return found.sorted()
}

func noteHost(text string, found counted[string]) {
	for _, match := range hostPattern.FindAllStringSubmatch(text, -1) {
		if host := strings.ToLower(match[1]); !neverResolves(host) {
			found[host]++
		}
	}
}

func stringsIn(info *types.Info, file *ast.File) []string {
	var texts []string
	ast.Inspect(file, func(n ast.Node) bool {
		if text, ok := stringOf(info, n); ok {
			texts = append(texts, text)
		}
		return true
	})
	return texts
}

func stringOf(info *types.Info, n ast.Node) (string, bool) {
	switch n := n.(type) {
	case *ast.BasicLit:
		if n.Kind != token.STRING {
			return "", false
		}
		text, err := strconv.Unquote(n.Value)
		return text, err == nil
	case *ast.Ident:
		if k, ok := info.Uses[n].(*types.Const); ok && k.Val().Kind() == constant.String {
			return constant.StringVal(k.Val()), true
		}
	}
	return "", false
}

func partOf(module moduleName, rel string) string {
	inner := strings.TrimPrefix(strings.TrimPrefix(rel, string(module)), "/")
	testDoor := path.Base(string(module)) + "test"
	switch {
	case inner == "":
		return "door"
	case inner == testDoor || strings.HasPrefix(inner, testDoor+"/"):
		return "test door"
	}
	parts := strings.Split(strings.TrimPrefix(inner, "internal/"), "/")
	return parts[0]
}

func partRank(part string) int {
	for i, p := range partOrder {
		if p == part {
			return i
		}
	}
	return len(partOrder)
}

type pair struct{ from, to string }

type partImports struct {
	edges    map[pair]int
	present  map[string]bool
	adapters map[string]bool
}

func (d drawer) partImports(module moduleName) partImports {
	found := partImports{edges: map[pair]int{}, present: map[string]bool{}, adapters: map[string]bool{}}
	for _, pkg := range d.prodOf(module) {
		rel, _ := d.rel(importPath(pkg.PkgPath))
		from := partOf(module, rel)
		found.present[from] = true
		if name, ok := adapterName(rel); ok {
			found.adapters[name] = true
		}
		for _, to := range productionImports(pkg) {
			if d.moduleOf(to) != module {
				continue
			}
			toRel, _ := d.rel(to)
			if toPart := partOf(module, toRel); toPart != from {
				found.edges[pair{from, toPart}]++
			}
		}
	}
	return found
}

func adapterName(rel string) (string, bool) {
	_, after, ok := strings.Cut(rel, "/internal/adapters/")
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(after, "/")
	return name, true
}

func byPart(a, b string) int {
	return cmp.Or(cmp.Compare(partRank(a), partRank(b)), strings.Compare(a, b))
}

func (d drawer) inside(module moduleName) string {
	found := d.partImports(module)
	partNode := func(part string) node {
		if part == "adapters" {
			return node{id: nodeID("", part), label: fmt.Sprintf("adapters (%d)", len(found.adapters))}
		}
		return node{id: nodeID("", part), label: part}
	}
	pairs := slices.Collect(maps.Keys(found.edges))
	slices.SortFunc(pairs, func(a, b pair) int { return cmp.Or(byPart(a.from, b.from), byPart(a.to, b.to)) })
	f := newFlowchart()
	for _, p := range pairs {
		f.link(edge{from: partNode(p.from), to: partNode(p.to), label: strconv.Itoa(found.edges[p])})
	}
	parts := slices.Collect(maps.Keys(found.present))
	slices.SortFunc(parts, byPart)
	for _, part := range parts {
		f.alone(partNode(part))
	}
	return f.text() + d.portTable(module).text()
}

func (d drawer) portTable(module moduleName) table {
	adapters := d.concreteTypes(module, isAdapter)
	t := table{header: []string{"Port", "Filled by"}}
	for _, p := range d.ports(module) {
		var by []string
		for _, a := range adapters {
			if fills(a.typ, p.iface) {
				by = append(by, a.name)
			}
		}
		if len(by) == 0 {
			by = []string{"none"}
		}
		sort.Strings(by)
		t.rows = append(t.rows, []string{p.name, strings.Join(by, ", ")})
	}
	return t
}
