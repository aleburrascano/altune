package wiring_test

import (
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/wiring"
	"os"
	"slices"
	"testing"
)

const committedVotes = "models/votes.v1.json"

func TestEmbeddedVotes_IsTheCommittedFileAndIsReady(t *testing.T) {
	votes, err := wiring.EmbeddedVotes()
	if err != nil {
		t.Fatalf("EmbeddedVotes: %v", err)
	}
	if !votes.Ready() {
		t.Error("the embedded votes are not ready")
	}
}

func TestCommittedVotes_ListExactlyTheFeaturesTheCodeComputesAndCarryNoText(t *testing.T) {
	raw, err := os.ReadFile(committedVotes)
	if err != nil {
		t.Fatal(err)
	}

	doc, _, err := votesmodel.Parse(raw)
	if err != nil {
		t.Fatalf("the committed votes do not parse: %v", err)
	}
	if !slices.Equal(doc.Features, domain.VoteFeatureNames()) {
		t.Errorf("file features %v, code features %v", doc.Features, domain.VoteFeatureNames())
	}
	if len(doc.TrainingDataHash) != 64 {
		t.Errorf("training data hash %q is not a sha256 hex", doc.TrainingDataHash)
	}
}
