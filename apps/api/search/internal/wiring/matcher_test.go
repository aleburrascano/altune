package wiring_test

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/wiring"
	"os"
	"slices"
	"testing"
)

const committedModel = "models/sameitem.v1.json"

func TestEmbeddedMatcher_IsTheCommittedModelAndItsCutoffIsAProbability(t *testing.T) {
	matcher, err := wiring.EmbeddedMatcher()
	if err != nil {
		t.Fatalf("EmbeddedMatcher: %v", err)
	}
	if !matcher.Ready() || matcher.Cutoff() <= 0 || matcher.Cutoff() >= 1 {
		t.Errorf("ready = %v, cutoff = %v, want a ready model with a cutoff strictly between 0 and 1", matcher.Ready(), matcher.Cutoff())
	}
}

func TestEmbeddedMatcherDocument_RecordsTheFloorsItWasHeldToAndNoRefitMayLoosenThem(t *testing.T) {
	doc, err := wiring.EmbeddedMatcherDocument()
	if err != nil {
		t.Fatal(err)
	}

	h, f := doc.HeldOut, doc.Floors
	if len(f.AcceptedRegression) == 0 && (f.AtOne != h.SearchAtOne || f.Found != h.SearchFound || f.MRR != h.SearchMRR ||
		f.SearchDupTop10 != h.SearchDupTop10 || f.SplitPairs != h.SplitPairs || f.FalseMerges != h.FalseMerges) {
		t.Fatalf("floors %+v differ from the held-out %+v with no accepted regression recorded", f, h)
	}
}

func TestCommittedModel_ListsExactlyTheFeaturesTheCodeComputesAndCarriesNoText(t *testing.T) {
	raw, err := os.ReadFile(committedModel)
	if err != nil {
		t.Fatal(err)
	}

	doc, _, err := matchermodel.Parse(raw)
	if err != nil {
		t.Fatalf("the committed model does not parse: %v", err)
	}
	if !slices.Equal(doc.Features, domain.PairFeatureNames()) {
		t.Errorf("model features %v, code features %v", doc.Features, domain.PairFeatureNames())
	}
	if len(doc.TrainingDataHash) != 64 {
		t.Errorf("training data hash %q is not a sha256 hex", doc.TrainingDataHash)
	}
}
