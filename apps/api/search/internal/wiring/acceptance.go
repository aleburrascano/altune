package wiring

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/core"
	"altune/api/search/internal/learning"
	"fmt"
)

var _ learning.Acceptance = acceptance{}

func ServerAcceptance(live []core.Provider) learning.Acceptance {
	return acceptance{live: live}
}

type acceptance struct {
	live []core.Provider
}

func (acceptance) Matcher(document []byte) (matchermodel.Document, core.Matcher, error) {
	doc, matcher, err := matchermodel.Parse(document)
	if err != nil {
		return matchermodel.Document{}, core.Matcher{}, fmt.Errorf("parse the same-item model: %w", err)
	}
	return doc, matcher, nil
}

func (a acceptance) Votes(document []byte) (votesmodel.Document, core.Votes, error) {
	doc, votes, err := votesmodel.Parse(document)
	if err != nil {
		return votesmodel.Document{}, core.Votes{}, fmt.Errorf("parse the ranking votes: %w", err)
	}
	if err := RequireVotesForLiveProviders(votes, a.live); err != nil {
		return votesmodel.Document{}, core.Votes{}, fmt.Errorf("check the ranking votes: %w", err)
	}
	return doc, votes, nil
}
