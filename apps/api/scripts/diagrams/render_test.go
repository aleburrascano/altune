package main

import (
	"regexp"
	"strings"
	"testing"
	"testing/quick"
)

var mermaidID = regexp.MustCompile(`^m_[A-Za-z0-9_]*$`)

func TestNodeID_GivesDistinctNamesDistinctIDs(t *testing.T) {
	distinct := func(a, b string) bool { return a == b || nodeID("m_", a) != nodeID("m_", b) }

	if !distinct("platform/gamma", "platform_gamma") {
		t.Errorf("platform/gamma and platform_gamma share the id %s", nodeID("m_", "platform/gamma"))
	}
	if err := quick.Check(distinct, &quick.Config{MaxCount: 5000}); err != nil {
		t.Errorf("two names share an id: %v", err)
	}
}

func TestNodeID_GivesAnIDMermaidReads(t *testing.T) {
	valid := func(name string) bool { return mermaidID.MatchString(nodeID("m_", name)) }

	if err := quick.Check(valid, &quick.Config{MaxCount: 5000}); err != nil {
		t.Errorf("a name gives an id with a character Mermaid does not read: %v", err)
	}
}

func TestNode_EscapesAQuoteInItsLabel(t *testing.T) {
	got := node{id: "p1", label: `say "hi"`}.declaration()

	if want := `p1["say #quot;hi#quot;"]`; got != want {
		t.Errorf("declaration = %s, want %s", got, want)
	}
}

func TestFlowchart_WritesACountBareAndQuotesAndEscapesAnyOtherArrowLabel(t *testing.T) {
	cases := []struct {
		name  string
		label string
		arrow string
	}{
		{name: "a count", label: "12", arrow: "-->|12|"},
		{name: "a label with a quote and a bar", label: `a "b" | c`, arrow: `-->|"a #quot;b#quot; #124; c"|`},
		{name: "a label with a tab and a newline", label: "a\tb\nc", arrow: `-->|"a#9;b#10;c"|`},
		{name: "a label with a delete character", label: "a\x7fb", arrow: `-->|"a#127;b"|`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFlowchart()
			f.link(edge{from: node{id: "a"}, to: node{id: "b"}, label: tc.label})

			if got := f.text(); !strings.Contains(got, tc.arrow) {
				t.Errorf("flowchart =\n%s\nwant the arrow %s", got, tc.arrow)
			}
		})
	}
}

func TestTable_EscapesABarInACell(t *testing.T) {
	got := table{header: []string{"Step"}, rows: [][]string{{"a|b"}}}.text()

	if !strings.Contains(got, "| a\\|b |\n") {
		t.Errorf("table =\n%s\nwant the row | a\\|b |", got)
	}
}
