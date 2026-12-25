package ports

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"fmt"
	"time"
)

func IsUnverifiedArtworkMiss(url string, err error) bool {
	return url == "" && err != nil
}

type LiveCatalog interface {
	Search(ctx context.Context, query find.Query) (find.Answer, error)
}

type ArtistCatalog interface {
	ArtistPage(ctx context.Context, channel artist.Channel) (artist.Page, error)
}

type AlbumCatalog interface {
	AlbumPage(ctx context.Context, id album.ID) (album.Page, error)
}

type Catalog interface {
	ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error)
	Candidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error)
	Artist(ctx context.Context, id core.MusicBrainzID) (store.Artist, error)
	ReleaseGroup(ctx context.Context, id core.MusicBrainzID) (store.ReleaseGroup, error)
	Releases(ctx context.Context, releaseGroup core.MusicBrainzID) ([]store.Release, error)
	Recording(ctx context.Context, id core.MusicBrainzID) (store.Recording, error)
}

type LocalCatalog interface {
	ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error)
	ArtistsNamed(ctx context.Context, name string) ([]store.Candidate, error)
	AlbumCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error)
}

type RemoteCatalog interface {
	RecordingCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error)
	Recording(ctx context.Context, id core.MusicBrainzID) (store.Recording, error)
	Releases(ctx context.Context, releaseGroup core.MusicBrainzID) ([]store.Release, error)
}

type CatalogDump interface {
	Stream(ctx context.Context, visit func(table string, row catalog.Row) error) (catalog.Origin, error)
}

type CatalogFeed interface {
	Packet(ctx context.Context, n catalog.Sequence) (catalog.Packet, error)
}

type CatalogMirror interface {
	Load(ctx context.Context, fill func(put func(catalog.KeptRow) error) (catalog.Origin, error), now time.Time) error
	Apply(ctx context.Context, applied catalog.Applied, now time.Time) error
	State(ctx context.Context) (catalog.State, error)
}

type Listens interface {
	Counts(ctx context.Context, kind find.Kind, ids []core.MusicBrainzID) ([]store.ListenCount, error)
}

type Covers interface {
	Front(ctx context.Context, releaseGroup core.MusicBrainzID) (store.Cover, error)
}

type Credits interface {
	Copyright(ctx context.Context, barcode store.Barcode) (store.Copyright, error)
	ArtistSongs(ctx context.Context, apple store.AppleArtistID) ([]store.AppleSong, error)
}

type AlbumFinder interface {
	FindAlbums(ctx context.Context, query string) ([]artist.AlbumHit, error)
}

type FillLane interface {
	Enter(ctx context.Context) context.Context
}

type ArtistLinks interface {
	ArtistFacts(ctx context.Context, channel core.ProviderExternalID) (store.ArtistFacts, error)
}

type ReleasedTitles interface {
	Released(ctx context.Context, channel artist.Channel) (unreleased.Catalog, error)
}

type CreditedSongs interface {
	CreditedTitles(ctx context.Context, apple store.AppleArtistID) ([]string, error)
}

type GeniusPages interface {
	GeniusPageOf(ctx context.Context, item store.WikidataID) (store.GeniusPage, error)
}

type GeniusSongs interface {
	FindArtist(ctx context.Context, name string, page store.GeniusPage) (unreleased.GeniusArtistID, bool, error)
	ArtistSongs(ctx context.Context, artist unreleased.GeniusArtistID) ([]unreleased.GeniusSong, error)
	SongDetail(ctx context.Context, song core.GeniusID) (unreleased.Detail, error)
	Budget() unreleased.Budget
}

type FanSheets interface {
	SheetSongs(ctx context.Context, artistName string) (songs []unreleased.Song, complete bool, err error)
}

type GeniusDetails interface {
	Details(ctx context.Context, songs []core.GeniusID, now time.Time) (map[core.GeniusID]unreleased.Detail, error)
	SaveDetail(ctx context.Context, song core.GeniusID, detail unreleased.Detail, now time.Time) error
}

type UnreleasedBuilds interface {
	Want(ctx context.Context, channel artist.Channel, now time.Time) error
	Build(ctx context.Context, channel artist.Channel) (unreleased.Build, bool, error)
	Songs(ctx context.Context, channel artist.Channel) ([]unreleased.Song, error)
	Due(ctx context.Context, now time.Time) (artist.Channel, unreleased.Build, bool, error)
	SaveBuild(ctx context.Context, channel artist.Channel, build unreleased.Build, songs []unreleased.Song) error
	SaveTry(ctx context.Context, channel artist.Channel, build unreleased.Build) error
	Search(ctx context.Context, query string, limit int) ([]unreleased.Hit, error)
}

