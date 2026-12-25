package deezer

import (
	"altune/api/platform/outbound"
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/resilience"
	"bytes"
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
	apiBaseURL       = "https://api.deezer.com"
	authAnonymousURL = "https://auth.deezer.com/login/anonymous?jo=p&rto=c&i=c"
	pipeURL          = "https://pipe.deezer.com/api"
	maxBodyBytes     = 1 << 20
	quotaErrorCode   = 4
)

const synchronizedLyricsQuery = `query SynchronizedLyrics($trackId: String!) {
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

var (
	_ ports.LyricsSource = (*LyricsSource)(nil)

	errEmptyToken = errors.New("deezer answered an empty anonymous token")
)

type LyricsSource struct {
	client *http.Client
	tokens *anonymousTokens
}

func NewLyricsSource(client *http.Client, now clock.Func) (*LyricsSource, error) {
	switch {
	case client == nil:
		return nil, fmt.Errorf("NewLyricsSource: the http client: %w", core.ErrCollaboratorRequired)
	case now == nil:
		return nil, fmt.Errorf("NewLyricsSource: the clock: %w", core.ErrCollaboratorRequired)
	}
	return &LyricsSource{client: client, tokens: newAnonymousTokens(client, now)}, nil
}

type apiError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func (e *apiError) Error() string {
	return fmt.Sprintf("deezer api error %d (%s): %s", e.Code, e.Type, e.Message)
}

func (s *LyricsSource) ResolveTrackID(ctx context.Context, artist, title string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", nil
	}
	q := "artist:" + quoted(artist) + " track:" + quoted(title)
	u := apiBaseURL + "/search/track?q=" + url.QueryEscape(q) + "&limit=15&order=RANKING"
	ctx, refusals := outbound.TrackRefusals(ctx)
	var body struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
		Error *apiError `json:"error"`
	}
	if err := outbound.GetJSON(ctx, s.client, u, &body); err != nil {
		return "", fmt.Errorf("search deezer tracks: %w", err)
	}
	if body.Error != nil && body.Error.Code == quotaErrorCode {
		refusals.Report()
	}
	if body.Error != nil {
		return "", body.Error
	}
	for _, track := range body.Data {
		if track.ID != 0 {
			return strconv.FormatInt(track.ID, 10), nil
		}
	}
	return "", nil
}

func quoted(text string) string {
	return `"` + strings.ReplaceAll(text, `"`, "") + `"`
}

func (s *LyricsSource) Lookup(ctx context.Context, trackID string) (core.Lyrics, error) {
	if strings.TrimSpace(trackID) == "" {
		return core.EmptyLyrics(), nil
	}
	body, status, err := s.postRefreshingToken(ctx, trackID)
	if err != nil {
		return core.EmptyLyrics(), err
	}
	if status != http.StatusOK {
		return core.EmptyLyrics(), fmt.Errorf("deezer pipe lyrics returned %d", status)
	}
	return parseSynchronizedLyrics(body)
}

func (s *LyricsSource) postRefreshingToken(ctx context.Context, trackID string) ([]byte, int, error) {
	token, err := s.tokens.get(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("deezer anonymous token: %w", err)
	}
	body, status, err := s.post(ctx, token, trackID)
	if err != nil || status != http.StatusUnauthorized {
		return body, status, err
	}
	s.tokens.invalidate(token)
	token, err = s.tokens.get(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("deezer anonymous token: %w", err)
	}
	return s.post(ctx, token, trackID)
}

func (s *LyricsSource) post(ctx context.Context, token, trackID string) ([]byte, int, error) {
	payload, err := json.Marshal(map[string]any{
		"operationName": "SynchronizedLyrics",
		"query":         synchronizedLyricsQuery,
		"variables":     map[string]string{"trackId": trackID},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("encode the lyrics request for track %s: %w", trackID, err)
	}
	status, body, err := outbound.PostBytesCapped(resilience.MarkRetrySafe(ctx), s.client, pipeURL, bytes.NewReader(payload), maxBodyBytes,
		outbound.WithHeader("Content-Type", "application/json"),
		outbound.WithHeader("Authorization", "Bearer "+token))
	if err != nil {
		return nil, status, fmt.Errorf("post the lyrics request for track %s: %w", trackID, err)
	}
	return body, status, nil
}

func parseSynchronizedLyrics(body []byte) (core.Lyrics, error) {
	var env struct {
		Data struct {
			Track struct {
				Lyrics *struct {
					Copyright         string `json:"copyright"`
					Text              string `json:"text"`
					Writers           string `json:"writers"`
					SynchronizedLines []struct {
						LRCTimestamp string `json:"lrcTimestamp"`
						Line         string `json:"line"`
						Milliseconds int64  `json:"milliseconds"`
						Duration     int64  `json:"duration"`
					} `json:"synchronizedLines"`
				} `json:"lyrics"`
			} `json:"track"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return core.EmptyLyrics(), fmt.Errorf("decode deezer lyrics: %w", err)
	}
	src := env.Data.Track.Lyrics
	if src == nil {
		return core.EmptyLyrics(), nil
	}
	out := core.EmptyLyrics()
	out.Plain = strings.TrimSpace(src.Text)
	out.Copyright = strings.TrimSpace(src.Copyright)
	out.Writers = splitWriters(src.Writers)
	for _, l := range src.SynchronizedLines {
		line, timecode := strings.TrimSpace(l.Line), strings.TrimSpace(l.LRCTimestamp)
		if line == "" && timecode == "" {
			continue
		}
		out.SyncedLines = append(out.SyncedLines, core.SyncedLine{Timecode: timecode, Line: line, Milliseconds: l.Milliseconds, Duration: l.Duration})
	}
	return out, nil
}

func splitWriters(s string) []string {
	out := []string{}
	for _, w := range strings.Split(s, ",") {
		if w = strings.TrimSpace(w); w != "" {
			out = append(out, w)
		}
	}
	return out
}
