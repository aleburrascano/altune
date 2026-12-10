package musicbrainz

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"encoding/json"
	"fmt"
)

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
