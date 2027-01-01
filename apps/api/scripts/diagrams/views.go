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

var nodeIDPattern = regexp.MustCompile(`[^A-Za-z0-9]+`)

var partOrder = []string{"door", "wiring", "jobs", "server", "shutdown", "shell", "ports", "core", "adapters", "contracttest", "learning", "test door"}

type mermaid struct {
	lines    []string
	declared map[string]bool
}

func newMermaid() *mermaid {
	return &mermaid{lines: []string{"flowchart LR"}, declared: map[string]bool{}}
}

func (m *mermaid) node(id, shape string) string {
	if m.declared[id] {
		return id
	}
	m.declared[id] = true
	return id + shape
}

func (m *mermaid) edge(from, fromShape, label, to, toShape string) {
	arrow := " --> "
	if label != "" {
		arrow = " -->|" + label + "| "
	}
	m.lines = append(m.lines, "  "+m.node(from, fromShape)+arrow+m.node(to, toShape))
}

func (m *mermaid) alone(id, shape string) {
	if !m.declared[id] {
		m.lines = append(m.lines, "  "+m.node(id, shape))
	}
}

func (m *mermaid) block() string {
	return "```mermaid\n" + strings.Join(m.lines, "\n") + "\n```\n"
}

func box(label string) string { return `["` + label + `"]` }

func nodeID(prefix, name string) string {
	return prefix + strings.Trim(nodeIDPattern.ReplaceAllString(name, "_"), "_")
}

type drawer struct{ *code }

func (c drawer) draw(module string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s diagrams\n\nDrawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.\n\n", module)
	b.WriteString("## Outside\n\n")
	b.WriteString(c.outside(module))
	b.WriteString("\n## Inside\n\n")
	b.WriteString(c.inside(module))
	for _, p := range newPipelineFinder(c).pipelines(module) {
		b.WriteString("\n" + p)
	}
	return b.String()
}

type counted map[string]int

