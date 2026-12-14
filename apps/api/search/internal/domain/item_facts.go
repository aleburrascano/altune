package domain

import (
	"altune/api/shared/music"
	"slices"
	"strings"
)

type FactOrigin string

const (
	FactOriginListing FactOrigin = "listing"
	FactOriginDetail  FactOrigin = "detail"
)

type SourceRef struct {
	Provider   Provider
	ExternalID ProviderExternalID
	Kind       ResultKind
}

func (r SourceRef) Factual() bool {
	return r.Provider != "" && r.ExternalID != "" && (r.Kind == ResultKindTrack || r.Kind == ResultKindAlbum)
}

type ItemFacts struct {
	ISRCs []string
	UPCs  []string
}

func (f ItemFacts) Empty() bool { return len(f.ISRCs) == 0 && len(f.UPCs) == 0 }

func (f ItemFacts) With(kind ResultKind, value string) ItemFacts {
	if kind == ResultKindAlbum {
		f.UPCs = append(slices.Clone(f.UPCs), value)
		return f
	}
	f.ISRCs = append(slices.Clone(f.ISRCs), value)
	return f
}

func (f ItemFacts) Has(kind ResultKind) bool {
	if kind == ResultKindAlbum {
		return len(f.UPCs) > 0
	}
	return len(f.ISRCs) > 0
}

type Observation struct {
	Ref    SourceRef
	Origin FactOrigin
	Facts  ItemFacts
}

func (o Observation) Cleaned() (Observation, bool) {
	if !o.Ref.Factual() {
		return Observation{}, false
	}
	if o.Origin != FactOriginListing && o.Origin != FactOriginDetail {
		return Observation{}, false
	}
	o.Facts = o.Facts.ofKind(o.Ref.Kind)
	return o, !o.Facts.Empty()
}

func (f ItemFacts) ofKind(kind ResultKind) ItemFacts {
	if kind == ResultKindTrack {
		return ItemFacts{ISRCs: cleanAll(f.ISRCs, ValidISRC)}
	}
	return ItemFacts{UPCs: cleanAll(f.UPCs, ValidUPC)}
}

