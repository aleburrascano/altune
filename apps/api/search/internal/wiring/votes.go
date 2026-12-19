package wiring

import (
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/core"
	_ "embed"
	"errors"
	"fmt"
)

//go:embed models/votes.v1.json
var embeddedVotes []byte

func EmbeddedVotes() (core.Votes, error) {
	_, votes, err := votesmodel.Parse(embeddedVotes)
	if err != nil {
		return core.Votes{}, fmt.Errorf("load the embedded ranking votes: %w", err)
	}
	return votes, nil
}

var ErrLiveProviderWithoutVote = errors.New("a provider that is live in search has no weight in the ranking votes")

func requireVotesToServe(d Deps, votes core.Votes, live []core.Provider) error {
	if d.Replay {
		return nil
	}
	return RequireVotesForLiveProviders(votes, live)
}

func RequireVotesForLiveProviders(votes core.Votes, live []core.Provider) error {
	missing := votes.Unweighted(live)
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %v; refit the votes with `api search-fit-votes -search <capture> -recordings <file> -out apps/api/search/internal/wiring/models/votes.v1.json` on a capture that includes it", ErrLiveProviderWithoutVote, missing)
}

func EmbeddedVotesDocument() (votesmodel.Document, error) {
	doc, _, err := votesmodel.Parse(embeddedVotes)
	if err != nil {
		return votesmodel.Document{}, fmt.Errorf("load the embedded ranking votes: %w", err)
	}
	return doc, nil
}
