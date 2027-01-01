package find

import (
	"cmp"
	"slices"
	"strings"
)

type Ranked struct {
	Query   Query
	Results []Result
}

type match int

const (
	matchWhole match = iota
	matchEveryWord
	matchSomeWords
)

type placed struct {
	result Result
	match  match
	place  int
}

func Rank(copies Copies) Ranked {
	matched := make([]placed, len(copies.Results))
	for i, result := range copies.Results {
		matched[i] = placed{result: result, match: matchOf(result, copies.Query.words)}
	}
	kept := slices.DeleteFunc(slices.Clone(matched), func(p placed) bool { return p.match == matchSomeWords })
	if len(kept) == 0 {
		kept = matched
	}
	seen := map[Kind]int{}
	for i := range kept {
		kept[i].place = seen[kept[i].result.Kind]
		seen[kept[i].result.Kind]++
	}
	slices.SortStableFunc(kept, func(a, b placed) int {
		return cmp.Or(cmp.Compare(a.match, b.match), cmp.Compare(a.place, b.place), cmp.Compare(a.result.Kind, b.result.Kind))
	})
	results := make([]Result, len(kept))
	for i, p := range kept {
		results[i] = p.result
	}
	return Ranked{Query: copies.Query, Results: results}
}

func matchOf(result Result, words []string) match {
	title, by := strings.Fields(plain(result.Title)), strings.Fields(lead(result.Artists))
	if result.Kind == KindArtist {
		title, by = nil, strings.Fields(plain(result.Title))
	}
	typed := sorted(words)
	whole := [][]string{title, by, slices.Concat(title, by), strings.Fields(fold(result.Title))}
	if slices.ContainsFunc(whole, func(names []string) bool { return slices.Equal(sorted(names), typed) }) {
		return matchWhole
	}
	pool := slices.Concat(title, by, strings.Fields(fold(result.Title+" "+strings.Join(result.Artists, " "))))
	if !slices.ContainsFunc(words, func(word string) bool { return !slices.Contains(pool, word) }) {
		return matchEveryWord
	}
	return matchSomeWords
}

func sorted(words []string) []string {
	out := slices.Clone(words)
	slices.Sort(out)
	return out
}
