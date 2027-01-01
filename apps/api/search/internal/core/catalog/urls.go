package catalog

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

type URLKind int

const (
	URLNotKept URLKind = iota
	URLYouTubeChannel
	URLAppleArtist
	URLGeniusArtist
	URLWikidataItem
)

var youTubeChannel = regexp.MustCompile(`^https?://(www\.|music\.)?youtube\.com/channel/UC[0-9A-Za-z_-]{22}/?$`)

var appleArtistHosts = []string{"music.apple.com", "itunes.apple.com"}

const (
	geniusHost    = "genius.com"
	geniusArtists = "artists"
	wikidataHost  = "www.wikidata.org"
	wikidataWiki  = "wiki"
	appleArtist   = "artist"
	appleIDPrefix = "id"
)

func KindOfURL(text string) URLKind {
	switch {
	case youTubeChannel.MatchString(text):
		return URLYouTubeChannel
	case appleArtistIn(text) != "":
		return URLAppleArtist
	case geniusPageIn(text) != "":
		return URLGeniusArtist
	case wikidataItemIn(text) != "":
		return URLWikidataItem
	}
	return URLNotKept
}

func ChannelURLs(channel core.ProviderExternalID) []string {
	return []string{"https://www.youtube.com/channel/" + string(channel), "https://music.youtube.com/channel/" + string(channel)}
}

type Links struct {
	Apple    store.AppleArtistID
	Genius   store.GeniusPage
	Wikidata store.WikidataID
}

func LinksOf(urls []string) Links {
	return Links{
		Apple:    soleLinkOf(urls, appleArtistIn),
		Genius:   soleLinkOf(urls, geniusPageIn),
		Wikidata: soleLinkOf(urls, wikidataItemIn),
	}
}

func soleLinkOf[T ~string](urls []string, in func(string) T) T {
	var found T
	for _, text := range urls {
		id := in(text)
		switch {
		case id == "" || id == found:
		case found != "":
			return ""
		default:
			found = id
		}
	}
	return found
}

func appleArtistIn(text string) store.AppleArtistID {
	u, err := url.Parse(text)
	if err != nil || !slices.Contains(appleArtistHosts, u.Hostname()) {
		return ""
	}
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if !slices.Contains(segments, appleArtist) {
		return ""
	}
	id := store.AppleArtistID(strings.TrimPrefix(segments[len(segments)-1], appleIDPrefix))
	if !id.Valid() {
		return ""
	}
	return id
}

func geniusPageIn(text string) store.GeniusPage {
	page := store.GeniusPage(pathAfter(text, geniusHost, geniusArtists))
	if !page.Valid() {
		return ""
	}
	return page
}

func wikidataItemIn(text string) store.WikidataID {
	item := store.WikidataID(pathAfter(text, wikidataHost, wikidataWiki))
	if !item.Valid() {
		return ""
	}
	return item
}

func pathAfter(text, host, first string) string {
	u, err := url.Parse(text)
	if err != nil || u.Hostname() != host {
		return ""
	}
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segments) != 2 || segments[0] != first {
		return ""
	}
	return segments[1]
}
