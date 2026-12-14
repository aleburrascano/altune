package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"fmt"
	"time"
)

const artistNameTimeout = 10 * time.Second

var errArtistNameAbsent = errors.New("the provider has no name for the artist")

type ArtistNames struct {
	providers map[domain.Provider]ports.ArtistNamer
}

func NewArtistNames(providers map[domain.Provider]ports.ArtistNamer) (*ArtistNames, error) {
	if err := requireCollaborators("the artist names service", collaborator{"providers", providers == nil}); err != nil {
		return nil, err
	}
	return &ArtistNames{providers: providers}, nil
}

func (s *ArtistNames) Name(ctx context.Context, provider domain.Provider, externalID string) (string, error) {
	namer, ok := s.providers[provider]
	if !ok {
		return "", fmt.Errorf("%w: %s does not serve artist names", errArtistNameAbsent, provider)
	}
	ctx, cancel := context.WithTimeout(ctx, artistNameTimeout)
	defer cancel()
	name, err := namer.GetArtistName(ctx, provider, externalID)
	if err != nil {
		return "", fmt.Errorf("get the artist name from %s: %w", provider, err)
	}
	if name == "" {
		return "", fmt.Errorf("%w: %s returned an empty name", errArtistNameAbsent, provider)
	}
	return name, nil
}
