package discographyreplay

import (
	"altune/api/platform/outbound"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const (
	DeezerBaseURL  = "https://api.deezer.com"
	deezerProvider = "deezer"
)

var errNoArtistName = errors.New("the provider returned no artist name")

type Namer interface {
	ArtistName(ctx context.Context, provider, externalID string) (string, error)
}

type DeezerNames struct {
	client  *http.Client
	baseURL string
}

func NewDeezerNames(client *http.Client, baseURL string) *DeezerNames {
	return &DeezerNames{client: client, baseURL: baseURL}
}

func (d *DeezerNames) ArtistName(ctx context.Context, provider, externalID string) (string, error) {
	if provider != deezerProvider {
		return "", fmt.Errorf("%w: only %s artist names are looked up, not %s", errNoArtistName, deezerProvider, provider)
	}
	var body struct {
		Name  string `json:"name"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := outbound.GetJSON(ctx, d.client, d.baseURL+"/artist/"+url.PathEscape(externalID), &body); err != nil {
		return "", fmt.Errorf("get the %s artist: %w", deezerProvider, err)
	}
	if body.Error != nil {
		return "", fmt.Errorf("%w: %s says %q", errNoArtistName, deezerProvider, body.Error.Message)
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return "", fmt.Errorf("%w: %s", errNoArtistName, deezerProvider)
	}
	return name, nil
}
