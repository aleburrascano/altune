package listenbrainz

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var ErrClientRequired = errors.New("listenbrainz: an HTTP client is required")

const popularityURL = "https://api.listenbrainz.org/1/popularity/"

type Listens struct {
	client *http.Client
}

func NewListens(client *http.Client) (*Listens, error) {
	if client == nil {
		return nil, ErrClientRequired
	}
	return &Listens{client: client}, nil
}

type popularity struct {
	Recording    core.MusicBrainzID `json:"recording_mbid"`
	ReleaseGroup core.MusicBrainzID `json:"release_group_mbid"`
	Artist       core.MusicBrainzID `json:"artist_mbid"`
	Listens      *int64             `json:"total_listen_count"`
	Listeners    *int64             `json:"total_user_count"`
}

func (p popularity) id() core.MusicBrainzID {
	switch {
	case p.Recording != "":
		return p.Recording
	case p.ReleaseGroup != "":
		return p.ReleaseGroup
	default:
		return p.Artist
	}
}

func entityOf(kind find.Kind) (path, field string) {
	switch kind {
	case find.KindTrack:
		return "recording", "recording_mbids"
	case find.KindAlbum:
		return "release-group", "release_group_mbids"
	case find.KindArtist:
		return "artist", "artist_mbids"
	}
	return "artist", "artist_mbids"
}

func (l *Listens) Counts(ctx context.Context, kind find.Kind, ids []core.MusicBrainzID) ([]store.ListenCount, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	path, field := entityOf(kind)
	body, err := json.Marshal(map[string][]core.MusicBrainzID{field: ids})
	if err != nil {
		return nil, fmt.Errorf("encode listenbrainz %s ids: %w", path, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, popularityURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("listenbrainz %s: %w", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	answer, err := providers.FillCall(l.client, req)
	if err != nil {
		return nil, fmt.Errorf("listenbrainz %s: %w", path, err)
	}
	var found []popularity
	if answer.Status == http.StatusNotFound {
		return countsOf(ids, nil), nil
	}
	if err := json.Unmarshal(answer.Body, &found); err != nil {
		return nil, fmt.Errorf("decode listenbrainz %s: %w", path, err)
	}
	return countsOf(ids, found), nil
}

func countsOf(ids []core.MusicBrainzID, found []popularity) []store.ListenCount {
	byID := make(map[core.MusicBrainzID]popularity, len(found))
	for _, p := range found {
		byID[p.id()] = p
	}
	counts := make([]store.ListenCount, len(ids))
	for i, id := range ids {
		counts[i] = store.ListenCount{MusicBrainz: id}
		if p, ok := byID[id]; ok && p.Listens != nil && p.Listeners != nil {
			counts[i] = store.ListenCount{MusicBrainz: id, Listens: *p.Listens, Listeners: *p.Listeners, Known: true}
		}
	}
	return counts
}