type OwnedSongs interface {
	Owned(ctx context.Context, listener ids.UserId) (map[string]album.Owned, bool)
}

type StoreQueue interface {
	Want(ctx context.Context, wanted []store.Wanted, now time.Time) (int, error)
	Due(ctx context.Context, now time.Time, limit int) ([]store.Queued, error)
	Postpone(ctx context.Context, key store.Key, at time.Time, tries int) error
	CheckedChannel(ctx context.Context, key store.Key) error
	Finish(ctx context.Context, key store.Key) error
}

type StoreFacts interface {
	Recall(ctx context.Context, keys []store.Key) (map[store.Key]store.Recalled, error)
	ArtistFacts(ctx context.Context, channel core.ProviderExternalID) (store.ArtistFacts, error)
	AlbumFacts(ctx context.Context, id core.ProviderExternalID) (store.AlbumFacts, error)
	Stored(ctx context.Context, key store.Key) (store.Stored, error)
	SaveLink(ctx context.Context, key store.Key, link store.Link, now time.Time) error
	SaveArtist(ctx context.Context, artist store.Artist, now time.Time) error
	SaveReleaseGroup(ctx context.Context, group store.ReleaseGroup, now time.Time) error
	SaveReleases(ctx context.Context, releaseGroup core.MusicBrainzID, releases store.Releases, now time.Time) error
	SaveRecording(ctx context.Context, recording store.Recording, now time.Time) error
	SaveListens(ctx context.Context, counts []store.ListenCount, now time.Time) error
	SaveCover(ctx context.Context, releaseGroup core.MusicBrainzID, cover store.Cover, now time.Time) error
	SaveCopyright(ctx context.Context, barcode store.Barcode, copyright store.Copyright, now time.Time) error
	Appearances(ctx context.Context, channel core.ProviderExternalID) (artist.Appearances, error)
	SaveAppearances(ctx context.Context, channel core.ProviderExternalID, candidates []store.AppearanceCandidate, now time.Time) error
	SaveAppearanceLink(ctx context.Context, channel core.ProviderExternalID, collection store.AppleCollectionID, link artist.AppearanceLink, now time.Time) error
}

type ArtworkLookup interface {
	Resolve(ctx context.Context, kind core.ResultKind, title, subtitle string, mbid string) (string, error)
	ArtworkSource() core.Provider
}

type TaggingArtworkLookup interface {
	ResolveTagged(ctx context.Context, kind core.ResultKind, title, subtitle, mbid string) (url string, source core.Provider, err error)
	ResolveWithIdentityTagged(ctx context.Context, kind core.ResultKind, title, subtitle string, id ArtworkIdentity) (url string, source core.Provider, err error)
}

type ArtworkIdentity struct {
	MBID        string
	ExternalIDs map[core.Provider]string
}

func (id ArtworkIdentity) ExternalID(key core.Provider) string {
	return id.ExternalIDs[key]
}

func (id ArtworkIdentity) HasLinks() bool {
	return id.MBID != "" || len(id.ExternalIDs) > 0
}

type IdentityArtworkLookup interface {
	ResolveByIdentity(ctx context.Context, kind core.ResultKind, id ArtworkIdentity) (string, error)
	ArtworkSource() core.Provider
}

type ArtworkConfidence int

const (
	ArtworkConfidenceNone ArtworkConfidence = iota
	ArtworkConfidenceName
	ArtworkConfidenceIdentity
)

type ArtworkCache interface {
	Get(ctx context.Context, kind core.ResultKind, title, subtitle, mbid string) (url string, source core.Provider, found bool, err error)
	Set(ctx context.Context, kind core.ResultKind, title, subtitle, mbid, url string, source core.Provider, confidence ArtworkConfidence) error
}

type ArtistIdentityResolver interface {
	ResolveArtistIdentity(ctx context.Context, artistName string) (*ArtistIdentity, error)
}

type ArtistIdentity struct {
	MBID           string
	Disambiguation string
	BirthYear      int
	Area           string
	ArtistType     string
}

