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

    private static func rule(
        _ key: String,
        _ known: [String],
        _ fallback: EnumRule.Fallback,
        parentKey: String? = nil
    ) -> EnumRule {
        EnumRule(key: key, known: known, fallback: fallback, parentKey: parentKey)
    }
}
