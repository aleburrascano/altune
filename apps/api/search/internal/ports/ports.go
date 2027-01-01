package ports

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/catalog"
	eventcore "altune/api/search/internal/core/event"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/history"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"time"
)

type LiveCatalog interface {
	Search(ctx context.Context, query find.Query) (find.Answer, error)
}

type ArtistCatalog interface {
	ArtistPage(ctx context.Context, channel artist.Channel) (artist.Page, error)
}

type AlbumCatalog interface {
	AlbumPage(ctx context.Context, id album.ID) (album.Page, error)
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
	SongDetail(ctx context.Context, song unreleased.GeniusID) (unreleased.Detail, error)
	Budget() unreleased.Budget
}

type FanSheets interface {
	SheetSongs(ctx context.Context, artistName string) (songs []unreleased.Song, complete bool, err error)
}

type GeniusDetails interface {
	Details(ctx context.Context, songs []unreleased.GeniusID, now time.Time) (map[unreleased.GeniusID]unreleased.Detail, error)
	SaveDetail(ctx context.Context, song unreleased.GeniusID, detail unreleased.Detail, now time.Time) error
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
	SaveReleases(ctx context.Context, releaseGroup core.MusicBrainzID, releases store.Releases, now time.Time) error
	SaveRecording(ctx context.Context, recording store.Recording, now time.Time) error
	SaveListens(ctx context.Context, counts []store.ListenCount, now time.Time) error
	SaveCover(ctx context.Context, releaseGroup core.MusicBrainzID, cover store.Cover, now time.Time) error
	SaveCopyright(ctx context.Context, barcode store.Barcode, copyright store.Copyright, now time.Time) error
	Appearances(ctx context.Context, channel core.ProviderExternalID) (artist.Appearances, error)
	SaveAppearances(ctx context.Context, channel core.ProviderExternalID, candidates []store.AppearanceCandidate, now time.Time) error
	SaveAppearanceLink(ctx context.Context, channel core.ProviderExternalID, collection store.AppleCollectionID, link artist.AppearanceLink, now time.Time) error
}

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
	Append(ctx context.Context, event eventcore.InteractionEvent) error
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

const MaxFavoritesPerUser = favorite.Cap

type FavoritesRepository interface {
	Add(ctx context.Context, userId ids.UserId, fav favorite.Favorite) (favorite.Favorite, error)
	Remove(ctx context.Context, userId ids.UserId, kind core.ResultKind, key string) error
	ListForUser(ctx context.Context, userId ids.UserId) ([]favorite.Favorite, error)
}

type HistoryWriter interface {
	Insert(ctx context.Context, entry *history.SearchHistoryEntry) error
	TrimToN(ctx context.Context, userId ids.UserId, n int) error
}

type HistoryReader interface {
	ListDistinctRecent(ctx context.Context, userId ids.UserId, limit int) ([]*history.SearchHistoryEntry, error)
}

type HistoryEraser interface {
	EraseSearchTextForUser(ctx context.Context, userId ids.UserId) error
}

type DeletedUserDataEraser interface {
	EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error)
}

type EventRetention interface {
	PruneEvents(ctx context.Context, now time.Time) (int64, error)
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

type OwnershipReader interface {
	OwnedByTitleArtist(ctx context.Context, userId ids.UserId) (map[string]OwnedTrack, error)
	OwnedCounts(ctx context.Context, userId ids.UserId) (album.OwnedCounts, error)
}

type OwnedTrackLister interface {
	ListOwnedTracks(ctx context.Context, userId ids.UserId) ([]OwnedTrack, error)
}

type TrackerIndexCache interface {
	Get(ctx context.Context) (map[string]string, bool)
	Set(ctx context.Context, index map[string]string, ttl time.Duration) error
}
