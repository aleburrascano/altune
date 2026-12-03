package musicbrainz

import (
	"altune/go-api/internal/platform/outbound"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/music"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func (a *MusicBrainzAdapter) RecordingsByISRC(ctx context.Context, isrc string) ([]ports.ISRCRecording, error) {
	isrc = strings.ToUpper(strings.TrimSpace(isrc))
	if isrc == "" {
		return nil, nil
	}
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/isrc/%s?fmt=json", url.PathEscape(isrc))
	status, rawBody, err := outbound.GetBytes(ctx, a.client, u,
		outbound.WithHeader("User-Agent", a.userAgent),
		outbound.WithHeader("Accept", "application/json"))
	if status == http.StatusNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("musicbrainz isrc status %d: %w", status, err)
	}

	return parseISRCRecordings(rawBody)
}

func parseISRCRecordings(rawBody []byte) ([]ports.ISRCRecording, error) {
	var body mbRecordingResponse
	if err := json.Unmarshal(rawBody, &body); err != nil {
		return nil, fmt.Errorf("decode musicbrainz isrc recordings: %w", err)
	}
	out := make([]ports.ISRCRecording, 0, len(body.Recordings))
	for _, rec := range body.Recordings {
		if rec.ID == "" {
			continue
		}
		out = append(out, ports.ISRCRecording{MBID: rec.ID, Duration: music.TrackLengthFromMillis(int64(rec.LengthMs))})
	}
	return out, nil
}