func cleanAll(raw []string, valid func(string) string) []string {
	var out []string
	for _, v := range raw {
		if c := valid(v); c != "" && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out
}

const (
	upcShortest = 12
	upcLongest  = 14
)

func ValidUPC(raw string) string {
	digits := strings.TrimSpace(raw)
	if len(digits) < upcShortest || len(digits) > upcLongest {
		return ""
	}
	sum := 0
	for i := range len(digits) {
		d := digits[len(digits)-1-i]
		if d < '0' || d > '9' {
			return ""
		}
		weight := 1
		if i%2 == 1 {
			weight = 3
		}
		if i > 0 {
			sum += int(d-'0') * weight
		}
	}
	if (10-sum%10)%10 != int(digits[len(digits)-1]-'0') {
		return ""
	}
	return digits
}

func sourceRefs(r SearchResult) []SourceRef {
	refs := make([]SourceRef, 0, len(r.Sources))
	for _, s := range r.Sources {
		ref := SourceRef{Provider: s.Provider, ExternalID: s.ExternalID, Kind: r.Kind}
		if ref.Factual() {
			refs = append(refs, ref)
		}
	}
	return refs
}

func ownFacts(r SearchResult) ItemFacts {
	if r.Kind != ResultKindTrack && r.Kind != ResultKindAlbum {
		return ItemFacts{}
	}
	return ItemFacts{ISRCs: []string{r.ISRC}, UPCs: []string{r.UPC}}.ofKind(r.Kind)
}

func MissingFacts(groups [][]SearchResult) []SourceRef {
	seen := map[SourceRef]bool{}
	var missing []SourceRef
	for _, group := range groups {
		for _, r := range group {
			if ownFacts(r).Has(r.Kind) {
				continue
			}
			for _, ref := range sourceRefs(r) {
				if !seen[ref] {
					seen[ref] = true
					missing = append(missing, ref)
				}
			}
		}
	}
	return missing
}

func ObservedFacts(groups [][]SearchResult) []Observation {
	var observed []Observation
	for _, group := range groups {
		for _, r := range group {
			own := ownFacts(r)
			if !own.Has(r.Kind) {
				continue
			}
			for _, ref := range sourceRefs(r) {
				observed = append(observed, Observation{Ref: ref, Origin: FactOriginListing, Facts: own})
			}
		}
	}
	return observed
}

func FillFacts(groups [][]SearchResult, facts map[SourceRef]ItemFacts) [][]SearchResult {
	filled := make([][]SearchResult, len(groups))
	for i, group := range groups {
		filled[i] = make([]SearchResult, len(group))
		for j, r := range group {
			filled[i][j] = fillResult(r, facts)
		}
	}
	return filled
}

func fillResult(r SearchResult, facts map[SourceRef]ItemFacts) SearchResult {
	if ownFacts(r).Has(r.Kind) {
		return r
	}
	var stored []string
	for _, ref := range sourceRefs(r) {
		if f, ok := facts[ref]; ok {
			stored = append(stored, f.valuesOf(r.Kind)...)
		}
	}
	slices.Sort(stored)
	stored = slices.Compact(stored)
	if len(stored) == 0 {
		return r
	}
	return withValues(r, stored)
}

func withValues(r SearchResult, values []string) SearchResult {
	if r.Kind == ResultKindTrack {
		r.ISRC, r.OtherISRCs = values[0], slices.Clone(values[1:])
		return r
	}
	r.UPC, r.OtherUPCs = values[0], slices.Clone(values[1:])
	return r
}

func (f ItemFacts) valuesOf(kind ResultKind) []string {
	if kind == ResultKindTrack {
		return f.ISRCs
	}
	return f.UPCs
}

func (r SearchResult) ISRCSet() []string {
	return identifierSet(r.ISRC, r.OtherISRCs, music.CanonicalISRC)
}

func (r SearchResult) UPCSet() []string {
	return identifierSet(r.UPC, r.OtherUPCs, strings.TrimSpace)
}

func identifierSet(primary string, others []string, canonical func(string) string) []string {
	var set []string
	for _, v := range append([]string{primary}, others...) {
		if c := canonical(v); c != "" && !slices.Contains(set, c) {
			set = append(set, c)
		}
	}
	return set
}

func (r *SearchResult) CarryCodes(from ...SearchResult) {
	var isrcs, upcs []string
	for _, f := range from {
		isrcs = append(isrcs, f.ISRCSet()...)
		upcs = append(upcs, f.UPCSet()...)
	}
	r.OtherISRCs = remainder(music.CanonicalISRC(r.ISRC), isrcs)
	r.OtherUPCs = remainder(strings.TrimSpace(r.UPC), upcs)
}

func remainder(primary string, all []string) []string {
	var out []string
	for _, v := range all {
		if v != primary && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func sharesAny(a, b []string) bool {
	return slices.ContainsFunc(a, func(v string) bool { return slices.Contains(b, v) })
}

func DisagreeingSources(merged []SearchResult, known map[SourceRef]ItemFacts) []SourceRef {
	var disagreeing []SourceRef
	for _, r := range merged {
		refs := sourceRefs(r)
		if len(refs) < 2 {
			continue
		}
		if sourcesDisagree(r.Kind, refs, known) {
			disagreeing = append(disagreeing, refs...)
		}
	}
	return disagreeing
}

func sourcesDisagree(kind ResultKind, refs []SourceRef, known map[SourceRef]ItemFacts) bool {
	var sets [][]string
	for _, ref := range refs {
		f := known[ref]
		values := f.ISRCs
		if kind == ResultKindAlbum {
			values = f.UPCs
		}
		if len(values) > 0 {
			sets = append(sets, values)
		}
	}
	for i := range sets {
		for j := i + 1; j < len(sets); j++ {
			if !slices.ContainsFunc(sets[i], func(v string) bool { return slices.Contains(sets[j], v) }) {
				return true
			}
		}
	}
	return false
}
