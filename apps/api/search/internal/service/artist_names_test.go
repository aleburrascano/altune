package service_test

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"context"
	"errors"
	"testing"
)

type namer func(ctx context.Context, provider domain.Provider, externalID string) (string, error)

func (n namer) GetArtistName(ctx context.Context, provider domain.Provider, externalID string) (string, error) {
	return n(ctx, provider, externalID)
}

func TestArtistNames_AsksTheProviderThatServesTheArtist(t *testing.T) {
	names, err := service.NewArtistNames(map[domain.Provider]ports.ArtistNamer{
		domain.ProviderDeezer: namer(func(_ context.Context, _ domain.Provider, id string) (string, error) { return "Artist " + id, nil }),
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := names.Name(t.Context(), domain.ProviderDeezer, "42")

	if err != nil || got != "Artist 42" {
		t.Errorf("Name = %q, %v; want Artist 42", got, err)
	}
}

func TestArtistNames_RefusesAnUnservedProviderAnEmptyNameAndAFailure(t *testing.T) {
	names, err := service.NewArtistNames(map[domain.Provider]ports.ArtistNamer{
		domain.ProviderDeezer:  namer(func(context.Context, domain.Provider, string) (string, error) { return "", nil }),
		domain.ProviderSpotify: namer(func(context.Context, domain.Provider, string) (string, error) { return "", errors.New("down") }),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range []domain.Provider{domain.ProviderDeezer, domain.ProviderSpotify, domain.ProviderAppleMusic} {
		if got, err := names.Name(t.Context(), provider, "1"); err == nil {
			t.Errorf("Name(%s) = %q, nil; want an error", provider, got)
		}
	}
}

func TestNewArtistNames_RefusesNoProviders(t *testing.T) {
	if _, err := service.NewArtistNames(nil); err == nil {
		t.Error("NewArtistNames(nil) err = nil, want an error")
	}
}