func (n counted) sorted() []string {
	keys := make([]string, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type moduleImports struct {
	callers counted
	uses    counted
	shared  counted
}

func (c drawer) importsOf(module string) moduleImports {
	found := moduleImports{callers: counted{}, uses: counted{}, shared: counted{}}
	for _, pkg := range c.prod {
		from := c.moduleOf(pkg.PkgPath)
		for _, line := range productionImports(pkg) {
			c.countImport(module, from, line.to, found)
		}
	}
	return found
}

func (c drawer) countImport(module, from, toPath string, found moduleImports) {
	to := c.moduleOf(toPath)
	switch {
	case from == module && to != "" && to != module:
		found.uses[to]++
	case from == module && to == "":
		if name, ok := c.sharedName(toPath); ok {
			found.shared[name]++
		}
	case from != "" && from != module && to == module:
		found.callers[from]++
	}
}

func (n counted) total() int {
	sum := 0
	for _, count := range n {
		sum += count
	}
	return sum
}

func (c drawer) outside(module string) string {
	found := c.importsOf(module)
	m := newMermaid()
	self := nodeID("m_", module)
	for _, caller := range found.callers.sorted() {
		m.edge(nodeID("m_", caller), box(caller), strconv.Itoa(found.callers[caller]), self, box(module))
	}
	m.alone(self, box(module))
	for _, used := range found.uses.sorted() {
		m.edge(self, "", strconv.Itoa(found.uses[used]), nodeID("m_", used), box(used))
	}
	if len(found.shared) > 0 {
		m.edge(self, "", strconv.Itoa(found.shared.total()), "shared", box("shared"))
	}
	for _, host := range c.hosts(module) {
		m.edge(self, "", "", nodeID("h_", host), `(["`+host+`"])`)
	}
	return m.block() + sharedTable(found.shared)
}

func sharedTable(shared counted) string {
	if len(shared) == 0 {
		return ""
	}
	out := "\n| Shared package | Import lines |\n|---|---|\n"
	for _, name := range shared.sorted() {
		out += fmt.Sprintf("| %s | %d |\n", name, shared[name])
	}
	return out
}

func isAdapter(rel string) bool { return strings.Contains(rel, "/internal/adapters/") }

var reservedTopLevel = []string{".test", ".invalid", ".localhost", ".example"}

func neverResolves(host string) bool {
	return slices.ContainsFunc(reservedTopLevel, func(tld string) bool { return strings.HasSuffix(host, tld) })
}

func callsOut(rel string) bool {
	return isAdapter(rel) && !strings.Contains(rel, "/internal/adapters/memory")
}

func (c drawer) hosts(module string) []string {
	found := counted{}
	for _, pkg := range c.prodOf(module) {
		if rel, _ := c.rel(pkg.PkgPath); !callsOut(rel) {
			continue
		}
		for _, file := range productionFiles(pkg) {
			for _, text := range stringsIn(pkg.TypesInfo, file) {
				noteHost(text, found)
			}
		}
	}
	return found.sorted()
}

func noteHost(text string, found counted) {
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

func (c drawer) partOf(module, pkgPath string) string {
	rel, _ := c.rel(pkgPath)
	inner := strings.TrimPrefix(strings.TrimPrefix(rel, module), "/")
	switch {
	case inner == "":
		return "door"
	case inner == path.Base(module)+"test" || strings.HasPrefix(inner, path.Base(module)+"test/"):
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

func (c drawer) partEdges(module string) (map[pair]int, map[string]bool, int) {
	edges := map[pair]int{}
	present := map[string]bool{}
	adapters := map[string]bool{}
	for _, pkg := range c.prodOf(module) {
		from := c.partOf(module, pkg.PkgPath)
		present[from] = true
		if name, ok := c.adapterName(pkg.PkgPath); ok {
			adapters[name] = true
		}
		for _, line := range productionImports(pkg) {
			if c.moduleOf(line.to) != module {
				continue
			}
			if to := c.partOf(module, line.to); to != from {
				edges[pair{from, to}]++
			}
		}
	}
	return edges, present, len(adapters)
}

func (c drawer) adapterName(pkgPath string) (string, bool) {
	rel, _ := c.rel(pkgPath)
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

func (c drawer) inside(module string) string {
	edges, present, adapterCount := c.partEdges(module)
	label := func(part string) string {
		if part == "adapters" {
			return box(fmt.Sprintf("adapters (%d)", adapterCount))
		}
		return box(part)
	}
	pairs := slices.Collect(maps.Keys(edges))
	slices.SortFunc(pairs, func(a, b pair) int { return cmp.Or(byPart(a.from, b.from), byPart(a.to, b.to)) })
	m := newMermaid()
	for _, p := range pairs {
		m.edge(nodeID("", p.from), label(p.from), strconv.Itoa(edges[p]), nodeID("", p.to), label(p.to))
	}
	parts := slices.Collect(maps.Keys(present))
	slices.SortFunc(parts, byPart)
	for _, part := range parts {
		m.alone(nodeID("", part), label(part))
	}
	return m.block() + c.portTable(module)
}

type port struct {
	name  string
	iface *types.Interface
}

func (c drawer) ports(module string) []port {
	var out []port
	for _, pkg := range c.prodOf(module) {
		if c.partOf(module, pkg.PkgPath) != "ports" {
			continue
		}
		for _, name := range pkg.Types.Scope().Names() {
			if iface, ok := portInterface(pkg.Types.Scope().Lookup(name)); ok {
				out = append(out, port{name: pkg.Types.Name() + "." + name, iface: iface})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func portInterface(obj types.Object) (*types.Interface, bool) {
	name, ok := obj.(*types.TypeName)
	if !ok || !name.Exported() {
		return nil, false
	}
	if named, ok := name.Type().(*types.Named); ok && named.TypeParams().Len() > 0 {
		return nil, false
	}
	iface, ok := name.Type().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return nil, false
	}
	return iface, true
}

type concrete struct {
	name  string
	typ   types.Type
	named *types.Named
}

func (c drawer) concreteTypes(module string, keep func(rel string) bool) []concrete {
	var out []concrete
	for _, pkg := range c.prodOf(module) {
		if rel, _ := c.rel(pkg.PkgPath); !keep(rel) {
			continue
		}
		for _, name := range pkg.Types.Scope().Names() {
			if named, ok := concreteNamed(pkg.Types.Scope().Lookup(name)); ok {
				out = append(out, concrete{name: pkg.Types.Name() + "." + name, typ: named, named: named})
			}
		}
	}
	return out
}

func concreteNamed(obj types.Object) (*types.Named, bool) {
	name, ok := obj.(*types.TypeName)
	if !ok || name.IsAlias() {
		return nil, false
	}
	named, ok := name.Type().(*types.Named)
	if !ok || named.TypeParams().Len() > 0 {
		return nil, false
	}
	if _, isIface := named.Underlying().(*types.Interface); isIface {
		return nil, false
	}
	return named, true
}

func fills(t types.Type, iface *types.Interface) bool {
	return types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface)
}

func (c drawer) portTable(module string) string {
	ports := c.ports(module)
	adapters := c.concreteTypes(module, isAdapter)
	var rows []string
	for _, p := range ports {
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
		rows = append(rows, fmt.Sprintf("| %s | %s |\n", p.name, strings.Join(by, ", ")))
	}
	if len(rows) == 0 {
		return ""
	}
	return "\n| Port | Filled by |\n|---|---|\n" + strings.Join(rows, "")
}
