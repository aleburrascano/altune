package qualitycheck

import (
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/domain"
	"altune/api/shared/music"
	"errors"
)

type Candidate struct {
	Title           string           `json:"title"`
	URL             string           `json:"url"`
	Channel         string           `json:"channel,omitempty"`
	Categories      []string         `json:"categories,omitempty"`
	Duration        float64          `json:"duration,omitempty"`
	ViewCount       int64            `json:"view_count,omitempty"`
	ActualDuration  float64          `json:"actual_duration,omitempty"`
	Undecodable     bool             `json:"undecodable,omitempty"`
	DownloadFails   bool             `json:"download_fails,omitempty"`
	RecordingMBIDs  []domain.MBID    `json:"recording_mbids,omitempty"`
	AcoustID        domain.AcoustID  `json:"acoustid,omitempty"`
	AcoustIDResults []AcoustIDResult `json:"acoustid_results,omitempty"`
	Resolved        bool             `json:"resolved,omitempty"`
	Kind            string           `json:"kind,omitempty"`
	Artists         []string         `json:"artists,omitempty"`
	Album           string           `json:"album,omitempty"`
	Explicit        bool             `json:"explicit,omitempty"`
	Unplayable      string           `json:"unplayable,omitempty"`
	Correct         bool             `json:"correct,omitempty"`
	Query           string           `json:"query,omitempty"`
	DownloadSeconds float64          `json:"download_seconds,omitempty"`
	Observed        *Observed        `json:"observed,omitempty"`
}

func (c Candidate) setsEmittedFieldsBesidesURL() bool {
	c.URL = ""
	return c.setsEmittedFields()
}

func (c Candidate) setsEmittedFields() bool {
	return c.Title != "" || c.URL != "" || c.Channel != "" || len(c.Categories) > 0 ||
		c.Duration != 0 || c.ViewCount != 0 || c.Resolved || c.Kind != "" ||
		len(c.Artists) > 0 || c.Album != "" || c.Explicit
}

func (c Candidate) builtByItsAdapter() (Candidate, error) {
	if c.Observed == nil {
		return c, nil
	}
	if c.setsEmittedFields() {
		return Candidate{}, errors.New("an observed candidate takes its title, url, channel, duration and kind from the adapter; set none of them beside it")
	}
	emitted, err := c.Observed.emit()
	if err != nil {
		return Candidate{}, err
	}
	c.Title, c.URL, c.Channel, c.Categories = emitted.Title, emitted.URL, emitted.Channel, emitted.Categories
	c.Duration, c.ViewCount, c.Resolved, c.Kind = emitted.Duration.Seconds(), emitted.ViewCount, emitted.IsResolved(), string(emitted.Kind)
	c.Artists, c.Album, c.Explicit = emitted.Artists, emitted.Album, emitted.Explicit
	return c, nil
}

func (c Candidate) audioCandidate() domain.AudioCandidate {
	return domain.AudioCandidate{
		Title:       c.Title,
		Duration:    music.KnownTrackLength(c.Duration),
		URL:         c.URL,
		Channel:     c.Channel,
		Categories:  c.Categories,
		ViewCount:   c.ViewCount,
		Kind:        domain.CandidateKind(c.Kind),
		ObservedOMV: domain.CandidateKind(c.Kind) == domain.KindPinnedVideo,
		Artists:     c.Artists,
		Album:       c.Album,
		Explicit:    c.Explicit,
		Unplayable:  c.Unplayable,
	}
}

func (c Candidate) portResults() []domain.AcoustIDResult {
	results := make([]domain.AcoustIDResult, 0, len(c.AcoustIDResults))
	for _, r := range c.AcoustIDResults {
		recordings := make([]domain.LinkedRecording, 0, len(r.Recordings))
		for _, rec := range r.Recordings {
			recordings = append(recordings, domain.LinkedRecording{
				MBID: rec.MBID, Title: rec.Title, Artists: rec.Artists, Duration: music.KnownTrackLength(rec.Duration),
				ReleaseGroups: portReleaseGroups(rec.ReleaseGroups),
			})
		}
		results = append(results, domain.AcoustIDResult{ID: r.ID, Score: r.Score, Recordings: recordings})
	}
	return results
}

func (c Candidate) downloadSeconds() float64 {
	if c.DownloadSeconds > 0 {
		return c.DownloadSeconds
	}
	return defaultDownloadSeconds
}

func (c Candidate) probedDuration() float64 {
	if c.ActualDuration > 0 {
		return c.ActualDuration
	}
	return c.Duration
}

func (c Candidate) chromaprintResults(trackArtist string) []domain.AcoustIDResult {
	if len(c.AcoustIDResults) > 0 {
		return c.portResults()
	}
	recordings := make([]domain.LinkedRecording, 0, len(c.RecordingMBIDs))
	for _, mbid := range c.RecordingMBIDs {
		recordings = append(recordings, domain.LinkedRecording{MBID: mbid, Title: c.Title, Artists: []string{trackArtist}, Duration: music.KnownTrackLength(c.Duration)})
	}
	return []domain.AcoustIDResult{{ID: c.AcoustID, Score: 1, Recordings: recordings}}
}

func (c Candidate) watch(videoID string) ytmsearch.Watch {
	if c.Observed != nil && c.Observed.Watch != nil {
		return c.Observed.Watch.watch()
	}
	return ytmsearch.Watch{VideoID: videoID, Title: c.Title, Artists: c.Artists, Explicit: c.Explicit, Type: watchTypeOf(domain.CandidateKind(c.Kind))}
}
