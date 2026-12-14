package wiring

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"fmt"
)

var _ learning.Acceptance = acceptance{}

func ServerAcceptance(live []domain.Provider) learning.Acceptance {
	return acceptance{live: live}
}

type acceptance struct {
	live []domain.Provider
}

func (acceptance) Matcher(document []byte) (matchermodel.Document, domain.Matcher, error) {
	doc, matcher, err := matchermodel.Parse(document)
	if err != nil {
		return matchermodel.Document{}, domain.Matcher{}, fmt.Errorf("parse the same-item model: %w", err)
	}
	return doc, matcher, nil
}

func (a acceptance) Votes(document []byte) (votesmodel.Document, domain.Votes, error) {
	doc, votes, err := votesmodel.Parse(document)
	if err != nil {
		return votesmodel.Document{}, domain.Votes{}, fmt.Errorf("parse the ranking votes: %w", err)
	}
	if err := RequireVotesForLiveProviders(votes, a.live); err != nil {
		return votesmodel.Document{}, domain.Votes{}, fmt.Errorf("check the ranking votes: %w", err)
	}
	return doc, votes, nil
}
