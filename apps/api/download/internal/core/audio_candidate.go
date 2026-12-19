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

type ChannelFacts struct {
	OwnerKeys      []string
	IsGenerated    bool
	IsLabelNetwork bool
}

type AudioCandidate struct {
	Title                 string
	Duration              music.TrackLength
	URL                   string
	SourceKey             string
	Channel               string
	ChannelFacts          ChannelFacts
	Categories            []string
	ViewCount             int64
	Source                SourceName
	Explicit              bool
	Unplayable            string
	UnplayableDetail      string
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
