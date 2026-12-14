package domain

import (
	"altune/api/shared/music"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	hoursPerDay    = 24
	dateYearLen    = 4
	dateMonthEnd   = 7
	dateDayEnd     = 10
	trigramWidth   = 3
	trigramPadding = " "
)

type ItemProfile struct {
	result    SearchResult
	words     []string
	grams     map[string]float64
	gramNorm  float64
	labels    []string
	lead      string
	credit    []string
	days      float64
	dateKnown bool
}

func ProfileOf(r SearchResult) ItemProfile {
	title := MatchName(r.Title)
	grams, norm := trigramsOf(title)
	p := ItemProfile{
		result:   r,
		words:    uniqueSorted(strings.Fields(title)),
		grams:    grams,
		gramNorm: norm,
		labels:   music.VersionLabels(r.Title),
		credit:   uniqueSorted(strings.Fields(MatchName(r.Subtitle))),
	}
	if names := CreditNames(r.Subtitle); len(names) > 0 {
		p.lead = names[0]
	}
	p.days, p.dateKnown = daysOf(r)
	return p
}

func (p ItemProfile) Result() SearchResult { return p.result }

func (p ItemProfile) Words() []string { return p.words }

func uniqueSorted(words []string) []string {
	slices.Sort(words)
	return slices.Compact(words)
}

func trigramsOf(text string) (map[string]float64, float64) {
	padded := []rune(trigramPadding + text + trigramPadding)
	grams := make(map[string]float64, len(padded))
	for i := 0; i+trigramWidth <= len(padded); i++ {
		grams[string(padded[i:i+trigramWidth])]++
	}
	sum := 0.0
	for _, n := range grams {
		sum += n * n
	}
	return grams, math.Sqrt(sum)
}

func daysOf(r SearchResult) (float64, bool) {
	date := strings.TrimSpace(r.ReleaseDate)
	year, month, day := 0, 1, 1
	switch {
	case len(date) >= dateYearLen:
		year = atoi(date[:dateYearLen])
		if len(date) >= dateMonthEnd {
			month = max(atoi(date[dateYearLen+1:dateMonthEnd]), 1)
		}
		if len(date) >= dateDayEnd {
			day = max(atoi(date[dateMonthEnd+1:dateDayEnd]), 1)
		}
	default:
		year = r.Year
	}
	if year <= 0 {
		return 0, false
	}
	moment := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return float64(moment.Unix()) / (hoursPerDay * time.Hour.Seconds()), true
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

func jaccard(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	shared, i, j := 0, 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			shared++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return float64(shared) / float64(len(a)+len(b)-shared)
}

func cosine(a, b ItemProfile) float64 {
	if a.gramNorm == 0 || b.gramNorm == 0 {
		return 0
	}
	small, large := a.grams, b.grams
	if len(small) > len(large) {
		small, large = large, small
	}
	dot := 0.0
	for g, n := range small {
		dot += n * large[g]
	}
	return dot / (a.gramNorm * b.gramNorm)
}
