package core

import "altune/api/shared/music"

type RecordingProvider string

type ProviderRef struct {
	Provider   RecordingProvider
	ExternalID ExternalID
	URL        string
}

type ResolvedRecording struct {
	ISRC             ISRC
	MBID             MBID
	Duration         music.TrackLength
	Sources          []ProviderRef
	MBIDs            []MBID
	ReferenceDoubted bool
}

func (r ResolvedRecording) IsZero() bool {
	return r.ISRC == "" && r.MBID == "" && !r.Duration.Known() && len(r.Sources) == 0
}

func (r ResolvedRecording) PinnedTo(pin MBID) ResolvedRecording {
	if pin == "" || r.MBID != "" {
		return r
	}
	r.MBID = pin
	return r
}

func (r ResolvedRecording) SourceFor(provider RecordingProvider) (ProviderRef, bool) {
	for _, s := range r.Sources {
		if s.Provider == provider {
			return s, true
		}
	}
	return ProviderRef{}, false
}
