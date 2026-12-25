package musicbrainz

import (
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/music"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrStoreClientRequired    = errors.New("musicbrainz store catalog: an HTTP client is required")
	ErrStoreUserAgentRequired = errors.New("musicbrainz store catalog: a user agent is required")
	errStoreNotFound          = errors.New("musicbrainz store catalog: not found")
)

const (
	storeSearchLimit = "25"
	yearDigits       = 4
)

type StoreCatalog struct {
	client    *http.Client
	userAgent string
}

func NewStoreCatalog(client *http.Client, userAgent string) (*StoreCatalog, error) {
	if client == nil {
		return nil, ErrStoreClientRequired
	}
	if strings.TrimSpace(userAgent) == "" {
		return nil, ErrStoreUserAgentRequired
	}
	return &StoreCatalog{client: client, userAgent: userAgent}, nil
}

type storeCredit struct {
	Name   string `json:"name"`
	Artist struct {
		ID   core.MusicBrainzID `json:"id"`
		Name string             `json:"name"`
	} `json:"artist"`
}

type storeCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type storeRating struct {
	Value *float64 `json:"value"`
	Votes int      `json:"votes-count"`
}

type storeURLAnswer struct {
	URLs []struct {
		Relations []struct {
			TargetType string `json:"target-type"`
			Artist     struct {
				ID core.MusicBrainzID `json:"id"`
			} `json:"artist"`
		} `json:"relations"`
	} `json:"urls"`
}

type storeRecording struct {
	ID        core.MusicBrainzID `json:"id"`
	Title     string             `json:"title"`
	Length    *int64             `json:"length"`
	FirstDate string             `json:"first-release-date"`
	ISRCs     []string           `json:"isrcs"`
	Rating    storeRating        `json:"rating"`
	Tags      []storeCount       `json:"tags"`
	Genres    []storeCount       `json:"genres"`
	Credits   []storeCredit      `json:"artist-credit"`
	Relations []struct {
		Type       string `json:"type"`
		TargetType string `json:"target-type"`
		Work       struct {
			ID        core.MusicBrainzID `json:"id"`
			Relations []struct {
				Type   string `json:"type"`
				Artist struct {
					ID   core.MusicBrainzID `json:"id"`
					Name string             `json:"name"`
				} `json:"artist"`
			} `json:"relations"`
		} `json:"work"`
	} `json:"relations"`
}

type storeGroup struct {
	ID             core.MusicBrainzID `json:"id"`
	Title          string             `json:"title"`
	PrimaryType    string             `json:"primary-type"`
	SecondaryTypes []string           `json:"secondary-types"`
	FirstDate      string             `json:"first-release-date"`
	Rating         storeRating        `json:"rating"`
	Tags           []storeCount       `json:"tags"`
	Genres         []storeCount       `json:"genres"`
	Credits        []storeCredit      `json:"artist-credit"`
}

type storeArea struct {
	Name string `json:"name"`
}

type storeArtist struct {
	ID        core.MusicBrainzID `json:"id"`
	Name      string             `json:"name"`
	Area      *storeArea         `json:"area"`
	Rating    storeRating        `json:"rating"`
	Tags      []storeCount       `json:"tags"`
	Genres    []storeCount       `json:"genres"`
	Relations []storeURLRelation `json:"relations"`
}

type storeURLRelation struct {
	URL *struct {
		Resource string `json:"resource"`
	} `json:"url"`
}

var appleArtistHosts = []string{"music.apple.com", "itunes.apple.com"}

const (
	geniusHost    = "genius.com"
	geniusArtists = "artists"
	wikidataHost  = "www.wikidata.org"
	wikidataWiki  = "wiki"
)

func appleArtistOf(relations []storeURLRelation) store.AppleArtistID {
	return soleLinkOf(relations, appleArtistIn)
}

func geniusPageOf(relations []storeURLRelation) store.GeniusPage {
	return soleLinkOf(relations, func(resource string) store.GeniusPage {
		page := store.GeniusPage(pathAfter(resource, geniusHost, geniusArtists))
		if !page.Valid() {
			return ""
		}
		return page
	})
}

