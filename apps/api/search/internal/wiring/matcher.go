package wiring

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	_ "embed"
	"fmt"
)

//go:embed models/sameitem.v1.json
var embeddedMatcher []byte

func EmbeddedMatcher() (domain.Matcher, error) {
	_, matcher, err := matchermodel.Parse(embeddedMatcher)
	if err != nil {
		return domain.Matcher{}, fmt.Errorf("load the embedded same-item model: %w", err)
	}
	return matcher, nil
}

func EmbeddedMatcherDocument() (matchermodel.Document, error) {
	doc, _, err := matchermodel.Parse(embeddedMatcher)
	if err != nil {
		return matchermodel.Document{}, fmt.Errorf("load the embedded same-item model: %w", err)
	}
	return doc, nil
}
