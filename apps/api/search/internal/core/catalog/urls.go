package catalog

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
)

type URLKind int

const (
	URLNotKept URLKind = iota
	URLYouTubeChannel
	URLAppleArtist
	URLGeniusArtist
	URLWikidataItem
)

func KindOfURL(url string) URLKind {
	return URLNotKept
}

func ChannelURLs(channel core.ProviderExternalID) []string {
	return nil
}

type Links struct {
	Apple    store.AppleArtistID
	Genius   store.GeniusPage
	Wikidata store.WikidataID
}

func LinksOf(urls []string) Links {
	return Links{}
}