func wikidataOf(relations []storeURLRelation) store.WikidataID {
	return soleLinkOf(relations, func(resource string) store.WikidataID {
		item := store.WikidataID(pathAfter(resource, wikidataHost, wikidataWiki))
		if !item.Valid() {
			return ""
		}
		return item
	})
}

func pathAfter(resource, host, first string) string {
	u, err := url.Parse(resource)
	if err != nil || u.Hostname() != host {
		return ""
	}
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segments) != 2 || segments[0] != first {
		return ""
	}
	return segments[1]
}

func soleLinkOf[T ~string](relations []storeURLRelation, in func(string) T) T {
	var found T
	for _, rel := range relations {
		if rel.URL == nil {
			continue
		}
		id := in(rel.URL.Resource)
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

func appleArtistIn(resource string) store.AppleArtistID {
	u, err := url.Parse(resource)
	if err != nil || !slices.Contains(appleArtistHosts, u.Hostname()) {
		return ""
	}
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if !slices.Contains(segments, "artist") {
		return ""
	}
	id := store.AppleArtistID(strings.TrimPrefix(segments[len(segments)-1], "id"))
	if !id.Valid() {
		return ""
	}
	return id
}

type storeRelease struct {
	Date      string `json:"date"`
	Barcode   string `json:"barcode"`
	LabelInfo []struct {
		Label *struct {
			Name string `json:"name"`
		} `json:"label"`
	} `json:"label-info"`
}

func (c *StoreCatalog) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	query := url.Values{
		"resource": {"https://www.youtube.com/channel/" + string(channel), "https://music.youtube.com/channel/" + string(channel)},
		"inc":      {"artist-rels"},
	}
	var answer storeURLAnswer
	err := c.get(ctx, "/url", query, &answer)
	if errors.Is(err, errStoreNotFound) {
		return store.NoChannel, nil
	}
	if err != nil {
		return store.NoChannel, err
	}
	var artists []core.MusicBrainzID
	for _, found := range answer.URLs {
		for _, rel := range found.Relations {
			if rel.TargetType == "artist" && rel.Artist.ID != "" && !slices.Contains(artists, rel.Artist.ID) {
				artists = append(artists, rel.Artist.ID)
			}
		}
	}
	if len(artists) != 1 {
		return store.NoChannel, nil
	}
	return store.ChannelOf(artists[0]), nil
}

func (c *StoreCatalog) Candidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	switch wanted.Key.Kind {
	case find.KindTrack:
		return c.recordingCandidates(ctx, wanted)
	case find.KindAlbum:
		return c.groupCandidates(ctx, wanted)
	case find.KindArtist:
		return c.artistCandidates(ctx, wanted)
	}
	return nil, nil
}

func (c *StoreCatalog) RecordingCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	return nil, nil
}

