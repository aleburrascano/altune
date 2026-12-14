package wiring_test

import (
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/wiring"
	"errors"
	"os"
	"slices"
	"strings"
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

func votesWithoutAWeightFor(t *testing.T, provider domain.Provider) domain.Votes {
	t.Helper()
	names := domain.VoteFeatureNames()
	weights := make([]float64, len(names))
	for i, name := range names {
		weights[i] = 1
		if name == "rank:"+provider.String() {
			weights[i] = 0
		}
	}
	votes, err := domain.NewVotes(names, weights)
	if err != nil {
		t.Fatal(err)
	}
	return votes
}

func TestRequireVotesForLiveProviders_RefusesAProviderWithAZeroVoteNamingItAndTheRefitCommand(t *testing.T) {
	votes := votesWithoutAWeightFor(t, domain.ProviderSpotify)

	err := wiring.RequireVotesForLiveProviders(votes, []domain.Provider{domain.ProviderDeezer, domain.ProviderSpotify})

	if !errors.Is(err, wiring.ErrLiveProviderWithoutVote) || !strings.Contains(err.Error(), "spotify") || !strings.Contains(err.Error(), "search-fit-votes") {
		t.Fatalf("err = %v, want it to wrap ErrLiveProviderWithoutVote, name spotify and name search-fit-votes", err)
	}
	if strings.Contains(err.Error(), "deezer") {
		t.Errorf("err = %v, names a provider that has a vote", err)
	}
}

func TestRequireVotesToServe_FailsTheServeWiringButNotTheReplayWiringForAProviderWithoutAVote(t *testing.T) {
	votes := votesWithoutAWeightFor(t, domain.ProviderSpotify)
	live := []domain.Provider{domain.ProviderDeezer, domain.ProviderSpotify}

	if err := wiring.RequireVotesToServe(wiring.Deps{}, votes, live); !errors.Is(err, wiring.ErrLiveProviderWithoutVote) {
		t.Errorf("serve wiring: err = %v, want ErrLiveProviderWithoutVote", err)
	}
	if err := wiring.RequireVotesToServe(wiring.Deps{Replay: true}, votes, live); err != nil {
		t.Errorf("replay wiring: err = %v, want the capture that fits the new provider to be allowed", err)
	}
}

func TestRequireVotesForLiveProviders_AcceptsProvidersThatAllHaveAVoteAndAProviderThatIsNotLive(t *testing.T) {
	votes := votesWithoutAWeightFor(t, domain.ProviderDiscogs)

	if err := wiring.RequireVotesForLiveProviders(votes, []domain.Provider{domain.ProviderDeezer, domain.ProviderSpotify}); err != nil {
		t.Fatalf("err = %v, want none while the only unweighted provider is not live", err)
	}
}

func TestRequireVotesForLiveProviders_RefusesAProviderTheVotesDoNotKnowAtAll(t *testing.T) {
	votes := votesWithoutAWeightFor(t, domain.ProviderSpotify)

	err := wiring.RequireVotesForLiveProviders(votes, []domain.Provider{"newprovider"})

	if !errors.Is(err, wiring.ErrLiveProviderWithoutVote) || !strings.Contains(err.Error(), "newprovider") {
		t.Fatalf("err = %v, want the unknown provider named", err)
	}
}

func TestEmbeddedVotesDocument_RecordsTheGateItWasMeasuredWithAndTheSourceOfItsMetrics(t *testing.T) {
	doc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		t.Fatal(err)
	}

	if doc.Gate.BootstrapDraws <= 0 || doc.Gate.IntervalLevel <= 0 || doc.Gate.IntervalLevel >= 1 {
		t.Errorf("gate = %+v, want a positive draw count and a level strictly between 0 and 1", doc.Gate)
	}
	if doc.HeldOut.Source != votesmodel.CrossValidated {
		t.Errorf("metrics source = %q, want %q", doc.HeldOut.Source, votesmodel.CrossValidated)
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
