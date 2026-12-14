package learning

import (
	"altune/api/search/internal/domain"
	"fmt"
	"strings"
)

const (
	servedTop        = 10
	duplicateTop     = 3
	exampleLimit     = 5
	providerNameJoin = "+"
)

type Duplicate struct {
	QueryNorm string
	Above     string
	Below     string
	AbovePos  int
	BelowPos  int
}

type Duplicates struct {
	Queries  int
	InTop3   int
	InTop10  int
	Examples []Duplicate
	counted  map[string]bool
}

func (d *Duplicates) observe(queryNorm string, served []domain.SearchResult, keyOf func(domain.SearchResult) string) {
	if d.counted[queryNorm] {
		return
	}
	if d.counted == nil {
		d.counted = map[string]bool{}
	}
	d.counted[queryNorm] = true
	d.Queries++
	seen := map[string]int{}
	first := -1
	var found Duplicate
	for i, r := range served[:min(len(served), servedTop)] {
		id := keyOf(r)
		if id == "" {
			continue
		}
		above, dup := seen[id]
		if !dup {
			seen[id] = i
			continue
		}
		if first < 0 {
			first = i
			found = Duplicate{QueryNorm: queryNorm, Above: describe(served[above]), Below: describe(r), AbovePos: above + 1, BelowPos: i + 1}
		}
	}
	if first < 0 {
		return
	}
	d.InTop10++
	if first < duplicateTop {
		d.InTop3++
	}
	if len(d.Examples) < exampleLimit {
		d.Examples = append(d.Examples, found)
	}
}

func globalID(r domain.SearchResult) string {
	switch {
	case r.Kind == domain.ResultKindTrack && r.ISRC != "":
		return "isrc:" + r.ISRC
	case r.Kind == domain.ResultKindAlbum && r.UPC != "":
		return "upc:" + r.UPC
	}
	return ""
}

func describe(r domain.SearchResult) string {
	names := make([]string, 0, len(r.Sources))
	for _, s := range r.Sources {
		names = append(names, string(s.Provider))
	}
	return fmt.Sprintf("%s — %s [%s]", r.Title, r.Subtitle, strings.Join(names, providerNameJoin))
}
