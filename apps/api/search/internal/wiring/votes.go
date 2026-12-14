package wiring

import (
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	_ "embed"
	"fmt"
)

//go:embed models/votes.v1.json
var embeddedVotes []byte

func EmbeddedVotes() (domain.Votes, error) {
	_, votes, err := votesmodel.Parse(embeddedVotes)
	if err != nil {
		return domain.Votes{}, fmt.Errorf("load the embedded ranking votes: %w", err)
	}
	return votes, nil
}
