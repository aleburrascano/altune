package domain

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Provider string

const (
	ProviderUnknown         Provider = "unknown"
	ProviderDeezer          Provider = "deezer"
	ProviderMusicBrainz     Provider = "musicbrainz"
	ProviderSoundCloud      Provider = "soundcloud"
	ProviderITunes          Provider = "itunes"
	ProviderTheAudioDB      Provider = "theaudiodb"
	ProviderDiscogs         Provider = "discogs"
	ProviderYouTube         Provider = "youtube"
	ProviderAppleMusic      Provider = "applemusic"
	ProviderSpotify         Provider = "spotify"
	ProviderWikidata        Provider = "wikidata"
	ProviderCoverArtArchive Provider = "coverartarchive"
	ProviderFanart          Provider = "fanart"
	ProviderGenius          Provider = "genius"
	ProviderYTMusic         Provider = "ytmusic"
)

const CanonicalContentProvider = ProviderDeezer

func IsCanonicalContentProvider(p Provider) bool {
	return p == CanonicalContentProvider
}

func (p Provider) String() string { return string(p) }

var searchProviders = map[Provider]struct{}{
	ProviderDeezer: {}, ProviderMusicBrainz: {}, ProviderSoundCloud: {}, ProviderITunes: {}, ProviderTheAudioDB: {},
	ProviderDiscogs: {}, ProviderYouTube: {}, ProviderAppleMusic: {}, ProviderSpotify: {},
}

var otherProviders = map[Provider]struct{}{
	ProviderWikidata: {}, ProviderCoverArtArchive: {}, ProviderFanart: {}, ProviderGenius: {}, ProviderYTMusic: {},
}

func SearchProviders() []Provider {
	return slices.Sorted(maps.Keys(searchProviders))
}

func (p Provider) Searchable() bool {
	_, ok := searchProviders[p]
	return ok
}

func (p Provider) known() bool {
	_, other := otherProviders[p]
	return p.Searchable() || other
}

func ParseProvider(s string) (Provider, error) {
	p := Provider(s)
	if !p.known() {
		return "", fmt.Errorf("unknown provider: %s", s)
	}
	return p, nil
}

func ParseSearchProvider(s string) (Provider, error) {
	p, err := ParseProvider(s)
	if err != nil {
		return "", err
	}
	if !p.Searchable() {
		return "", fmt.Errorf("unknown provider: %s", s)
	}
	return p, nil
}

func (p *Provider) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return fmt.Errorf("decode provider: %w", err)
	}
	switch {
	case text == "":
		*p = ""
	case Provider(text).known():
		*p = Provider(text)
	default:
		*p = ProviderUnknown
	}
	return nil
}