type RelatedTrackMatch struct {
	Title      string
	Artist     string
	Album      string
	ArtworkURL *string
}

type DiscogsArtistInfo struct {
	ID      int
	Name    string
	Genre   string
	Country string
	Overlap int
}

type DiscogsRelease struct {
	Title string
	Year  int
	Type  string
}

type RelationshipQuerier interface {
	FindRelatedByAlbumArtist(ctx context.Context, userId ids.UserId, album, artist string, limit int) ([]RelatedTrackMatch, error)
}

type DiscographyCase struct {
	ArtistRef          string
	Releases           int
	SingleProvider     int
	SingleProviderNoID int
	ProviderCounts     map[string]int
	LastSeen           time.Time
}

type DiscographyGroupBy string

const (
	GroupByArtist            DiscographyGroupBy = "artist"
	GroupByProvider          DiscographyGroupBy = "provider"
	GroupByContaminationBand DiscographyGroupBy = "contamination_band"
)

func ParseDiscographyGroupBy(raw string) (DiscographyGroupBy, error) {
	switch groupBy := DiscographyGroupBy(raw); groupBy {
	case GroupByArtist, GroupByProvider, GroupByContaminationBand:
		return groupBy, nil
	default:
		return "", fmt.Errorf("%w: %q", core.ErrUnknownDiscographyGroupBy, raw)
	}
}

type DiscographySuspectRate struct {
	Rate       float64
	LastSample time.Time
}

type DiscographyQualityReader interface {
	DiscographyQuality(ctx context.Context, since time.Time, groupBy DiscographyGroupBy, limit int) ([]DiscographyCase, error)
	SuspectRate(ctx context.Context, since time.Time) (DiscographySuspectRate, error)
}

type DetailsProvider interface {
	ResolveMBID(ctx context.Context, kind core.ResultKind, title, subtitle string) (string, error)
	Lookup(ctx context.Context, kind core.ResultKind, mbid string) (core.MusicBrainzEnrichment, error)
}

type EnrichmentCache interface {
	Get(ctx context.Context, kind core.ResultKind, mbid string) (core.MusicBrainzEnrichment, bool, error)
	Set(ctx context.Context, kind core.ResultKind, mbid string, e core.MusicBrainzEnrichment) error
	GetNegative(ctx context.Context, kind core.ResultKind, nameKey string) (bool, error)
	SetNegative(ctx context.Context, kind core.ResultKind, nameKey string) error
}

type NameKeyedCache[T any] interface {
	Get(ctx context.Context, nameKey string) (T, bool, error)
	Set(ctx context.Context, nameKey string, v T) error
	GetNegative(ctx context.Context, nameKey string) (bool, error)
	SetNegative(ctx context.Context, nameKey string) error
}

type DeezerEnricher interface {
	ResolveID(ctx context.Context, kind core.ResultKind, artist, title string) (string, error)
	Lookup(ctx context.Context, kind core.ResultKind, id string) (core.DeezerEnrichment, error)
}

type DeezerEnrichmentCache = NameKeyedCache[core.DeezerEnrichment]

type LyricsProvider interface {
	ResolveTrackID(ctx context.Context, artist, title string) (string, error)
	Lookup(ctx context.Context, trackID string) (core.DeezerLyrics, error)
}

type LyricsCache = NameKeyedCache[core.DeezerLyrics]

type ISRCRecording struct {
	MBID     string
	Duration music.TrackLength
}

type MusicBrainzRecording struct {
	MBID           string
	Title          string
	Disambiguation string
	Artists        []string
	ISRCs          []string
	Duration       music.TrackLength
}

type MusicBrainzWorkRecording struct {
	MBID           string
	Title          string
	Disambiguation string
	ArtistIDs      []string
	Duration       music.TrackLength
	Live           bool
}

type MusicBrainzRelease struct {
	Title  string
	Date   string
	Status string
}

type MusicBrainzRecordingDetail struct {
	MBID             string
	Title            string
	ArtistIDs        []string
	ISRCs            []string
	Duration         music.TrackLength
	FirstReleaseDate string
	Releases         []MusicBrainzRelease
}

type EventStore interface {
	Append(ctx context.Context, event core.InteractionEvent) error
}

type ActivityFeed interface {
	EmitActivity(eventType string)
}

type QueryCount struct {
	QueryNorm string
	Count     int
}

