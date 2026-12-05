package service

import "altune/api/shared/music"

func (ac *AcquisitionContext) lengths() LengthPolicy {
	if ac.Identity.ReferenceDoubted {
		return DoubtedLengthPolicy(ac.Track.CatalogDuration)
	}
	return NewLengthPolicy(ac.Track.CatalogDuration, ac.Identity.Duration)
}

func (ac *AcquisitionContext) ExpectedLength() music.TrackLength {
	return ac.lengths().Expected()
}
