package musicbrainz

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"encoding/json"
	"fmt"
	"strings"
)

type mbRecordingResponse struct {
	Recordings []mbRecording `json:"recordings"`
}

type mbRecording struct {
	ID             string        `json:"id"`
	Title          string        `json:"title"`
	Disambiguation string        `json:"disambiguation"`
	LengthMs       int           `json:"length"`
	ISRCs          []string      `json:"isrcs"`
	ArtistCredit   []mbArtistRef `json:"artist-credit"`
}

type mbArtistRef struct {
	Name       string        `json:"name"`
	JoinPhrase string        `json:"joinphrase"`
	Artist     *mbArtistLink `json:"artist,omitempty"`
}

type mbArtistLink struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func parseRecordingFacts(rawBody []byte) (ports.MusicBrainzRecording, bool, error) {
	var rec mbRecording
	if err := json.Unmarshal(rawBody, &rec); err != nil {
		return ports.MusicBrainzRecording{}, false, fmt.Errorf("decode musicbrainz recording: %w", err)
	}
	if rec.ID == "" {
		return ports.MusicBrainzRecording{}, false, nil
	}
	facts := ports.MusicBrainzRecording{
		MBID:           rec.ID,
		Title:          rec.Title,
		Disambiguation: strings.TrimSpace(rec.Disambiguation),
		ISRCs:          rec.ISRCs,
		Duration:       music.TrackLengthFromMillis(int64(rec.LengthMs)),
	}
	for _, credit := range rec.ArtistCredit {
		facts.Artists = append(facts.Artists, credit.Name)
	}
	return facts, true, nil
}