type EventQuery interface {
	NoResultSearches(ctx context.Context, since time.Time, limit int) ([]QueryCount, error)
}

const MaxFavoritesPerUser = 1000

type FavoritesRepository interface {
	Add(ctx context.Context, userId ids.UserId, fav core.Favorite) (core.Favorite, error)
	Remove(ctx context.Context, userId ids.UserId, kind core.ResultKind, key string) error
	ListForUser(ctx context.Context, userId ids.UserId) ([]core.Favorite, error)
}

type FactsReader interface {
	FactsFor(ctx context.Context, refs []core.SourceRef) (map[core.SourceRef]core.ItemFacts, error)
}

type FactsWriter interface {
	Observe(ctx context.Context, observations []core.Observation) error
}

type FactFetcher interface {
	Fetch(ctx context.Context, ref core.SourceRef) (core.ItemFacts, error)
}

type FetchLane interface {
	Enter(ctx context.Context) context.Context
	Refused(err error) bool
}

type HistoryWriter interface {
	Insert(ctx context.Context, entry *core.SearchHistoryEntry) error
	TrimToN(ctx context.Context, userId ids.UserId, n int) error
}

type HistoryReader interface {
	ListDistinctRecent(ctx context.Context, userId ids.UserId, limit int) ([]*core.SearchHistoryEntry, error)
}

type HistoryEraser interface {
	EraseSearchTextForUser(ctx context.Context, userId ids.UserId) error
}

type DeletedUserDataEraser interface {
	EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error)
}

type EventRetention interface {
	PruneDiscographyObserved(ctx context.Context, now time.Time) (int64, error)
	PruneEvents(ctx context.Context, now time.Time) (int64, error)
}

type MBIDIndex interface {
	LookupMBID(ctx context.Context, kind core.ResultKind, nameKey string) (string, bool)
	RememberMBID(ctx context.Context, kind core.ResultKind, nameKey, mbid string) error
}

type OwnedTrack struct {
	TrackID           string
	Title             string
	Artist            string
	AcquisitionStatus string
	TrackNumber       *int
	ISRC              string
	Album             string
	AlbumArtist       string
}

type TrackNumberFiller interface {
	FillTrackNumber(ctx context.Context, userId ids.UserId, trackId ids.TrackId, trackNumber int) error
}

type OwnershipReader interface {
	OwnedByTitleArtist(ctx context.Context, userId ids.UserId) (map[string]OwnedTrack, error)
	OwnedCounts(ctx context.Context, userId ids.UserId) (core.OwnedCounts, error)
}

type OwnedTrackLister interface {
	ListOwnedTracks(ctx context.Context, userId ids.UserId) ([]OwnedTrack, error)
}

type SearchProvider interface {
	Name() core.Provider
	Search(ctx context.Context, query string, kinds map[core.ResultKind]bool) ([]core.SearchResult, error)
	SupportedKinds() map[core.ResultKind]bool
}

type AlbumContentProvider interface {
	GetAlbumTracks(ctx context.Context, provider core.Provider, externalID string) ([]core.SearchResult, error)
}

type ArtistContentProvider interface {
	GetArtistTopTracks(ctx context.Context, provider core.Provider, externalID string) ([]core.SearchResult, error)
	GetArtistAlbums(ctx context.Context, provider core.Provider, externalID string) ([]core.SearchResult, error)
}

type MusicBrainzDiscographyAnchor interface {
	ReleaseGroupTitles(ctx context.Context, mbid string) ([]string, error)
}

type RelatedTracksProvider interface {
	GetRelatedTracks(ctx context.Context, provider core.Provider, externalID string) ([]core.SearchResult, error)
}

type ResultCache interface {
	Get(ctx context.Context, key string) ([]core.SearchResult, bool)
	Set(ctx context.Context, key string, results []core.SearchResult)
}

type ProviderResultCache interface {
	Get(ctx context.Context, provider core.Provider, key string) ([]core.SearchResult, bool)
	Set(ctx context.Context, provider core.Provider, key string, results []core.SearchResult)
}

type HeldResultsCache interface {
	Get(ctx context.Context, key string) ([]core.SearchResult, bool)
	Set(ctx context.Context, key string, results []core.SearchResult)
}

