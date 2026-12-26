package main

import (
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	deezerAuthURL  = "https://auth.deezer.com/login/anonymous?jo=p&rto=c&i=c"
	deezerPipeURL  = "https://pipe.deezer.com/api"
	deezerInterval = 200 * time.Millisecond
)

const deezerLyricsQuery = `query SynchronizedLyrics($trackId: String!) {
  track(trackId: $trackId) {
    id
    lyrics {
      id
      copyright
      text
      writers
      synchronizedLines { lrcTimestamp line milliseconds duration }
    }
  }
}`

type deezerEndpoint struct {
	decodedAs
	fetch deezerFetch
}

type deezerFetch func(deezer *deezerSession, ctx context.Context, id string) (json.RawMessage, error)

var deezerEndpoints = map[string]deezerEndpoint{
	"auth_anonymous": {"fetch.out", (*deezerSession).anonymous},
	"lyrics":         {"parseSynchronizedLyrics.env", (*deezerSession).lyrics},
}

func deezerProvider() provider {
	return provider{
		adapter:   "apps/api/playback/internal/adapters/deezer",
		decodedAs: decodedTypes(deezerEndpoints),
		source: func(client *http.Client) (source, error) {
			urls := deezerURLs{auth: deezerAuthURL, pipe: deezerPipeURL}
			return newDeezerSource(client, urls, newIntervalGate(clock.Now, deezerInterval)), nil
		},
	}
}

type deezerURLs struct {
	auth string
	pipe string
}

type deezerSession struct {
	client *http.Client
	urls   deezerURLs
	gate   *intervalGate
	jwt    string
}

func newDeezerSource(client *http.Client, urls deezerURLs, gate *intervalGate) liveSource {
	deezer := &deezerSession{client: client, urls: urls, gate: gate}
	fetchers := liveSource{}
	for entity, endpoint := range deezerEndpoints {
		fetchers[entity] = func(ctx context.Context, id string) (json.RawMessage, error) {
			return endpoint.fetch(deezer, ctx, id)
		}
	}
	return fetchers
}

func (deezer *deezerSession) lyrics(ctx context.Context, trackID string) (json.RawMessage, error) {
	jwt, err := deezer.token(ctx)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{
		"operationName": "SynchronizedLyrics",
		"query":         deezerLyricsQuery,
		"variables":     map[string]string{"trackId": trackID},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	return pacedFetch(ctx, deezer.client, deezer.gate, request{method: http.MethodPost, url: deezer.urls.pipe, body: payload, header: map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer " + jwt,
	}})
}

func (deezer *deezerSession) anonymous(ctx context.Context, _ string) (json.RawMessage, error) {
	return pacedFetch(ctx, deezer.client, deezer.gate, request{method: http.MethodGet, url: deezer.urls.auth})
}

func (deezer *deezerSession) token(ctx context.Context) (string, error) {
	if deezer.jwt != "" {
		return deezer.jwt, nil
	}
	body, err := deezer.anonymous(ctx, "")
	if err != nil {
		return "", err
	}
	var out struct {
		JWT string `json:"jwt"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("deezer anonymous jwt: %w", err)
	}
	if out.JWT = strings.TrimSpace(out.JWT); out.JWT == "" {
		return "", errors.New("deezer anonymous auth returned no jwt")
	}
	deezer.jwt = out.JWT
	return deezer.jwt, nil
}