func phrase(field, text string) string {
	if text == "" {
		return ""
	}
	return field + `:"` + strings.ReplaceAll(strings.ReplaceAll(text, `\`, `\\`), `"`, `\"`) + `"`
}

func searchOf(fields ...string) url.Values {
	terms := slices.DeleteFunc(slices.Clone(fields), func(term string) bool { return term == "" })
	return url.Values{"query": {strings.Join(terms, " AND ")}, "limit": {storeSearchLimit}}
}

func (c *StoreCatalog) recordingCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	var answer struct {
		Recordings []storeRecording `json:"recordings"`
	}
	if err := c.get(ctx, "/recording", searchOf(phrase("recording", wanted.Title), phrase("artist", wanted.Artist)), &answer); err != nil {
		return nil, err
	}
	out := make([]store.Candidate, 0, len(answer.Recordings))
	for _, r := range answer.Recordings {
		out = append(out, store.Candidate{MusicBrainz: r.ID, Title: r.Title, Artist: leadName(r.Credits), Length: lengthOf(r.Length)})
	}
	return out, nil
}

func (c *StoreCatalog) groupCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	var answer struct {
		Groups []storeGroup `json:"release-groups"`
	}
	if err := c.get(ctx, "/release-group", searchOf(phrase("releasegroup", wanted.Title), phrase("artist", wanted.Artist)), &answer); err != nil {
		return nil, err
	}
	out := make([]store.Candidate, 0, len(answer.Groups))
	for _, g := range answer.Groups {
		out = append(out, store.Candidate{MusicBrainz: g.ID, Title: g.Title, Artist: leadName(g.Credits), Release: releaseTypeOf(g.PrimaryType, g.SecondaryTypes)})
	}
	return out, nil
}

func (c *StoreCatalog) artistCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	var answer struct {
		Artists []storeArtist `json:"artists"`
	}
	if err := c.get(ctx, "/artist", searchOf(phrase("artist", wanted.Title)), &answer); err != nil {
		return nil, err
	}
	out := make([]store.Candidate, 0, len(answer.Artists))
	for _, a := range answer.Artists {
		out = append(out, store.Candidate{MusicBrainz: a.ID, Title: a.Name})
	}
	return out, nil
}

func (c *StoreCatalog) Artist(ctx context.Context, id core.MusicBrainzID) (store.Artist, error) {
	var a storeArtist
	if err := c.get(ctx, "/artist/"+url.PathEscape(string(id)), url.Values{"inc": {"tags genres ratings url-rels"}}, &a); err != nil {
		return store.Artist{}, err
	}
	artist := store.Artist{
		MusicBrainz: id, Name: a.Name, Rating: ratingOf(a.Rating), Tags: tagsOf(a.Tags, a.Genres), Apple: appleArtistOf(a.Relations),
		Genius: geniusPageOf(a.Relations), Wikidata: wikidataOf(a.Relations),
	}
	if a.Area != nil {
		artist.Area = a.Area.Name
	}
	return artist, nil
}

func (c *StoreCatalog) ReleaseGroup(ctx context.Context, id core.MusicBrainzID) (store.ReleaseGroup, error) {
	var g storeGroup
	if err := c.get(ctx, "/release-group/"+url.PathEscape(string(id)), url.Values{"inc": {"artist-credits tags genres ratings"}}, &g); err != nil {
		return store.ReleaseGroup{}, err
	}
	return store.ReleaseGroup{
		MusicBrainz: id, Title: g.Title, Release: releaseTypeOf(g.PrimaryType, g.SecondaryTypes), Live: liveOf(g.SecondaryTypes), Year: yearOf(g.FirstDate),
		Rating: ratingOf(g.Rating), Tags: tagsOf(g.Tags, g.Genres), Credits: creditsOf(g.Credits),
	}, nil
}

func (c *StoreCatalog) Releases(ctx context.Context, releaseGroup core.MusicBrainzID) ([]store.Release, error) {
	var answer struct {
		Releases []storeRelease `json:"releases"`
	}
	query := url.Values{"release-group": {string(releaseGroup)}, "inc": {"labels"}, "limit": {"100"}}
	if err := c.get(ctx, "/release", query, &answer); err != nil {
		return nil, err
	}
	out := make([]store.Release, 0, len(answer.Releases))
	for _, r := range answer.Releases {
		release := store.Release{Year: yearOf(r.Date), Barcode: store.Barcode(strings.TrimSpace(r.Barcode))}
		for _, info := range r.LabelInfo {
			if info.Label != nil && info.Label.Name != "" {
				release.Label = info.Label.Name
				break
			}
		}
		out = append(out, release)
	}
	return out, nil
}

func (c *StoreCatalog) Recording(ctx context.Context, id core.MusicBrainzID) (store.Recording, error) {
	var r storeRecording
	inc := url.Values{"inc": {"isrcs artist-credits tags genres ratings work-rels work-level-rels artist-rels"}}
	if err := c.get(ctx, "/recording/"+url.PathEscape(string(id)), inc, &r); err != nil {
		return store.Recording{}, err
	}
	recording := store.Recording{
		MusicBrainz: id, Title: r.Title, Length: lengthOf(r.Length), Year: yearOf(r.FirstDate), ISRCs: slices.Clone(r.ISRCs),
		Rating: ratingOf(r.Rating), Tags: tagsOf(r.Tags, r.Genres), Credits: creditsOf(r.Credits),
	}
	for _, rel := range r.Relations {
		if rel.TargetType != "work" || rel.Work.ID == "" {
			continue
		}
		for _, wr := range rel.Work.Relations {
			if wr.Type == "composer" && wr.Artist.ID != "" {
				recording.Composers = append(recording.Composers, store.Composer{Work: rel.Work.ID, Artist: wr.Artist.ID, Name: wr.Artist.Name})
			}
		}
	}
	return recording, nil
}

func (c *StoreCatalog) get(ctx context.Context, path string, query url.Values, out any) error {
	query.Set("fmt", "json")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, musicbrainzAPIBaseURL+path+"?"+query.Encode(), http.NoBody)
	if err != nil {
		return fmt.Errorf("musicbrainz %s: %w", path, err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	answer, err := providers.FillCall(c.client, req)
	if err != nil {
		return fmt.Errorf("musicbrainz %s: %w", path, err)
	}
	if answer.Status == http.StatusNotFound {
		return errStoreNotFound
	}
	if err := json.Unmarshal(answer.Body, out); err != nil {
		return fmt.Errorf("decode musicbrainz %s: %w", path, err)
	}
	return nil
}

func leadName(credits []storeCredit) string {
	if len(credits) == 0 {
		return ""
	}
	if credits[0].Name != "" {
		return credits[0].Name
	}
	return credits[0].Artist.Name
}

func creditsOf(credits []storeCredit) []store.Credit {
	out := make([]store.Credit, 0, len(credits))
	for _, credit := range credits {
		if credit.Artist.ID == "" {
			continue
		}
		name := credit.Name
		if name == "" {
			name = credit.Artist.Name
		}
		out = append(out, store.Credit{Artist: credit.Artist.ID, Name: name})
	}
	return out
}

func lengthOf(millis *int64) music.TrackLength {
	if millis == nil || *millis <= 0 {
		return music.TrackLength{}
	}
	return music.TrackLengthFromMillis(*millis)
}

func yearOf(date string) int {
	if len(date) < yearDigits {
		return 0
	}
	year, err := strconv.Atoi(date[:yearDigits])
	if err != nil || year <= 0 {
		return 0
	}
	return year
}

func ratingOf(r storeRating) store.Rating {
	if r.Value == nil {
		return store.Rating{}
	}
	return store.Rating{Value: *r.Value, Votes: r.Votes, Known: true}
}

func tagsOf(tags, genres []storeCount) []store.Tag {
	out := make([]store.Tag, 0, len(tags)+len(genres))
	at := map[string]int{}
	for _, t := range tags {
		if t.Name == "" {
			continue
		}
		if _, seen := at[t.Name]; !seen {
			at[t.Name] = len(out)
			out = append(out, store.Tag{Name: t.Name, Votes: max(t.Count, 0)})
		}
	}
	for _, g := range genres {
		if g.Name == "" {
			continue
		}
		if i, seen := at[g.Name]; seen {
			out[i].Genre = true
			continue
		}
		at[g.Name] = len(out)
		out = append(out, store.Tag{Name: g.Name, Votes: max(g.Count, 0), Genre: true})
	}
	return out
}

func liveOf(secondary []string) bool {
	return slices.ContainsFunc(secondary, func(s string) bool { return strings.EqualFold(s, "live") })
}

func releaseTypeOf(primary string, secondary []string) core.RecordType {
	if slices.ContainsFunc(secondary, func(s string) bool { return strings.EqualFold(s, "compilation") }) {
		return core.RecordTypeCompilation
	}
	switch strings.ToLower(strings.TrimSpace(primary)) {
	case "album":
		return core.RecordTypeAlbum
	case "ep":
		return core.RecordTypeEP
	case "single":
		return core.RecordTypeSingle
	default:
		return core.RecordTypeUnknown
	}
}
