package musicbrainz

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"strings"
)

func mbStructuredQuery(artist, track string, kind core.ResultKind) string {
	switch kind {
	case core.ResultKindTrack:
		return "artist:" + providers.DslQuote(providers.MbLuceneEscape(artist)) + " AND recording:" + providers.DslQuote(providers.MbLuceneEscape(track))
	case core.ResultKindAlbum:
		return "artist:" + providers.DslQuote(providers.MbLuceneEscape(artist)) + " AND release:" + providers.DslQuote(providers.MbLuceneEscape(track))
	case core.ResultKindArtist:
		return providers.MbLuceneEscape(artist)
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return providers.MbLuceneEscape(artist) + " " + providers.MbLuceneEscape(track)
	}
	return providers.MbLuceneEscape(artist) + " " + providers.MbLuceneEscape(track)
}

func mbEntity(kind core.ResultKind) string {
	switch kind {
	case core.ResultKindTrack:
		return "recording"
	case core.ResultKindAlbum:
		return "release-group"
	case core.ResultKindArtist:
		return "artist"
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return "recording"
	}
	return "recording"
}

func mapMBRecording(rec mbRecording) core.SearchResult {
	var subtitle string
	if len(rec.ArtistCredit) > 0 {
		subtitle = rec.ArtistCredit[0].Name
	}

	extras := core.Extras{FeaturedArtists: extractMBFeatured(rec.ArtistCredit)}

	r := core.NewProviderResult(core.ResultKindTrack, recordingTitle(rec), subtitle, "",
		core.ProviderLink{Provider: core.ProviderMusicBrainz, ExternalID: core.ProviderExternalID(rec.ID), URL: "https://musicbrainz.org/recording/" + rec.ID},
		extras)
	r.RecordingMBID = core.MusicBrainzID(rec.ID)
	if len(rec.ISRCs) > 0 {
		r.ISRC = rec.ISRCs[0]
	}
	if rec.LengthMs > 0 {
		r.Duration = music.TrackLengthFromMillis(int64(rec.LengthMs))
	}
	return r
}

func recordingTitle(rec mbRecording) string {
	if note := strings.TrimSpace(rec.Disambiguation); note != "" {
		return rec.Title + " (" + note + ")"
	}
	return rec.Title
}

func mapMBArtist(art mbArtistItem) core.SearchResult {
	extras := core.Extras{Disambiguation: art.Disambiguation, ArtistType: art.Type}
	if art.Area != nil {
		extras.Area = art.Area.Name
	}
	names := make([]string, 0, len(art.Tags))
	for _, tag := range art.Tags {
		if tag.Name != "" {
			names = append(names, tag.Name)
		}
	}
	if len(names) > 0 {
		extras.MBTags = strings.Join(names, ", ")
	}

	r := core.NewProviderResult(core.ResultKindArtist, art.Name, "", "",
		core.ProviderLink{Provider: core.ProviderMusicBrainz, ExternalID: core.ProviderExternalID(art.ID), URL: "https://musicbrainz.org/artist/" + art.ID},
		extras)
	r.ArtistMBID = core.MusicBrainzID(art.ID)
	return r
}

func mapMBReleaseGroup(rg mbReleaseGroup) core.SearchResult {
	var subtitle string
	if len(rg.ArtistCredit) > 0 {
		subtitle = rg.ArtistCredit[0].Name
	}

	var extras core.Extras
	if len(rg.SecondaryTypes) > 0 {
		extras.SecondaryTypes = strings.ToLower(strings.Join(rg.SecondaryTypes, ", "))
	}

	r := core.NewProviderResult(core.ResultKindAlbum, rg.Title, subtitle, "",
		core.ProviderLink{Provider: core.ProviderMusicBrainz, ExternalID: core.ProviderExternalID(rg.ID), URL: "https://musicbrainz.org/release-group/" + rg.ID},
		extras)
	r.ReleaseGroupMBID = core.MusicBrainzID(rg.ID)
	r.RecordType = core.RecordType(strings.ToLower(strings.TrimSpace(rg.PrimaryType)))
	r.ReleaseDate = rg.FirstReleaseDate
	return r
}

type mbRecordingResponse struct {
	Recordings []mbRecording `json:"recordings"`
}

type mbRecording struct {
	ID             string        `json:"id"`
	Title          string        `json:"title"`
	Disambiguation string        `json:"disambiguation"`
	LengthMs       int           `json:"length"`
	ISRCs          []string      `json:"isrcs"`
	ArtistCredit   []mbArtistRef `json:"artist-credit"`
}

type mbArtistRef struct {
	Name       string        `json:"name"`
	JoinPhrase string        `json:"joinphrase"`
	Artist     *mbArtistLink `json:"artist,omitempty"`
}

type mbArtistLink struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type mbArtistResponse struct {
	Artists []mbArtistItem `json:"artists"`
}

type mbArtistItem struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Disambiguation string     `json:"disambiguation"`
	Type           string     `json:"type"`
	Area           *mbArea    `json:"area"`
	Tags           []mbTag    `json:"tags"`
	LifeSpan       mbLifeSpan `json:"life-span"`
}

type mbArea struct {
	Name string `json:"name"`
}

type mbTag struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type mbLifeSpan struct {
	BeginDate string `json:"begin"`
}

type mbReleaseGroupResponse struct {
	ReleaseGroups     []mbReleaseGroup `json:"release-groups"`
	ReleaseGroupCount int              `json:"release-group-count"`
}

type mbReleaseGroup struct {
	ID               string        `json:"id"`
	Title            string        `json:"title"`
	PrimaryType      string        `json:"primary-type"`
	SecondaryTypes   []string      `json:"secondary-types"`
	FirstReleaseDate string        `json:"first-release-date"`
	ArtistCredit     []mbArtistRef `json:"artist-credit"`
}
