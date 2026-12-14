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

func TestEmbeddedVotesDocument_RecordsTheFloorsItWasHeldToAndNoRefitMayLoosenThem(t *testing.T) {
	doc, err := wiring.EmbeddedVotesDocument()
	if err != nil {
		t.Fatal(err)
	}

	h, f := doc.HeldOut, doc.Floors
	if len(f.AcceptedRegression) > 0 {
		return
	}
	if f.AtOne != h.AtOne || f.MRR != h.MRR || f.OracleDuplicates != h.OracleDuplicates || f.FalseMergeQueries != h.FalseMergeQueries || len(f.WithoutProvider) != len(h.WithoutProvider) {
		t.Fatalf("floors %+v differ from the held-out %+v with no accepted regression recorded", f, h)
	}
	for _, row := range h.WithoutProvider {
		i := slices.IndexFunc(f.WithoutProvider, func(r votesmodel.FloorRow) bool { return r.Name == row.Name })
		if i < 0 || f.WithoutProvider[i].AtOne != row.AtOne || f.WithoutProvider[i].MRR != row.MRR {
			t.Errorf("without %s: floors %+v, held-out %+v", row.Name, f.WithoutProvider, row)
		}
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
