package domain

import "altune/go-api/internal/shared/music"

type ReleaseGroup struct {
	MBID           MBID
	Title          string
	Type           string
	SecondaryTypes []string
}

type LinkedRecording struct {
	MBID          MBID
	Title         string
	Artists       []string
	Duration      music.TrackLength
	ReleaseGroups []ReleaseGroup
}

type AcoustIDResult struct {
	ID         AcoustID
	Score      float64
	Recordings []LinkedRecording
}

type RecordingMatch struct {
	AcoustID AcoustID
	MBIDs    []MBID
	Score    float64
	Results  []AcoustIDResult
}

func (m RecordingMatch) Known() bool { return len(m.MBIDs) > 0 || m.AcoustID != "" }
