package itunes

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	itunesAPIBaseURL = "https://itunes.apple.com"
	itunesUserAgent  = "Altune/1.0 (music manager; self-hosted)"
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

const artistSongsLimit = "200"

type songsAnswer struct {
	Results []struct {
		WrapperType          string `json:"wrapperType"`
		TrackName            string `json:"trackName"`
		CollectionID         int64  `json:"collectionId"`
		CollectionName       string `json:"collectionName"`
		CollectionArtistName string `json:"collectionArtistName"`
		CollectionArtistID   int64  `json:"collectionArtistId"`
		ArtistName           string `json:"artistName"`
		ArtistID             int64  `json:"artistId"`
	} `json:"results"`
}

var releaseSuffix = map[string]core.RecordType{" - Single": core.RecordTypeSingle, " - EP": core.RecordTypeEP}

func (c *StoreCredits) lookupSongs(ctx context.Context, apple store.AppleArtistID) (songsAnswer, error) {
	query := url.Values{"id": {string(apple)}, "entity": {"song"}, "limit": {artistSongsLimit}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, itunesAPIBaseURL+"/lookup?"+query.Encode(), http.NoBody)
	if err != nil {
		return songsAnswer{}, fmt.Errorf("itunes artist songs: %w", err)
	}
	req.Header.Set("User-Agent", itunesUserAgent)
	answer, err := providers.FillCall(c.client, req)
	if err != nil {
		return songsAnswer{}, fmt.Errorf("itunes artist songs: %w", err)
	}
	if answer.Status == http.StatusNotFound {
		return songsAnswer{}, nil
	}
	var found songsAnswer
	if err := json.Unmarshal(answer.Body, &found); err != nil {
		return songsAnswer{}, fmt.Errorf("decode itunes artist songs: %w", err)
	}
	return found, nil
}

func (c *StoreCredits) ArtistSongs(ctx context.Context, apple store.AppleArtistID) ([]store.AppleSong, error) {
	found, err := c.lookupSongs(ctx, apple)
	if err != nil {
		return nil, err
	}
	var songs []store.AppleSong
	for _, r := range found.Results {
		if r.WrapperType != "track" || r.CollectionID <= 0 {
			continue
		}
		title, release := releaseOf(strings.TrimSpace(r.CollectionName))
		songs = append(songs, store.AppleSong{
			Candidate: store.AppearanceCandidate{
				Collection: store.AppleCollectionID(strconv.FormatInt(r.CollectionID, 10)),
				Title:      title,
				Lead:       cmp.Or(strings.TrimSpace(r.CollectionArtistName), strings.TrimSpace(r.ArtistName)),
				Release:    release,
			},
			LeadApple: appleIDOf(cmp.Or(r.CollectionArtistID, r.ArtistID)),
		})
	}
	return songs, nil
}

func (c *StoreCredits) CreditedTitles(ctx context.Context, apple store.AppleArtistID) ([]string, error) {
	found, err := c.lookupSongs(ctx, apple)
	if err != nil {
		return nil, err
	}
	var titles []string
	for _, r := range found.Results {
		if title := strings.TrimSpace(r.TrackName); r.WrapperType == "track" && title != "" {
			titles = append(titles, title)
		}
	}
	return titles, nil
}

func releaseOf(name string) (string, core.RecordType) {
	for suffix, release := range releaseSuffix {
		if title, ok := strings.CutSuffix(name, suffix); ok {
			return title, release
		}
	}
	return name, core.RecordTypeAlbum
}

func appleIDOf(id int64) store.AppleArtistID {
	if id <= 0 {
		return ""
	}
	return store.AppleArtistID(strconv.FormatInt(id, 10))
}
