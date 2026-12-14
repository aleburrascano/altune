package matchermodel_test

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"errors"
	"strings"
	"testing"
)

func document() matchermodel.Document {
	n := len(domain.PairFeatureNames())
	doc := matchermodel.Document{
		Weights: make([]float64, n), Means: make([]float64, n), Scales: make([]float64, n),
		Bias: -1, Cutoff: 0.4, TrainingDataHash: "abc",
		HeldOut: matchermodel.HeldOut{Folds: 5, AUC: 0.9},
	}
	for i := range doc.Scales {
		doc.Scales[i] = 1
	}
	return doc
}

func TestEncodeThenParse_GivesAReadyMatcherWithTheCutoffAndTheMetrics(t *testing.T) {
	raw, err := matchermodel.Encode(document())
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	doc, matcher, err := matchermodel.Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !matcher.Ready() || matcher.Cutoff() != 0.4 {
		t.Errorf("matcher ready = %v, cutoff = %v", matcher.Ready(), matcher.Cutoff())
	}
	if doc.HeldOut.AUC != 0.9 || doc.TrainingDataHash != "abc" || doc.Version != matchermodel.FormatVersion {
		t.Errorf("document = %+v", doc)
	}
}

func TestEncode_WritesTheCodesFeatureNamesWhateverTheCallerSet(t *testing.T) {
	doc := document()
	doc.Features = []string{"stale"}

	raw, err := matchermodel.Encode(doc)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(raw), "stale") || !strings.Contains(string(raw), "title_token_jaccard") {
		t.Errorf("the encoded model carries the caller's feature list:\n%s", raw)
	}
}

func TestParse_RefusesAModelThatDoesNotMatchTheCode(t *testing.T) {
	raw, err := matchermodel.Encode(document())
	if err != nil {
		t.Fatal(err)
	}
	good := string(raw)
	cases := map[string]string{
		"a renamed feature":  strings.Replace(good, "title_token_jaccard", "title_jaccard", 1),
		"another version":    strings.Replace(good, `"version": 1`, `"version": 2`, 1),
		"an unknown field":   strings.Replace(good, `"bias"`, `"query_text": "x", "bias"`, 1),
		"not json":           "weights",
		"an empty object":    "{}",
		"a missing weight":   strings.Replace(good, `"weights": [`, `"weights": [1, `, 1),
		"a trailing feature": strings.Replace(good, `"explicit_agree",`, `"explicit_agree", "extra",`, 1),
	}
	for name, body := range cases {
		if _, _, err := matchermodel.Parse([]byte(body)); err == nil {
			t.Errorf("%s: Parse accepted it", name)
		}
	}
}

func TestParse_ARenamedFeatureIsAFeatureMismatchNotAShapeError(t *testing.T) {
	raw, err := matchermodel.Encode(document())
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = matchermodel.Parse([]byte(strings.Replace(string(raw), "title_token_jaccard", "title_jaccard", 1)))

	if !errors.Is(err, domain.ErrMatcherFeatures) {
		t.Fatalf("err = %v, want ErrMatcherFeatures", err)
	}
}
