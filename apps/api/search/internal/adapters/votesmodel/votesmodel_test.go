package votesmodel_test

import (
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"errors"
	"strings"
	"testing"
)

func document() votesmodel.Document {
	return votesmodel.Document{
		Weights:          make([]float64, domain.VoteFeatureCount()),
		TrainingDataHash: "abc",
		HeldOut:          votesmodel.HeldOut{Folds: 5, AtOne: 7},
	}
}

func TestEncodeThenParse_GivesReadyVotesAndTheMetrics(t *testing.T) {
	raw, err := votesmodel.Encode(document())
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	doc, votes, err := votesmodel.Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !votes.Ready() || doc.HeldOut.AtOne != 7 || doc.TrainingDataHash != "abc" || doc.Version != votesmodel.FormatVersion {
		t.Errorf("document = %+v, ready = %v", doc, votes.Ready())
	}
}

func TestEncode_WritesTheCodesFeatureNamesWhateverTheCallerSet(t *testing.T) {
	doc := document()
	doc.Features = []string{"stale"}

	raw, err := votesmodel.Encode(doc)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(raw), "stale") || !strings.Contains(string(raw), "relevance") {
		t.Errorf("the encoded model carries the caller's feature list:\n%s", raw)
	}
}

func TestParse_RefusesAModelThatDoesNotMatchTheCode(t *testing.T) {
	raw, err := votesmodel.Encode(document())
	if err != nil {
		t.Fatal(err)
	}
	good := string(raw)
	cases := map[string]string{
		"a renamed feature": strings.Replace(good, "relevance", "relevancy", 1),
		"another version":   strings.Replace(good, `"version": 1`, `"version": 2`, 1),
		"an unknown field":  strings.Replace(good, `"weights"`, `"query_text": "x", "weights"`, 1),
		"not json":          "weights",
		"an empty object":   "{}",
		"a missing weight":  strings.Replace(good, `"weights": [`, `"weights": [1, `, 1),
	}
	for name, body := range cases {
		if _, _, err := votesmodel.Parse([]byte(body)); err == nil {
			t.Errorf("%s: Parse accepted it", name)
		}
	}
}

func TestParse_ARenamedFeatureIsAFeatureMismatch(t *testing.T) {
	raw, err := votesmodel.Encode(document())
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = votesmodel.Parse([]byte(strings.Replace(string(raw), "relevance", "relevancy", 1)))

	if !errors.Is(err, domain.ErrVotesFeatures) {
		t.Fatalf("err = %v, want ErrVotesFeatures", err)
	}
}
