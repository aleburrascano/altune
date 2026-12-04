package handler

import "altune/go-api/internal/search/internal/domain"

type WireProviderNumber int

const (
	wireDeezer       WireProviderNumber = 1
	wireMusicBrainz  WireProviderNumber = 2
	wireSoundCloud   WireProviderNumber = 3
	wireITunes       WireProviderNumber = 5
	wireTheAudioDB   WireProviderNumber = 6
	wireDiscogs      WireProviderNumber = 7
	wireYouTube      WireProviderNumber = 8
	wireAppleMusic   WireProviderNumber = 10
	wireSpotify      WireProviderNumber = 11
	wireNoProviderID WireProviderNumber = 0
)

var wireProviderNumbers = map[domain.Provider]WireProviderNumber{
	domain.ProviderDeezer:      wireDeezer,
	domain.ProviderMusicBrainz: wireMusicBrainz,
	domain.ProviderSoundCloud:  wireSoundCloud,
	domain.ProviderITunes:      wireITunes,
	domain.ProviderTheAudioDB:  wireTheAudioDB,
	domain.ProviderDiscogs:     wireDiscogs,
	domain.ProviderYouTube:     wireYouTube,
	domain.ProviderAppleMusic:  wireAppleMusic,
	domain.ProviderSpotify:     wireSpotify,
}

func wireProviderNumber(p domain.Provider) WireProviderNumber {
	if n, ok := wireProviderNumbers[p]; ok {
		return n
	}
	return wireNoProviderID
}
