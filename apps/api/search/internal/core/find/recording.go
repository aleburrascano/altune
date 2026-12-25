package find

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"strings"
)

const featuredRole = "featured"

func TracksOf(slate Slate, limit int) []Result {
	tracks := allTracks(slate)
	if len(tracks) > max(limit, 0) {
		tracks = tracks[:max(limit, 0)]
	}
	return tracks
}

func allTracks(slate Slate) []Result {
	var tracks []Result
	if slate.Top != nil && slate.Top.Kind == KindTrack {
		tracks = append(tracks, *slate.Top)
	}
	for _, section := range slate.Sections {
		if section.Kind == KindTrack {
			tracks = append(tracks, section.Results...)
		}
	}
	return tracks
}

func RecordingOf(result Result) music.RecordingIdentity {
	identity := music.RecordingIdentity{
		Title:           result.Title,
		Artist:          strings.Join(result.Artists, ", "),
		Album:           result.Album,
		Year:            result.Year,
		RecordType:      string(result.Release),
		RecordingMBID:   string(result.MusicBrainz),
		DurationSeconds: result.Length.Seconds(),
		Sources:         refsOf(result.Sources),
	}
	if len(result.Artists) > 0 {
		identity.ArtistMBID = string(creditedID(result.Credits, result.Artists[0]))
	}
	if len(result.ISRCs) > 0 {
		identity.ISRC = result.ISRCs[0]
	}
	if result.Explicit {
		explicit := true
		identity.Explicit = &explicit
	}
	return identity
}

func refsOf(links []core.ProviderLink) []music.ProviderRef {
	if len(links) == 0 {
		return nil
	}
	refs := make([]music.ProviderRef, len(links))
	for i, l := range links {
		refs[i] = music.ProviderRef{Provider: l.Provider.String(), ExternalID: string(l.ExternalID), URL: l.URL}
	}
	return refs
}

func creditedID(credits []Credit, name string) core.MusicBrainzID {
	for _, c := range credits {
		if SameArtist(c.Name, name) {
			return c.MusicBrainz
		}
	}
	return ""
}

func FeaturedOf(slate Slate, artist, title string) []core.FeaturedArtist {
	for _, track := range allTracks(slate) {
		if len(track.Artists) == 0 || !SameTitle(track.Title, title) || !SameArtist(track.Artists[0], artist) {
			continue
		}
		featured := []core.FeaturedArtist{}
		for _, name := range track.Artists[1:] {
			featured = append(featured, core.FeaturedArtist{Name: name, MBID: creditedID(track.Credits, name), Role: featuredRole})
		}
		return featured
	}
	return nil
}
