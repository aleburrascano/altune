package core

import "altune/api/shared/music"

const (
	UnplayableDRM     = "drm"
	UnplayablePreview = "preview"
)

type CandidateKind string

const (
	KindOfficialAudio CandidateKind = "art_track"
	KindPinnedVideo   CandidateKind = "pinned_video"
	KindUpload        CandidateKind = "upload"
	KindCatalogPin    CandidateKind = "catalog_pin"
)

type AudioCandidate struct {
	Title                 string
	Duration              music.TrackLength
	URL                   string
	SourceKey             string
	Channel               string
	Categories            []string
	ViewCount             int64
	Source                SourceName
	Explicit              bool
	Unplayable            string
	Artists               []string
	Album                 string
	Kind                  CandidateKind
	ObservedOfficialVideo bool
}

func (c AudioCandidate) IsResolved() bool {
	return c.Kind != "" && c.Kind != KindUpload
}

func (c AudioCandidate) HasSourceKey() bool {
	return c.SourceKey != ""
}
