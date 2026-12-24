package itunes

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core/store"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

var ErrStoreClientRequired = errors.New("itunes store credits: an HTTP client is required")

type StoreCredits struct {
	client *http.Client
}

func NewStoreCredits(client *http.Client) (*StoreCredits, error) {
	if client == nil {
		return nil, ErrStoreClientRequired
	}
	return &StoreCredits{client: client}, nil
}

type lookupAnswer struct {
	Results []struct {
		WrapperType string `json:"wrapperType"`
		Copyright   string `json:"copyright"`
	} `json:"results"`
}

func (c *StoreCredits) Copyright(ctx context.Context, barcode store.Barcode) (store.Copyright, error) {
	query := url.Values{"upc": {string(barcode)}, "entity": {"album"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, itunesAPIBaseURL+"/lookup?"+query.Encode(), http.NoBody)
	if err != nil {
		return store.Copyright{}, fmt.Errorf("itunes copyright: %w", err)
	}
	req.Header.Set("User-Agent", itunesUserAgent)
	answer, err := providers.FillCall(c.client, req)
	if err != nil {
		return store.Copyright{}, fmt.Errorf("itunes copyright: %w", err)
	}
	if answer.Status == http.StatusNotFound {
		return store.Copyright{}, nil
	}
	var found lookupAnswer
	if err := json.Unmarshal(answer.Body, &found); err != nil {
		return store.Copyright{}, fmt.Errorf("decode itunes copyright: %w", err)
	}
	for _, r := range found.Results {
		if text := strings.TrimSpace(r.Copyright); r.WrapperType == "collection" && text != "" {
			return store.Copyright{Text: text, Found: true}, nil
		}
	}
	return store.Copyright{}, nil
}

func (c *StoreCredits) ArtistSongs(ctx context.Context, apple store.AppleArtistID) ([]store.AppearanceCandidate, error) {
	return nil, nil
}
