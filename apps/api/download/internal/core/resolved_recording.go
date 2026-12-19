package core

import "altune/api/shared/music"

type RecordingProvider string

const ProviderDeezer RecordingProvider = "deezer"

type ProviderRef struct {
	Provider   RecordingProvider
	ExternalID ExternalID
	URL        string
}

type ResolvedRecording struct {
	ISRC             string
	MBID             MBID
	Duration         music.TrackLength
	Sources          []ProviderRef
	MBIDs            []MBID
	ReferenceDoubted bool
}

func (r ResolvedRecording) IsZero() bool {
	return r.ISRC == "" && r.MBID == "" && !r.Duration.Known() && len(r.Sources) == 0
}

func (r ResolvedRecording) SourceFor(provider RecordingProvider) (ProviderRef, bool) {
	for _, s := range r.Sources {
		if s.Provider == provider {
			return s, true
		}
	}
	return ProviderRef{}, false
}
