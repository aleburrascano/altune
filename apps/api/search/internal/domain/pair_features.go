package domain

import (
	"math"
	"slices"
)

type PairFeatures [pairFeatureCount]float64

const pairFeatureCount = 15

func PairFeatureNames() []string {
	return []string{
		"is_album",
		"title_token_jaccard",
		"title_trigram_cosine",
		"version_labels_equal",
		"lead_credit_equal",
		"credit_token_jaccard",
		"length_delta_log",
		"lengths_known",
		"track_counts_equal",
		"track_counts_known",
		"release_delta_days_log",
		"release_dates_known",
		"record_types_agree",
		"explicit_agree",
		"own_ids_differ",
	}
}

func FeaturesOf(a, b ItemProfile) PairFeatures {
	var f PairFeatures
	f[0] = flag(a.result.Kind == ResultKindAlbum)
	f[1] = jaccard(a.words, b.words)
	f[2] = cosine(a, b)
	f[3] = flag(slices.Equal(a.labels, b.labels))
	f[4] = flag(a.lead != "" && a.lead == b.lead)
	f[5] = jaccard(a.credit, b.credit)
	f[6], f[7] = lengthFeatures(a.result, b.result)
	f[8], f[9] = trackCountFeatures(a.result, b.result)
	if a.dateKnown && b.dateKnown {
		f[10] = math.Log1p(math.Abs(a.days - b.days))
		f[11] = 1
	}
	f[12] = flag(recordTypesAgree(a.result.RecordType, b.result.RecordType))
	f[13] = flag(a.result.Explicit == nil || b.result.Explicit == nil || *a.result.Explicit == *b.result.Explicit)
	f[14] = flag(ownIDsDiffer(a.result.Sources, b.result.Sources))
	return f
}

var indicator = map[bool]float64{false: 0, true: 1}

func flag(v bool) float64 { return indicator[v] }

func lengthFeatures(a, b SearchResult) (delta, known float64) {
	if !a.Duration.Known() || !b.Duration.Known() {
		return 0, 0
	}
	return math.Log1p(math.Abs(a.Duration.Seconds() - b.Duration.Seconds())), 1
}

func trackCountFeatures(a, b SearchResult) (equal, known float64) {
	if a.TrackCount <= 0 || b.TrackCount <= 0 {
		return 0, 0
	}
	return flag(a.TrackCount == b.TrackCount), 1
}

func recordTypesAgree(a, b RecordType) bool {
	pa, pb := ParseRecordType(string(a)), ParseRecordType(string(b))
	return pa == RecordTypeUnknown || pb == RecordTypeUnknown || pa == pb
}

func ownIDsDiffer(a, b []ProviderLink) bool {
	for _, x := range a {
		sameProvider, sameID := false, false
		for _, y := range b {
			if x.Provider != y.Provider {
				continue
			}
			sameProvider = true
			sameID = sameID || x.ExternalID == y.ExternalID
		}
		if sameProvider && !sameID {
			return true
		}
	}
	return false
}
