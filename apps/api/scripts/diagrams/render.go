package main

import (
	"fmt"
	"strings"
)

type shape int

const (
	boxShape shape = iota
	hostShape
	endShape
)

type node struct {
	id    string
	label string
	shape shape
}

func nodeID(prefix, name string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for i := range len(name) {
		b.WriteString(idPart(name[i]))
	}
	return b.String()
}

func idPart(c byte) string {
	if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' {
		return string(c)
	}
	return fmt.Sprintf("_%02X", c)
}

func (n node) declaration() string {
	label := strings.ReplaceAll(controlsEscaped(n.label), `"`, "#quot;")
	switch n.shape {
	case hostShape:
		return n.id + `(["` + label + `"])`
	case endShape:
		return n.id + "(( ))"
	case boxShape:
	}
	return n.id + `["` + label + `"]`
}

type edge struct {
	from  node
	to    node
	label string
}

type flowchart struct {
	lines    []string
	declared map[string]bool
}

func newFlowchart() *flowchart {
	return &flowchart{lines: []string{"flowchart LR"}, declared: map[string]bool{}}
}

func (f *flowchart) use(n node) string {
	if f.declared[n.id] {
		return n.id
	}
	f.declared[n.id] = true
	return n.declaration()
}

func (f *flowchart) link(e edge) {
	arrow := " --> "
	if e.label != "" {
		arrow = " -->|" + edgeLabel(e.label) + "| "
	}
	f.lines = append(f.lines, "  "+f.use(e.from)+arrow+f.use(e.to))
}

func edgeLabel(label string) string {
	if strings.Trim(label, "0123456789") == "" {
		return label
	}
	return `"` + strings.NewReplacer(`"`, "#quot;", "|", "#124;").Replace(controlsEscaped(label)) + `"`
}

func controlsEscaped(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r < ' ' || r == 0x7f {
			fmt.Fprintf(&b, "#%d;", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (f *flowchart) alone(n node) {
	if !f.declared[n.id] {
		f.lines = append(f.lines, "  "+f.use(n))
	}
}

func (f *flowchart) text() string {
	return "```mermaid\n" + strings.Join(f.lines, "\n") + "\n```\n"
}

type table struct {
	header []string
	rows   [][]string
}

func (t table) text() string {
	if len(t.rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n" + tableRow(t.header) + "|" + strings.Repeat("---|", len(t.header)) + "\n")
	for _, row := range t.rows {
		b.WriteString(tableRow(row))
	}
	return b.String()
}

func tableRow(cells []string) string {
	escaped := make([]string, len(cells))
	for i, cell := range cells {
		escaped[i] = strings.ReplaceAll(controlsEscaped(cell), "|", `\|`)
	}
	return "| " + strings.Join(escaped, " | ") + " |\n"
}

const generatedMark = "Drawn from the code by `go run ./scripts/diagrams .`"

type document struct {
	b        strings.Builder
	sections int
}

func newDocument(module string) *document {
	d := &document{}
	fmt.Fprintf(&d.b, "# %s diagrams\n\n%s in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.\n\n", module, generatedMark)
	return d
}

func (d *document) section(title, body string) {
	if d.sections > 0 {
		d.b.WriteString("\n")
	}
	d.sections++
	d.b.WriteString("## " + title + "\n\n" + body)
}

func (d *document) text() string {
	return d.b.String()
}
