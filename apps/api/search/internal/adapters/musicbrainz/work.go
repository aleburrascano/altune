package musicbrainz

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"strings"
)

const (
	maxWorksPerRecording = 5
	performanceRelation  = "performance"
	liveAttribute        = "live"
)

type mbRecordingWorkRels struct {
	Relations []struct {
		Type string `json:"type"`
		Work *struct {
			ID string `json:"id"`
		} `json:"work"`
	} `json:"relations"`
}

type mbWorkRecordingRels struct {
	Relations []struct {
		TargetType string       `json:"target-type"`
		Attributes []string     `json:"attributes"`
		Recording  *mbRecording `json:"recording"`
	} `json:"relations"`
}

type mbRecordingDetailResponse struct {
	mbRecording
	FirstReleaseDate string `json:"first-release-date"`
	Releases         []struct {
		Title  string `json:"title"`
		Date   string `json:"date"`
		Status string `json:"status"`
	} `json:"releases"`
}

func appendUnseen(out []ports.MusicBrainzWorkRecording, seen map[string]bool, found []ports.MusicBrainzWorkRecording) []ports.MusicBrainzWorkRecording {
	for _, r := range found {
		if seen[r.MBID] {
			continue
		}
		seen[r.MBID] = true
		out = append(out, r)
	}
	return out
}

func workRecording(rec *mbRecording, live bool) ports.MusicBrainzWorkRecording {
	return ports.MusicBrainzWorkRecording{
		MBID:           strings.ToLower(rec.ID),
		Title:          rec.Title,
		Disambiguation: strings.TrimSpace(rec.Disambiguation),
		ArtistIDs:      artistIDs(rec.ArtistCredit),
		Duration:       music.TrackLengthFromMillis(int64(rec.LengthMs)),
		Live:           live,
	}
}

func recordingDetail(rec mbRecordingDetailResponse) ports.MusicBrainzRecordingDetail {
	detail := ports.MusicBrainzRecordingDetail{
		MBID:             rec.ID,
		Title:            rec.Title,
		ArtistIDs:        artistIDs(rec.ArtistCredit),
		ISRCs:            rec.ISRCs,
		Duration:         music.TrackLengthFromMillis(int64(rec.LengthMs)),
		FirstReleaseDate: rec.FirstReleaseDate,
	}
	for _, r := range rec.Releases {
		detail.Releases = append(detail.Releases, ports.MusicBrainzRelease{Title: r.Title, Date: r.Date, Status: r.Status})
	}
	return detail
}

func artistIDs(credits []mbArtistRef) []string {
	var ids []string
	for _, c := range credits {
		if c.Artist != nil && c.Artist.ID != "" {
			ids = append(ids, c.Artist.ID)
		}
	}
	return ids
}