type GeniusSongCatalog interface {
	FindArtistID(ctx context.Context, artistName string, knownTitles []string) (int, bool, error)
	ArtistSongs(ctx context.Context, artistID, maxPages int) ([]core.UnreleasedSong, error)
	SongDetail(ctx context.Context, songID int) (core.GeniusSongDetail, error)
}

type ArtistCatalogTitles interface {
	CatalogTitles(ctx context.Context, provider core.Provider, externalID string, known map[core.Provider]string) ([]string, error)
}

type UnreleasedCache interface {
	Get(ctx context.Context, provider core.Provider, externalID, nameKey string) ([]core.UnreleasedSong, bool)
	Set(ctx context.Context, provider core.Provider, externalID, nameKey string, songs []core.UnreleasedSong, ttl time.Duration) error
}

type UnreleasedArtistKey struct {
	Provider   core.Provider
	ExternalID string
}

type UnreleasedDueArtist struct {
	Key      UnreleasedArtistKey
	Name     string
	KnownIDs map[core.Provider]string
}

type UnreleasedHit struct {
	Artist     UnreleasedArtistKey
	ArtistName string
	Song       core.UnreleasedSong
}

type UnreleasedStore interface {
	Record(ctx context.Context, key UnreleasedArtistKey, name string, knownIDs map[core.Provider]string) error
	Read(ctx context.Context, key UnreleasedArtistKey) (songs []core.UnreleasedSong, complete, built bool, buildVersion int, err error)
	Write(ctx context.Context, key UnreleasedArtistKey, songs []core.UnreleasedSong, complete bool, startedAt time.Time, buildVersion int) error
	Due(ctx context.Context, now time.Time, limit int) ([]UnreleasedDueArtist, error)
	Search(ctx context.Context, query string, limit int) ([]UnreleasedHit, error)
}

type TrackerSongs interface {
	ArtistSongs(ctx context.Context, artistName string) ([]core.UnreleasedSong, error)
}

type TrackerIndexCache interface {
	Get(ctx context.Context) (map[string]string, bool)
	Set(ctx context.Context, index map[string]string, ttl time.Duration) error
}

type SpellingHintsReader interface {
	SuggestByPrefix(ctx context.Context, prefix string, limit int) ([]core.SpellingHintsEntry, error)
	FindClosest(ctx context.Context, query string, limit int) ([]core.SpellingHintsEntry, error)
}

type SpellingHintsWriter interface {
	Add(ctx context.Context, entry core.SpellingHintsEntry) error
	BulkAdd(ctx context.Context, entries []core.SpellingHintsEntry) error
	Trim(ctx context.Context, maxEntries int) error
}

type SpellingHintsStore interface {
	SpellingHintsReader
	SpellingHintsWriter
}

type ModelRegistry interface {
	Live(ctx context.Context, kind core.ModelKind) (core.ModelVersion, bool, error)
	Publish(ctx context.Context, kind core.ModelKind, document []byte, hash, createdBy, reason string) (core.ModelID, error)
	Point(ctx context.Context, kind core.ModelKind, id core.ModelID, reason string) error
	Unpin(ctx context.Context, kind core.ModelKind, reason string) error
	Versions(ctx context.Context, kind core.ModelKind) ([]core.ModelVersion, error)
	List(ctx context.Context, kind core.ModelKind, limit int) ([]core.ModelListing, error)
}

type TapReader interface {
	Signals(ctx context.Context) (core.Signals, error)
}

type TrainingStore interface {
	CapturedKeys(ctx context.Context) (map[core.TrainingKey]bool, error)
	AddRecords(ctx context.Context, records []core.TrainingRecord) error
	Records(ctx context.Context) ([]core.TrainingRecord, error)
	CapturedSeeds(ctx context.Context) (map[string]bool, error)
	AddPages(ctx context.Context, pages []core.TrainingPage) error
	Pages(ctx context.Context) ([]core.TrainingPage, error)
}

type ReleaseLister interface {
	ReleaseListings(ctx context.Context, provider core.Provider, externalID string, known map[core.Provider]string) ([]core.ReleaseListing, bool, error)
}

type RecordingsReader interface {
	RecordingsOfISRCs(ctx context.Context, isrcs []string) (core.RecordingIndex, error)
}

type RefitLane interface {
	FetchLane
	Closed(err error) bool
}

type ChartProvider interface {
	Name() core.Provider
	FetchCharts(ctx context.Context, limit int) ([]core.SpellingHintsEntry, error)
}
