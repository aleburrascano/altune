package core

import "altune/api/shared/music"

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

type FingerprintHit struct {
	ID         FingerprintID
	Score      float64
	Recordings []LinkedRecording
}

type RecordingMatch struct {
	FingerprintID FingerprintID
	MBIDs         []MBID
	Score         float64
	Results       []FingerprintHit
}

func (m RecordingMatch) Known() bool { return len(m.MBIDs) > 0 || m.FingerprintID != "" }
