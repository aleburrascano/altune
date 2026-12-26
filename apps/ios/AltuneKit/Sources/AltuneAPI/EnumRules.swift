import AltuneShared

public enum EnumRules {
    public static let byOperation: [String: [EnumRule]] = [
        Operations.PostAuthV1Token.id: authFamily,
        Operations.PostAuthV1Signup.id: authFamily,
        Operations.PostAuthV1Verify.id: authFamily,
        Operations.GetAuthV1User.id: authFamily,
        Operations.PutAuthV1User.id: authFamily,

        Operations.GetV1Search.id: foundFamily,
        Operations.GetV1SearchAlbumsAlbum.id: [
            rule("release_type", ["album", "compilation", "ep", "live", "single"], .drop),
            rule("provider", providers, .use("unknown")),
            rule("status", acquisitionStatuses, .use("pending")),
        ],
        Operations.GetV1SearchArtistsChannel.id: foundFamily + [
            rule("kind", artistSectionKinds, .dropObject, parentKey: "sections"),
            rule("partial", artistSectionKinds, .drop),
        ],
        Operations.GetV1SearchArtistsChannelUnreleased.id: unreleasedFamily,
        Operations.GetV1SearchUnreleased.id: unreleasedFamily,
        Operations.GetV1SearchFavorites.id: favoriteFamily,
        Operations.PutV1SearchFavorites.id: favoriteFamily,
        Operations.GetV1DiscoverySearch.id: resultFamily,
        Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.id: resultFamily,
        Operations.GetV1DiscoveryTracksProviderExternalIdRelated.id: resultFamily,
        Operations.GetV1DiscoveryArtistsProviderExternalIdContent.id: resultFamily,
        Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.id: resultFamily,
        Operations.GetV1DiscoveryUnreleasedSearch.id: resultFamily,
        Operations.GetV1DiscoveryEnrichmentDeezer.id: resultFamily,
        Operations.GetV1DiscoveryFavorites.id: resultFamily,
        Operations.PutV1DiscoveryFavorites.id: resultFamily,
        Operations.GetV1DiscoverySuggest.id: [
            rule("kind", ["album", "artist", "query", "track"], .use("query"))
        ],

        Operations.GetV1Tracks.id: acquisitionFamily,
        Operations.PostV1Tracks.id: acquisitionFamily,
        Operations.GetV1TracksFeaturing.id: acquisitionFamily,
        Operations.GetV1TracksTrackIdStatus.id: acquisitionFamily,
        Operations.GetV1PlaylistsPlaylistId.id: acquisitionFamily,
        Operations.GetV1Downloads.id: [acquisitionStage],
        Operations.GetV1Events.id: acquisitionFamily + [acquisitionStage],
        Operations.GetV1PlaybackQueueState.id: acquisitionFamily + [
            rule("repeat_mode", ["all", "off", "one"], .use("off")),
            rule("kind", ["library", "playlist", "search"], .dropObject, parentKey: "source"),
        ],
    ]

    private static let providers = [
        "applemusic", "coverartarchive", "deezer", "discogs", "fanart", "genius", "itunes",
        "musicbrainz", "soundcloud", "spotify", "theaudiodb", "unknown", "wikidata", "youtube",
        "ytmusic",
    ]
    private static let acquisitionStatuses = ["failed", "pending", "ready"]
    private static let artistSectionKinds = [
        "albums", "appears_on", "compilations", "eps", "fans_also_like", "live", "singles",
        "top_songs",
    ]

    private static let authFamily: [EnumRule] = [
        rule("provider", ["email", "google"], .use("email")),
        rule("token_type", ["bearer"], .use("bearer")),
    ]

    private static let acquisitionFamily: [EnumRule] = [
        rule("acquisition_status", acquisitionStatuses, .use("pending"))
    ]

    private static let acquisitionStage = rule(
        "stage", ["download", "search", "select", "store", "tag", "update_track"], .use("search"))

    private static let foundFamily: [EnumRule] = [
        rule("kind", ["album", "artist", "playlist", "track", "unknown"], .use("unknown")),
        rule("provider", providers, .use("unknown")),
        rule("status", acquisitionStatuses, .use("pending")),
    ]

    private static let unreleasedFamily: [EnumRule] = [
        rule("provider", providers, .use("unknown")),
        rule("status", acquisitionStatuses, .use("pending")),
    ]

    private static let favoriteFamily: [EnumRule] = [
        rule("kind", ["album", "artist", "playlist", "track", "unknown"], .use("unknown")),
        rule("provider", providers, .use("unknown")),
    ]

    private static let resultFamily: [EnumRule] = [
        rule("kind", ["album", "artist", "playlist", "track", "unknown"], .use("unknown")),
        rule("provider", providers, .use("unknown")),
        rule("provider_name", providers, .use("unknown")),
        rule("artwork_source", providers, .use("unknown")),
        rule("Provider", providers, .use("unknown")),
        rule("confidence", ["high", "low", "medium"], .use("low")),
        rule(
            "artwork_path",
            [
                "cache", "degraded", "durable-identity", "identity", "name", "none", "pending",
                "provider",
            ], .use("none")),
        rule("owned_acquisition_status", acquisitionStatuses, .drop),
        rule("record_type", ["", "album", "compilation", "ep", "single"], .use("")),
        rule("resolution_tier", ["bridge", "isrc", "mbid", "none", "upc"], .use("none")),
        rule("source", ["library"], .drop),
        rule("role", ["featured"], .use("featured")),
        rule(
            "relationship", ["album_tracks", "artist_albums", "library_matches"],
            .use("library_matches")),
        rule(
            "status", ["circuit_open", "error", "ok", "pending", "rate_limited", "timeout"],
            .use("error")),
        rule(
            "code",
            [
                ApiErrorCode.discoveryContentUnserved.rawValue,
                ApiErrorCode.discoveryProviderCircuitOpen.rawValue,
                ApiErrorCode.discoveryProviderError.rawValue,
                ApiErrorCode.discoveryProviderRateLimited.rawValue,
                ApiErrorCode.discoveryProviderTimeout.rawValue,
                ApiErrorCode.searchContentUnserved.rawValue,
                ApiErrorCode.searchProviderCircuitOpen.rawValue,
                ApiErrorCode.searchProviderError.rawValue,
                ApiErrorCode.searchProviderRateLimited.rawValue,
                ApiErrorCode.searchProviderTimeout.rawValue,
            ], .drop),
    ]

    private static func rule(
        _ key: String,
        _ known: [String],
        _ fallback: EnumRule.Fallback,
        parentKey: String? = nil
    ) -> EnumRule {
        EnumRule(key: key, known: known, fallback: fallback, parentKey: parentKey)
    }
}
