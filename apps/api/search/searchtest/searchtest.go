package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/telemetry"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
)

type (
	ArtistCatalogTitles     = memory.ArtistCatalogTitles
	Collaborators           = shell.Collaborators
	DiscographyCase         = ports.DiscographyCase
	DiscographyGroupBy      = ports.DiscographyGroupBy
	DiscographySuspectRate  = ports.DiscographySuspectRate
	FakeProvider            = memory.FakeProvider
	InteractionEvent        = core.InteractionEvent
	NoMBFeatured            = shell.NoMBFeatured
	NoUnreleasedCache       = shell.NoUnreleasedCache
	NoUnreleasedGenius      = shell.NoGenius
	Provider                = core.Provider
	ResultKind              = core.ResultKind
	ProviderLink            = core.ProviderLink
	ProviderExternalID      = core.ProviderExternalID
	MusicBrainzID           = core.MusicBrainzID
	ModelRegistry           = memory.ModelRegistry
	DeezerArtistID          = core.DeezerArtistID
	ProviderMetricsSnapshot = telemetry.Snapshot
	SearchProvider          = ports.SearchProvider
	UnreleasedDueArtist     = ports.UnreleasedDueArtist
	UnreleasedStore         = memory.UnreleasedStore
)

const (
	ProviderDeezer     = core.ProviderDeezer
	ProviderSoundCloud = core.ProviderSoundCloud
	ProviderSpotify    = core.ProviderSpotify
	ProviderUnknown    = core.ProviderUnknown
	ProviderYouTube    = core.ProviderYouTube
)

var (
	AllKinds             = core.AllKinds
	NewCircuitBreaker    = shell.NewCircuitBreaker
	NewResult            = memory.NewResult
	NewTracker           = memory.NewTracker
	NewUnreleasedService = shell.NewUnreleasedService
	ResultSignature      = core.ResultSignature
	SearchProviders      = core.SearchProviders
	WithAlbum            = memory.WithAlbum
	WithDuration         = memory.WithDuration
	WithExplicit         = memory.WithExplicit
	WithISRCCode         = memory.WithISRCCode
	WithRecordingMBID    = memory.WithRecordingMBID
	WithReleaseMBID      = memory.WithReleaseMBID
	WithSources          = memory.WithSources
	WithSubtitle         = memory.WithSubtitle
	WithUPC              = memory.WithUPC
	WithYear             = memory.WithYear
)
