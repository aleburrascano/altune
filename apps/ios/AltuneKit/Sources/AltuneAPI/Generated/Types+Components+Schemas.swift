#if compiler(>=6.4)
@diagnose(UnusedImportAccess, as: ignored)
#endif
@_spi(Generated) public import OpenAPIRuntime
#if compiler(>=6.4)
@diagnose(UnusedImportAccess, as: ignored)
#endif
public import Foundation
extension Components {
    public enum Schemas {
        public struct AcquisitionFactsResponse: Codable, Hashable, Sendable {
            public var completedAt: Foundation.Date
            public var downloadMs: Swift.Int?
            public var elapsedMs: Swift.Int
            public var measuredSeconds: Swift.Double?
            public var queueWaitMs: Swift.Int?
            public var searchMs: Swift.Int?
            public var selectMs: Swift.Int?
            public var sourceCodec: Swift.String?
            public var sourceKbps: Swift.Int?
            public var storeMs: Swift.Int?
            public var storedBytes: Swift.Int?
            public var tagMs: Swift.Int?
            public var targetSeconds: Swift.Double?
            public var updateTrackMs: Swift.Int?
            public var verifyMs: Swift.Int?
            public init(
                completedAt: Foundation.Date,
                downloadMs: Swift.Int? = nil,
                elapsedMs: Swift.Int,
                measuredSeconds: Swift.Double? = nil,
                queueWaitMs: Swift.Int? = nil,
                searchMs: Swift.Int? = nil,
                selectMs: Swift.Int? = nil,
                sourceCodec: Swift.String? = nil,
                sourceKbps: Swift.Int? = nil,
                storeMs: Swift.Int? = nil,
                storedBytes: Swift.Int? = nil,
                tagMs: Swift.Int? = nil,
                targetSeconds: Swift.Double? = nil,
                updateTrackMs: Swift.Int? = nil,
                verifyMs: Swift.Int? = nil
            ) {
                self.completedAt = completedAt
                self.downloadMs = downloadMs
                self.elapsedMs = elapsedMs
                self.measuredSeconds = measuredSeconds
                self.queueWaitMs = queueWaitMs
                self.searchMs = searchMs
                self.selectMs = selectMs
                self.sourceCodec = sourceCodec
                self.sourceKbps = sourceKbps
                self.storeMs = storeMs
                self.storedBytes = storedBytes
                self.tagMs = tagMs
                self.targetSeconds = targetSeconds
                self.updateTrackMs = updateTrackMs
                self.verifyMs = verifyMs
            }
            public enum CodingKeys: String, CodingKey {
                case completedAt = "completed_at"
                case downloadMs = "download_ms"
                case elapsedMs = "elapsed_ms"
                case measuredSeconds = "measured_seconds"
                case queueWaitMs = "queue_wait_ms"
                case searchMs = "search_ms"
                case selectMs = "select_ms"
                case sourceCodec = "source_codec"
                case sourceKbps = "source_kbps"
                case storeMs = "store_ms"
                case storedBytes = "stored_bytes"
                case tagMs = "tag_ms"
                case targetSeconds = "target_seconds"
                case updateTrackMs = "update_track_ms"
                case verifyMs = "verify_ms"
            }
        }
        @frozen public enum AcquisitionStage: String, Codable, Hashable, Sendable, CaseIterable {
            case search = "search"
            case select = "select"
            case download = "download"
            case tag = "tag"
            case store = "store"
            case updateTrack = "update_track"
        }
        @frozen public enum AcquisitionStatusName: String, Codable, Hashable, Sendable, CaseIterable {
            case pending = "pending"
            case ready = "ready"
            case failed = "failed"
        }
        public struct AddTrackToPlaylistRequest: Codable, Hashable, Sendable {
            public var trackId: Components.Schemas.Uuid?
            public init(trackId: Components.Schemas.Uuid? = nil) {
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case trackId = "track_id"
            }
        }
        public struct AddTracksToPlaylistRequest: Codable, Hashable, Sendable {
            public var trackIds: [Components.Schemas.Uuid]?
            public init(trackIds: [Components.Schemas.Uuid]? = nil) {
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case trackIds = "track_ids"
            }
        }
        public struct AddTracksToPlaylistResponse: Codable, Hashable, Sendable {
            public var added: Swift.Int
            public var skipped: Swift.Int
            public init(
                added: Swift.Int,
                skipped: Swift.Int
            ) {
                self.added = added
                self.skipped = skipped
            }
            public enum CodingKeys: String, CodingKey {
                case added
                case skipped
            }
        }
        public struct AlbumDTO: Codable, Hashable, Sendable {
            public var artists: [Swift.String]
            public var copyright: Swift.String?
            public var explicit: Swift.Bool
            public var favoriteKey: Swift.String
            public var genres: [Swift.String]
            public var identityKey: Swift.String
            public var imageUrl: Swift.String?
            public var label: Swift.String?
            public var rating: Components.Schemas.AlbumRatingDTO?
            public var releaseType: Components.Schemas.AlbumReleaseType?
            public var sources: [Components.Schemas.ProviderLink]
            public var title: Swift.String
            public var year: Swift.Int?
            public init(
                artists: [Swift.String],
                copyright: Swift.String? = nil,
                explicit: Swift.Bool,
                favoriteKey: Swift.String,
                genres: [Swift.String],
                identityKey: Swift.String,
                imageUrl: Swift.String? = nil,
                label: Swift.String? = nil,
                rating: Components.Schemas.AlbumRatingDTO? = nil,
                releaseType: Components.Schemas.AlbumReleaseType? = nil,
                sources: [Components.Schemas.ProviderLink],
                title: Swift.String,
                year: Swift.Int? = nil
            ) {
                self.artists = artists
                self.copyright = copyright
                self.explicit = explicit
                self.favoriteKey = favoriteKey
                self.genres = genres
                self.identityKey = identityKey
                self.imageUrl = imageUrl
                self.label = label
                self.rating = rating
                self.releaseType = releaseType
                self.sources = sources
                self.title = title
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case artists
                case copyright
                case explicit
                case favoriteKey = "favorite_key"
                case genres
                case identityKey = "identity_key"
                case imageUrl = "image_url"
                case label
                case rating
                case releaseType = "release_type"
                case sources
                case title
                case year
            }
        }
        public struct AlbumGroupDTO: Codable, Hashable, Sendable {
            public var album: Swift.String
            public var artist: Swift.String
            public var artworkUrl: Swift.String?
            public var identityKey: Swift.String
            public var key: Swift.String
            public var mostRecentAddedAt: Swift.String
            public var trackCount: Swift.Int
            public var year: Swift.Int?
            public init(
                album: Swift.String,
                artist: Swift.String,
                artworkUrl: Swift.String? = nil,
                identityKey: Swift.String,
                key: Swift.String,
                mostRecentAddedAt: Swift.String,
                trackCount: Swift.Int,
                year: Swift.Int? = nil
            ) {
                self.album = album
                self.artist = artist
                self.artworkUrl = artworkUrl
                self.identityKey = identityKey
                self.key = key
                self.mostRecentAddedAt = mostRecentAddedAt
                self.trackCount = trackCount
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case album
                case artist
                case artworkUrl = "artwork_url"
                case identityKey = "identity_key"
                case key
                case mostRecentAddedAt = "most_recent_added_at"
                case trackCount = "track_count"
                case year
            }
        }
        public struct AlbumPageResponse: Codable, Hashable, Sendable {
            public var album: Components.Schemas.AlbumDTO
            public var tracks: [Components.Schemas.AlbumTrackDTO]
            public init(
                album: Components.Schemas.AlbumDTO,
                tracks: [Components.Schemas.AlbumTrackDTO]
            ) {
                self.album = album
                self.tracks = tracks
            }
            public enum CodingKeys: String, CodingKey {
                case album
                case tracks
            }
        }
        public struct AlbumRatingDTO: Codable, Hashable, Sendable {
            public var value: Swift.Double
            public var votes: Swift.Int
            public init(
                value: Swift.Double,
                votes: Swift.Int
            ) {
                self.value = value
                self.votes = votes
            }
            public enum CodingKeys: String, CodingKey {
                case value
                case votes
            }
        }
        @frozen public enum AlbumReleaseType: String, Codable, Hashable, Sendable, CaseIterable {
            case album = "album"
            case ep = "ep"
            case single = "single"
            case live = "live"
            case compilation = "compilation"
        }
        public struct AlbumTrackDTO: Codable, Hashable, Sendable {
            public var artists: [Swift.String]
            public var durationSeconds: Swift.Int?
            public var explicit: Swift.Bool
            public var owned: Components.Schemas.OwnedTrackDTO?
            public var sources: [Components.Schemas.ProviderLink]
            public var title: Swift.String
            public var trackNumber: Swift.Int?
            public init(
                artists: [Swift.String],
                durationSeconds: Swift.Int? = nil,
                explicit: Swift.Bool,
                owned: Components.Schemas.OwnedTrackDTO? = nil,
                sources: [Components.Schemas.ProviderLink],
                title: Swift.String,
                trackNumber: Swift.Int? = nil
            ) {
                self.artists = artists
                self.durationSeconds = durationSeconds
                self.explicit = explicit
                self.owned = owned
                self.sources = sources
                self.title = title
                self.trackNumber = trackNumber
            }
            public enum CodingKeys: String, CodingKey {
                case artists
                case durationSeconds = "duration_seconds"
                case explicit
                case owned
                case sources
                case title
                case trackNumber = "track_number"
            }
        }
        public struct ArtistAboutDTO: Codable, Hashable, Sendable {
            public var area: Swift.String?
            public var audience: Swift.String?
            public var description: Swift.String?
            public var genres: [Swift.String]
            public var imageUrl: Swift.String?
            public var rating: Components.Schemas.ArtistRatingDTO?
            public var views: Swift.Int?
            public init(
                area: Swift.String? = nil,
                audience: Swift.String? = nil,
                description: Swift.String? = nil,
                genres: [Swift.String],
                imageUrl: Swift.String? = nil,
                rating: Components.Schemas.ArtistRatingDTO? = nil,
                views: Swift.Int? = nil
            ) {
                self.area = area
                self.audience = audience
                self.description = description
                self.genres = genres
                self.imageUrl = imageUrl
                self.rating = rating
                self.views = views
            }
            public enum CodingKeys: String, CodingKey {
                case area
                case audience
                case description
                case genres
                case imageUrl = "image_url"
                case rating
                case views
            }
        }
        public struct ArtistContentResponseDTO: Codable, Hashable, Sendable {
            public var albums: Components.Schemas.ContentFetchResponseDTO
            public var topTracks: Components.Schemas.ContentFetchResponseDTO
            public init(
                albums: Components.Schemas.ContentFetchResponseDTO,
                topTracks: Components.Schemas.ContentFetchResponseDTO
            ) {
                self.albums = albums
                self.topTracks = topTracks
            }
            public enum CodingKeys: String, CodingKey {
                case albums
                case topTracks = "top_tracks"
            }
        }
        public struct ArtistGroupDTO: Codable, Hashable, Sendable {
            public var artist: Swift.String
            public var artworkUrl: Swift.String?
            public var identityKey: Swift.String
            public var key: Swift.String
            public var mostRecentAddedAt: Swift.String
            public var trackCount: Swift.Int
            public init(
                artist: Swift.String,
                artworkUrl: Swift.String? = nil,
                identityKey: Swift.String,
                key: Swift.String,
                mostRecentAddedAt: Swift.String,
                trackCount: Swift.Int
            ) {
                self.artist = artist
                self.artworkUrl = artworkUrl
                self.identityKey = identityKey
                self.key = key
                self.mostRecentAddedAt = mostRecentAddedAt
                self.trackCount = trackCount
            }
            public enum CodingKeys: String, CodingKey {
                case artist
                case artworkUrl = "artwork_url"
                case identityKey = "identity_key"
                case key
                case mostRecentAddedAt = "most_recent_added_at"
                case trackCount = "track_count"
            }
        }
        public struct ArtistPageResponse: Codable, Hashable, Sendable {
            public var artist: Components.Schemas.ArtistAboutDTO
            public var partial: [Components.Schemas.ArtistSectionKind]
            public var sections: [Components.Schemas.ArtistSectionDTO]
            public init(
                artist: Components.Schemas.ArtistAboutDTO,
                partial: [Components.Schemas.ArtistSectionKind],
                sections: [Components.Schemas.ArtistSectionDTO]
            ) {
                self.artist = artist
                self.partial = partial
                self.sections = sections
            }
            public enum CodingKeys: String, CodingKey {
                case artist
                case partial
                case sections
            }
        }
        public struct ArtistRatingDTO: Codable, Hashable, Sendable {
            public var value: Swift.Double
            public var votes: Swift.Int
            public init(
                value: Swift.Double,
                votes: Swift.Int
            ) {
                self.value = value
                self.votes = votes
            }
            public enum CodingKeys: String, CodingKey {
                case value
                case votes
            }
        }
        public struct ArtistSectionDTO: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.FoundItemDTO]
            public var kind: Components.Schemas.ArtistSectionKind
            public init(
                items: [Components.Schemas.FoundItemDTO],
                kind: Components.Schemas.ArtistSectionKind
            ) {
                self.items = items
                self.kind = kind
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case kind
            }
        }
        @frozen public enum ArtistSectionKind: String, Codable, Hashable, Sendable, CaseIterable {
            case topSongs = "top_songs"
            case albums = "albums"
            case eps = "eps"
            case singles = "singles"
            case live = "live"
            case compilations = "compilations"
            case appearsOn = "appears_on"
            case fansAlsoLike = "fans_also_like"
        }
        @frozen public enum ArtworkPath: String, Codable, Hashable, Sendable, CaseIterable {
            case none = "none"
            case provider = "provider"
            case cache = "cache"
            case degraded = "degraded"
            case pending = "pending"
            case name = "name"
            case identity = "identity"
            case durableIdentity = "durable-identity"
        }
        public struct AudioLinkDTO: Codable, Hashable, Sendable {
            public var externalId: Swift.String
            public var provider: Components.Schemas.Provider
            public var url: Swift.String
            public init(
                externalId: Swift.String,
                provider: Components.Schemas.Provider,
                url: Swift.String
            ) {
                self.externalId = externalId
                self.provider = provider
                self.url = url
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case provider
                case url
            }
        }
        public struct AudioURLDTO: Codable, Hashable, Sendable {
            public var expiresAt: Swift.String
            public var trackId: Components.Schemas.Uuid
            public var url: Swift.String
            public var version: Swift.String
            public init(
                expiresAt: Swift.String,
                trackId: Components.Schemas.Uuid,
                url: Swift.String,
                version: Swift.String
            ) {
                self.expiresAt = expiresAt
                self.trackId = trackId
                self.url = url
                self.version = version
            }
            public enum CodingKeys: String, CodingKey {
                case expiresAt = "expires_at"
                case trackId = "track_id"
                case url
                case version
            }
        }
        public struct AuthFailureRequest: Codable, Hashable, Sendable {
            public var appVersion: Swift.String?
            public var reason: Swift.String?
            public init(
                appVersion: Swift.String? = nil,
                reason: Swift.String? = nil
            ) {
                self.appVersion = appVersion
                self.reason = reason
            }
            public enum CodingKeys: String, CodingKey {
                case appVersion = "app_version"
                case reason
            }
        }
        public struct BackfillFeaturedResponse: Codable, Hashable, Sendable {
            public var failed: Swift.Int
            public var nextOffset: Swift.Int
            public var scanned: Swift.Int
            public var truncated: Swift.Bool
            public var updated: Swift.Int
            public init(
                failed: Swift.Int,
                nextOffset: Swift.Int,
                scanned: Swift.Int,
                truncated: Swift.Bool,
                updated: Swift.Int
            ) {
                self.failed = failed
                self.nextOffset = nextOffset
                self.scanned = scanned
                self.truncated = truncated
                self.updated = updated
            }
            public enum CodingKeys: String, CodingKey {
                case failed
                case nextOffset = "next_offset"
                case scanned
                case truncated
                case updated
            }
        }
        public struct CacheDTO: Codable, Hashable, Sendable {
            public var fetchedAt: Swift.String?
            public var hit: Swift.Bool
            public init(
                fetchedAt: Swift.String? = nil,
                hit: Swift.Bool
            ) {
                self.fetchedAt = fetchedAt
                self.hit = hit
            }
            public enum CodingKeys: String, CodingKey {
                case fetchedAt = "fetched_at"
                case hit
            }
        }
        public struct CatalogSourceRequest: Codable, Hashable, Sendable {
            public var externalId: Swift.String?
            public var provider: Swift.String?
            public init(
                externalId: Swift.String? = nil,
                provider: Swift.String? = nil
            ) {
                self.externalId = externalId
                self.provider = provider
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case provider
            }
        }
        public struct ClientEventPayload: Codable, Hashable, Sendable {
            public var additionalProperties: OpenAPIRuntime.OpenAPIObjectContainer
            public init(additionalProperties: OpenAPIRuntime.OpenAPIObjectContainer = .init()) {
                self.additionalProperties = additionalProperties
            }
            public init(from decoder: any Swift.Decoder) throws {
                additionalProperties = try decoder.decodeAdditionalProperties(knownKeys: [])
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                try encoder.encodeAdditionalProperties(additionalProperties)
            }
        }
        public struct ClientEventRequest: Codable, Hashable, Sendable {
            public var clientOccurredAt: Swift.String?
            public var correlationId: Swift.String?
            public var eventId: Swift.String?
            public var payload: Components.Schemas.ClientEventPayload?
            public var queryNorm: Swift.String?
            public var searchId: Swift.String?
            public var _type: Components.Schemas.ClientEventType?
            public init(
                clientOccurredAt: Swift.String? = nil,
                correlationId: Swift.String? = nil,
                eventId: Swift.String? = nil,
                payload: Components.Schemas.ClientEventPayload? = nil,
                queryNorm: Swift.String? = nil,
                searchId: Swift.String? = nil,
                _type: Components.Schemas.ClientEventType? = nil
            ) {
                self.clientOccurredAt = clientOccurredAt
                self.correlationId = correlationId
                self.eventId = eventId
                self.payload = payload
                self.queryNorm = queryNorm
                self.searchId = searchId
                self._type = _type
            }
            public enum CodingKeys: String, CodingKey {
                case clientOccurredAt = "client_occurred_at"
                case correlationId = "correlation_id"
                case eventId = "event_id"
                case payload
                case queryNorm = "query_norm"
                case searchId = "search_id"
                case _type = "type"
            }
        }
        @frozen public enum ClientEventType: String, Codable, Hashable, Sendable, CaseIterable {
            case playbackHealth = "playback_health"
            case searchDetailHealth = "search_detail_health"
            case downloadUi = "download_ui"
            case detailHealth = "detail_health"
            case acquisitionUi = "acquisition_ui"
            case clientError = "client_error"
            case userAction = "user_action"
            case failureShown = "failure_shown"
            case sseReconnect = "sse_reconnect"
            case outboxFlushFailed = "outbox_flush_failed"
            case downloadFailed = "download_failed"
            case screenView = "screen_view"
            case playStart = "play_start"
            case signinSubmitted = "signin_submitted"
            case sessionEstablished = "session_established"
            case oauthStarted = "oauth_started"
            case oauthReturned = "oauth_returned"
            case oauthFinished = "oauth_finished"
            case signupSubmitted = "signup_submitted"
            case signupResult = "signup_result"
            case mailRequestSent = "mail_request_sent"
            case mailHandoffReported = "mail_handoff_reported"
            case recoverSubmitted = "recover_submitted"
            case checkEmailNoticeShown = "check_email_notice_shown"
            case authLinkOpened = "auth_link_opened"
            case linkOutcomeShown = "link_outcome_shown"
            case passwordSubmitted = "password_submitted"
            case passwordUpdated = "password_updated"
            case othersRevokeFinished = "others_revoke_finished"
            case appOpened = "app_opened"
            case sessionResolved = "session_resolved"
            case refreshStarted = "refresh_started"
            case refreshDone = "refresh_done"
            case refreshFailed = "refresh_failed"
            case sessionState = "session_state"
            case signoutConfirmed = "signout_confirmed"
            case signedOutScreenShown = "signed_out_screen_shown"
            case signoutFinished = "signout_finished"
            case processStarted = "process_started"
            case appUsable = "app_usable"
            case firstFrame = "first_frame"
            case appForegrounded = "app_foregrounded"
            case appBackgrounded = "app_backgrounded"
            case navTapped = "nav_tapped"
            case screenContentVisible = "screen_content_visible"
            case pageHidden = "page_hidden"
            case foregroundHourCounted = "foreground_hour_counted"
            case animationSampled = "animation_sampled"
            case sessionStarted = "session_started"
            case sessionEnded = "session_ended"
            case userDayEnded = "user_day_ended"
            case playRequested = "play_requested"
            case audioAudible = "audio_audible"
            case trackEnded = "track_ended"
            case trackLeft = "track_left"
            case queueRestored = "queue_restored"
            case clearHistoryConfirmed = "clear_history_confirmed"
            case historyClearFinished = "history_clear_finished"
            case searchHistoryRead = "search_history_read"
            case backfillTapped = "backfill_tapped"
            case backfillFinished = "backfill_finished"
            case removeDownloadsConfirmed = "remove_downloads_confirmed"
            case removeResultShown = "remove_result_shown"
            case trackSaveRequested = "track_save_requested"
            case trackPlayable = "track_playable"
            case acquireFinished = "acquire_finished"
            case retryTapped = "retry_tapped"
            case downloadBarShowsTrackName = "download_bar_shows_track_name"
            case serverStateChanged = "server_state_changed"
            case statusShown = "status_shown"
            case libraryOpened = "library_opened"
            case libraryFirstPageShown = "library_first_page_shown"
            case listEndNear = "list_end_near"
            case nextPageShown = "next_page_shown"
            case trackRowShown = "track_row_shown"
            case playlistChangeRequested = "playlist_change_requested"
            case playlistChangeFinished = "playlist_change_finished"
            case selectionActionConfirmed = "selection_action_confirmed"
            case selectionActionFinished = "selection_action_finished"
            case saveRequested = "save_requested"
            case saveReady = "save_ready"
            case saveFinished = "save_finished"
            case saveStateShown = "save_state_shown"
            case savedListShown = "saved_list_shown"
            case savedVerified = "saved_verified"
            case storageShown = "storage_shown"
            case removeRequested = "remove_requested"
            case removeFinished = "remove_finished"
            case actionPerformed = "action_performed"
        }
        public struct CollapsedArtistDTO: Codable, Hashable, Sendable {
            public var extras: Components.Schemas.ExtrasDTO
            public var imageUrl: Swift.String?
            public var sources: [Components.Schemas.ProviderLink]
            public var subtitle: Swift.String
            public var title: Swift.String
            public init(
                extras: Components.Schemas.ExtrasDTO,
                imageUrl: Swift.String? = nil,
                sources: [Components.Schemas.ProviderLink],
                subtitle: Swift.String,
                title: Swift.String
            ) {
                self.extras = extras
                self.imageUrl = imageUrl
                self.sources = sources
                self.subtitle = subtitle
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case extras
                case imageUrl = "image_url"
                case sources
                case subtitle
                case title
            }
        }
        @frozen public enum ConfidenceName: String, Codable, Hashable, Sendable, CaseIterable {
            case low = "low"
            case medium = "medium"
            case high = "high"
        }
        @frozen public enum ContentFetchCode: String, Codable, Hashable, Sendable, CaseIterable {
            case discovery_contentUnserved = "discovery.content_unserved"
            case discovery_providerTimeout = "discovery.provider_timeout"
            case discovery_providerRateLimited = "discovery.provider_rate_limited"
            case discovery_providerCircuitOpen = "discovery.provider_circuit_open"
            case discovery_providerError = "discovery.provider_error"
            case search_contentUnserved = "search.content_unserved"
            case search_providerTimeout = "search.provider_timeout"
            case search_providerRateLimited = "search.provider_rate_limited"
            case search_providerCircuitOpen = "search.provider_circuit_open"
            case search_providerError = "search.provider_error"
        }
        public struct ContentFetchResponseDTO: Codable, Hashable, Sendable {
            public var code: Components.Schemas.ContentFetchCode?
            public var items: [Components.Schemas.SearchResultDTO]
            public var partial: Swift.Bool
            public var providerName: Components.Schemas.Provider
            public var status: Components.Schemas.ProviderStatusName
            public init(
                code: Components.Schemas.ContentFetchCode? = nil,
                items: [Components.Schemas.SearchResultDTO],
                partial: Swift.Bool,
                providerName: Components.Schemas.Provider,
                status: Components.Schemas.ProviderStatusName
            ) {
                self.code = code
                self.items = items
                self.partial = partial
                self.providerName = providerName
                self.status = status
            }
            public enum CodingKeys: String, CodingKey {
                case code
                case items
                case partial
                case providerName = "provider_name"
                case status
            }
        }
        public struct CreatePlaylistRequest: Codable, Hashable, Sendable {
            public var name: Swift.String?
            public init(name: Swift.String? = nil) {
                self.name = name
            }
            public enum CodingKeys: String, CodingKey {
                case name
            }
        }
        public struct CreateTrackRequest: Codable, Hashable, Sendable {
            public var album: Swift.String?
            public var albumArtist: Swift.String?
            public var artist: Swift.String?
            public var artworkUrl: Swift.String?
            public var durationSeconds: Swift.Double?
            public var explicit: Swift.Bool?
            public var featuredArtists: [Components.Schemas.FeaturedArtistRequest]?
            public var genre: Swift.String?
            public var isrc: Swift.String?
            public var mbid: Swift.String?
            public var sourceUrl: Swift.String?
            public var sources: [Components.Schemas.CatalogSourceRequest]?
            public var title: Swift.String?
            public var trackNumber: Swift.Int?
            public var year: Swift.Int?
            public init(
                album: Swift.String? = nil,
                albumArtist: Swift.String? = nil,
                artist: Swift.String? = nil,
                artworkUrl: Swift.String? = nil,
                durationSeconds: Swift.Double? = nil,
                explicit: Swift.Bool? = nil,
                featuredArtists: [Components.Schemas.FeaturedArtistRequest]? = nil,
                genre: Swift.String? = nil,
                isrc: Swift.String? = nil,
                mbid: Swift.String? = nil,
                sourceUrl: Swift.String? = nil,
                sources: [Components.Schemas.CatalogSourceRequest]? = nil,
                title: Swift.String? = nil,
                trackNumber: Swift.Int? = nil,
                year: Swift.Int? = nil
            ) {
                self.album = album
                self.albumArtist = albumArtist
                self.artist = artist
                self.artworkUrl = artworkUrl
                self.durationSeconds = durationSeconds
                self.explicit = explicit
                self.featuredArtists = featuredArtists
                self.genre = genre
                self.isrc = isrc
                self.mbid = mbid
                self.sourceUrl = sourceUrl
                self.sources = sources
                self.title = title
                self.trackNumber = trackNumber
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case album
                case albumArtist = "album_artist"
                case artist
                case artworkUrl = "artwork_url"
                case durationSeconds = "duration_seconds"
                case explicit
                case featuredArtists = "featured_artists"
                case genre
                case isrc
                case mbid
                case sourceUrl = "source_url"
                case sources
                case title
                case trackNumber = "track_number"
                case year
            }
        }
        public struct CurrentTrackResponse: Codable, Hashable, Sendable {
            public var acquisitionStatus: Components.Schemas.AcquisitionStatusName
            public var artist: Swift.String
            public var artworkUrl: Swift.String?
            public var durationSeconds: Swift.Double?
            public var id: Swift.String
            public var title: Swift.String
            public init(
                acquisitionStatus: Components.Schemas.AcquisitionStatusName,
                artist: Swift.String,
                artworkUrl: Swift.String? = nil,
                durationSeconds: Swift.Double? = nil,
                id: Swift.String,
                title: Swift.String
            ) {
                self.acquisitionStatus = acquisitionStatus
                self.artist = artist
                self.artworkUrl = artworkUrl
                self.durationSeconds = durationSeconds
                self.id = id
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case acquisitionStatus = "acquisition_status"
                case artist
                case artworkUrl = "artwork_url"
                case durationSeconds = "duration_seconds"
                case id
                case title
            }
        }
        public struct DeezerEnrichmentResponseDTO: Codable, Hashable, Sendable {
            public var bpm: Swift.Int
            public var degraded: Swift.Bool
            public var explicit: Swift.Bool
            public var featuredArtists: [Components.Schemas.SearchFeaturedArtistDTO]?
            public var gain: Swift.Double
            public var genres: [Swift.String]
            public var hasContent: Swift.Bool
            public var label: Swift.String
            public var recordType: Components.Schemas.RecordType
            public var upc: Swift.String
            public init(
                bpm: Swift.Int,
                degraded: Swift.Bool,
                explicit: Swift.Bool,
                featuredArtists: [Components.Schemas.SearchFeaturedArtistDTO]? = nil,
                gain: Swift.Double,
                genres: [Swift.String],
                hasContent: Swift.Bool,
                label: Swift.String,
                recordType: Components.Schemas.RecordType,
                upc: Swift.String
            ) {
                self.bpm = bpm
                self.degraded = degraded
                self.explicit = explicit
                self.featuredArtists = featuredArtists
                self.gain = gain
                self.genres = genres
                self.hasContent = hasContent
                self.label = label
                self.recordType = recordType
                self.upc = upc
            }
            public enum CodingKeys: String, CodingKey {
                case bpm
                case degraded
                case explicit
                case featuredArtists = "featured_artists"
                case gain
                case genres
                case hasContent = "has_content"
                case label
                case recordType = "record_type"
                case upc
            }
        }
        public struct DiscoveryEventRequest: Codable, Hashable, Sendable {
            public var clientOccurredAt: Swift.String?
            public var correlationId: Swift.String?
            public var eventId: Swift.String?
            public var payload: Components.Schemas.EventPayloadDTO?
            public var queryNorm: Swift.String?
            public var searchId: Swift.String?
            public var _type: Components.Schemas.EventTypeName?
            public init(
                clientOccurredAt: Swift.String? = nil,
                correlationId: Swift.String? = nil,
                eventId: Swift.String? = nil,
                payload: Components.Schemas.EventPayloadDTO? = nil,
                queryNorm: Swift.String? = nil,
                searchId: Swift.String? = nil,
                _type: Components.Schemas.EventTypeName? = nil
            ) {
                self.clientOccurredAt = clientOccurredAt
                self.correlationId = correlationId
                self.eventId = eventId
                self.payload = payload
                self.queryNorm = queryNorm
                self.searchId = searchId
                self._type = _type
            }
            public enum CodingKeys: String, CodingKey {
                case clientOccurredAt = "client_occurred_at"
                case correlationId = "correlation_id"
                case eventId = "event_id"
                case payload
                case queryNorm = "query_norm"
                case searchId = "search_id"
                case _type = "type"
            }
        }
        public struct DiscoverySearchResponse: Codable, Hashable, Sendable {
            public var cache: Components.Schemas.CacheDTO
            public var correctedQuery: Swift.String?
            public var exploration: Swift.Bool?
            public var hasMore: Swift.Bool
            public var offset: Swift.Int
            public var originalQuery: Swift.String?
            public var partial: Swift.Bool
            public var providers: [Components.Schemas.ProviderStatusDTO]
            public var query: Swift.String
            public var queryNorm: Swift.String
            public var related: [Components.Schemas.RelatedGroupDTO]?
            public var results: [Components.Schemas.SearchResultDTO]
            public var searchId: Swift.String
            public var sections: [Components.Schemas.ResultSectionDTO]
            public var topResult: Components.Schemas.SearchResultDTO?
            public var total: Swift.Int
            public init(
                cache: Components.Schemas.CacheDTO,
                correctedQuery: Swift.String? = nil,
                exploration: Swift.Bool? = nil,
                hasMore: Swift.Bool,
                offset: Swift.Int,
                originalQuery: Swift.String? = nil,
                partial: Swift.Bool,
                providers: [Components.Schemas.ProviderStatusDTO],
                query: Swift.String,
                queryNorm: Swift.String,
                related: [Components.Schemas.RelatedGroupDTO]? = nil,
                results: [Components.Schemas.SearchResultDTO],
                searchId: Swift.String,
                sections: [Components.Schemas.ResultSectionDTO],
                topResult: Components.Schemas.SearchResultDTO? = nil,
                total: Swift.Int
            ) {
                self.cache = cache
                self.correctedQuery = correctedQuery
                self.exploration = exploration
                self.hasMore = hasMore
                self.offset = offset
                self.originalQuery = originalQuery
                self.partial = partial
                self.providers = providers
                self.query = query
                self.queryNorm = queryNorm
                self.related = related
                self.results = results
                self.searchId = searchId
                self.sections = sections
                self.topResult = topResult
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case cache
                case correctedQuery = "corrected_query"
                case exploration
                case hasMore = "has_more"
                case offset
                case originalQuery = "original_query"
                case partial
                case providers
                case query
                case queryNorm = "query_norm"
                case related
                case results
                case searchId = "search_id"
                case sections
                case topResult = "top_result"
                case total
            }
        }
        public typealias EmptyBody = OpenAPIRuntime.OpenAPIObjectContainer
        public struct EnrichmentResponseDTO: Codable, Hashable, Sendable {
            public var artworkUrl: Swift.String
            public var degraded: Swift.Bool
            public struct ExternalIdsPayload: Codable, Hashable, Sendable {
                public var additionalProperties: [String: Swift.String]
                public init(additionalProperties: [String: Swift.String] = .init()) {
                    self.additionalProperties = additionalProperties
                }
                public init(from decoder: any Swift.Decoder) throws {
                    additionalProperties = try decoder.decodeAdditionalProperties(knownKeys: [])
                }
                public func encode(to encoder: any Swift.Encoder) throws {
                    try encoder.encodeAdditionalProperties(additionalProperties)
                }
            }
            public var externalIds: Components.Schemas.EnrichmentResponseDTO.ExternalIdsPayload?
            public var genres: [Swift.String]
            public var hasContent: Swift.Bool
            public var mbid: Swift.String
            public var primaryType: Swift.String
            public var rating: Swift.Double
            public var ratingVotes: Swift.Int
            public var secondaryTypes: [Swift.String]
            public var year: Swift.Int
            public init(
                artworkUrl: Swift.String,
                degraded: Swift.Bool,
                externalIds: Components.Schemas.EnrichmentResponseDTO.ExternalIdsPayload? = nil,
                genres: [Swift.String],
                hasContent: Swift.Bool,
                mbid: Swift.String,
                primaryType: Swift.String,
                rating: Swift.Double,
                ratingVotes: Swift.Int,
                secondaryTypes: [Swift.String],
                year: Swift.Int
            ) {
                self.artworkUrl = artworkUrl
                self.degraded = degraded
                self.externalIds = externalIds
                self.genres = genres
                self.hasContent = hasContent
                self.mbid = mbid
                self.primaryType = primaryType
                self.rating = rating
                self.ratingVotes = ratingVotes
                self.secondaryTypes = secondaryTypes
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case artworkUrl = "artwork_url"
                case degraded
                case externalIds = "external_ids"
                case genres
                case hasContent = "has_content"
                case mbid
                case primaryType = "primary_type"
                case rating
                case ratingVotes = "rating_votes"
                case secondaryTypes = "secondary_types"
                case year
            }
        }
        public struct ErrorBody: Codable, Hashable, Sendable {
            public var code: Swift.Int
            public var errorCode: Components.Schemas.Kind
            public var msg: Swift.String
            public var weakPassword: Components.Schemas.WeakPassword?
            public init(
                code: Swift.Int,
                errorCode: Components.Schemas.Kind,
                msg: Swift.String,
                weakPassword: Components.Schemas.WeakPassword? = nil
            ) {
                self.code = code
                self.errorCode = errorCode
                self.msg = msg
                self.weakPassword = weakPassword
            }
            public enum CodingKeys: String, CodingKey {
                case code
                case errorCode = "error_code"
                case msg
                case weakPassword = "weak_password"
            }
        }
        public struct EventPayloadDTO: Codable, Hashable, Sendable {
            public var dwellMs: Swift.Double?
            public var resultSignature: Swift.String?
            public var sessionId: Swift.String?
            public var tailNoiseTopFive: Swift.Double?
            public var zeroResult: Swift.Bool?
            public var additionalProperties: OpenAPIRuntime.OpenAPIObjectContainer
            public init(
                dwellMs: Swift.Double? = nil,
                resultSignature: Swift.String? = nil,
                sessionId: Swift.String? = nil,
                tailNoiseTopFive: Swift.Double? = nil,
                zeroResult: Swift.Bool? = nil,
                additionalProperties: OpenAPIRuntime.OpenAPIObjectContainer = .init()
            ) {
                self.dwellMs = dwellMs
                self.resultSignature = resultSignature
                self.sessionId = sessionId
                self.tailNoiseTopFive = tailNoiseTopFive
                self.zeroResult = zeroResult
                self.additionalProperties = additionalProperties
            }
            public enum CodingKeys: String, CodingKey {
                case dwellMs = "dwell_ms"
                case resultSignature = "result_signature"
                case sessionId = "session_id"
                case tailNoiseTopFive = "tail_noise_top5"
                case zeroResult = "zero_result"
            }
            public init(from decoder: any Swift.Decoder) throws {
                let container = try decoder.container(keyedBy: CodingKeys.self)
                self.dwellMs = try container.decodeIfPresent(
                    Swift.Double.self,
                    forKey: .dwellMs
                )
                self.resultSignature = try container.decodeIfPresent(
                    Swift.String.self,
                    forKey: .resultSignature
                )
                self.sessionId = try container.decodeIfPresent(
                    Swift.String.self,
                    forKey: .sessionId
                )
                self.tailNoiseTopFive = try container.decodeIfPresent(
                    Swift.Double.self,
                    forKey: .tailNoiseTopFive
                )
                self.zeroResult = try container.decodeIfPresent(
                    Swift.Bool.self,
                    forKey: .zeroResult
                )
                additionalProperties = try decoder.decodeAdditionalProperties(knownKeys: [
                    "dwell_ms",
                    "result_signature",
                    "session_id",
                    "tail_noise_top5",
                    "zero_result"
                ])
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                var container = encoder.container(keyedBy: CodingKeys.self)
                try container.encodeIfPresent(
                    self.dwellMs,
                    forKey: .dwellMs
                )
                try container.encodeIfPresent(
                    self.resultSignature,
                    forKey: .resultSignature
                )
                try container.encodeIfPresent(
                    self.sessionId,
                    forKey: .sessionId
                )
                try container.encodeIfPresent(
                    self.tailNoiseTopFive,
                    forKey: .tailNoiseTopFive
                )
                try container.encodeIfPresent(
                    self.zeroResult,
                    forKey: .zeroResult
                )
                try encoder.encodeAdditionalProperties(additionalProperties)
            }
        }
        @frozen public enum EventTypeName: String, Codable, Hashable, Sendable, CaseIterable {
            case acquireFinished = "acquire_finished"
            case actionPerformed = "action_performed"
            case addTapped = "add_tapped"
            case animationSampled = "animation_sampled"
            case appBackgrounded = "app_backgrounded"
            case appForegrounded = "app_foregrounded"
            case appOpened = "app_opened"
            case appUsable = "app_usable"
            case audioAudible = "audio_audible"
            case authLinkOpened = "auth_link_opened"
            case backfillFinished = "backfill_finished"
            case backfillTapped = "backfill_tapped"
            case checkEmailNoticeShown = "check_email_notice_shown"
            case clearHistoryConfirmed = "clear_history_confirmed"
            case clientError = "client_error"
            case completed = "completed"
            case detailLeft = "detail_left"
            case detailSettled = "detail_settled"
            case detailShown = "detail_shown"
            case downloadBarShowsTrackName = "download_bar_shows_track_name"
            case downloadFailed = "download_failed"
            case downloadUi = "download_ui"
            case failureShown = "failure_shown"
            case firstFrame = "first_frame"
            case foregroundHourCounted = "foreground_hour_counted"
            case historyClearFinished = "history_clear_finished"
            case libraryAdd = "library_add"
            case libraryFirstPageShown = "library_first_page_shown"
            case libraryOpened = "library_opened"
            case linkOutcomeShown = "link_outcome_shown"
            case listEndNear = "list_end_near"
            case mailHandoffReported = "mail_handoff_reported"
            case mailRequestSent = "mail_request_sent"
            case navTapped = "nav_tapped"
            case nextPageShown = "next_page_shown"
            case oauthFinished = "oauth_finished"
            case oauthReturned = "oauth_returned"
            case oauthStarted = "oauth_started"
            case othersRevokeFinished = "others_revoke_finished"
            case outboxFlushFailed = "outbox_flush_failed"
            case pageHidden = "page_hidden"
            case passwordSubmitted = "password_submitted"
            case passwordUpdated = "password_updated"
            case play = "play"
            case playRequested = "play_requested"
            case playStart = "play_start"
            case playbackHealth = "playback_health"
            case playlistChangeFinished = "playlist_change_finished"
            case playlistChangeRequested = "playlist_change_requested"
            case processStarted = "process_started"
            case queueRestored = "queue_restored"
            case recoverSubmitted = "recover_submitted"
            case refreshDone = "refresh_done"
            case refreshFailed = "refresh_failed"
            case refreshStarted = "refresh_started"
            case removeDownloadsConfirmed = "remove_downloads_confirmed"
            case removeFinished = "remove_finished"
            case removeRequested = "remove_requested"
            case removeResultShown = "remove_result_shown"
            case resultClicked = "result_clicked"
            case resultPicked = "result_picked"
            case resultTapped = "result_tapped"
            case resultsShown = "results_shown"
            case retryTapped = "retry_tapped"
            case rowShowsAdded = "row_shows_added"
            case saveFinished = "save_finished"
            case saveReady = "save_ready"
            case saveRequested = "save_requested"
            case saveStateShown = "save_state_shown"
            case savedListShown = "saved_list_shown"
            case savedVerified = "saved_verified"
            case screenContentVisible = "screen_content_visible"
            case screenView = "screen_view"
            case scrolledToEndOfPage = "scrolled_to_end_of_page"
            case searchDegraded = "search_degraded"
            case searchDetailHealth = "search_detail_health"
            case searchEnded = "search_ended"
            case searchFailed = "search_failed"
            case searchHistoryRead = "search_history_read"
            case searchSubmitted = "search_submitted"
            case selectionActionConfirmed = "selection_action_confirmed"
            case selectionActionFinished = "selection_action_finished"
            case serverStateChanged = "server_state_changed"
            case sessionEnded = "session_ended"
            case sessionEstablished = "session_established"
            case sessionResolved = "session_resolved"
            case sessionStarted = "session_started"
            case sessionState = "session_state"
            case signedOutScreenShown = "signed_out_screen_shown"
            case signinSubmitted = "signin_submitted"
            case signoutConfirmed = "signout_confirmed"
            case signoutFinished = "signout_finished"
            case signupResult = "signup_result"
            case signupSubmitted = "signup_submitted"
            case skip = "skip"
            case sseReconnect = "sse_reconnect"
            case statusShown = "status_shown"
            case storageShown = "storage_shown"
            case suggestRequested = "suggest_requested"
            case suggestionPicked = "suggestion_picked"
            case suggestionsShown = "suggestions_shown"
            case trackCreatedResponse = "track_created_response"
            case trackEnded = "track_ended"
            case trackLeft = "track_left"
            case trackPlayable = "track_playable"
            case trackRowShown = "track_row_shown"
            case trackSaveRequested = "track_save_requested"
            case userAction = "user_action"
            case userDayEnded = "user_day_ended"
            case wrongAlbum = "wrong_album"
            case acquisitionUi = "acquisition_ui"
            case detailHealth = "detail_health"
        }
        public struct ExtrasDTO: Codable, Hashable, Sendable {
            public var album: Swift.String?
            public var appleDigitalMaster: Swift.Bool?
            public var area: Swift.String?
            public var artistType: Swift.String?
            public var artworkPath: Components.Schemas.ArtworkPath?
            public var bio: Swift.String?
            public var collapsedArtists: [Components.Schemas.CollapsedArtistDTO]?
            public var composer: Swift.String?
            public var copyright: Swift.String?
            public var disambiguation: Swift.String?
            public var discNumber: Swift.Int?
            public var duration: Swift.Int?
            public var explicit: Swift.Bool?
            public var featuredArtists: [Components.Schemas.SearchFeaturedArtistDTO]?
            public var genre: Swift.String?
            public var genreId: Swift.Int?
            public var hasLyrics: Swift.Bool?
            public var isrc: Swift.String?
            public var likesCount: Swift.Int?
            public var mbTags: Swift.String?
            public var mbid: Swift.String?
            public var nbFan: Swift.Int?
            public var ownedAcquisitionStatus: Components.Schemas.AcquisitionStatusName?
            public var ownedCount: Swift.Int?
            public var ownedTrackId: Swift.String?
            public var playbackCount: Swift.Int?
            public var previewUrl: Swift.String?
            public var rank: Swift.Int?
            public var recordLabel: Swift.String?
            public var recordType: Components.Schemas.RecordType?
            public var releaseDate: Swift.String?
            public var repostsCount: Swift.Int?
            public var resolutionTier: Components.Schemas.ResolutionTierName?
            public var secondaryTypes: Swift.String?
            public var source: Components.Schemas.ExtrasSourceName?
            public var topPick: Swift.Bool?
            public var trackCount: Swift.Int?
            public var trackNumber: Swift.Int?
            public var upc: Swift.String?
            public var year: Swift.Int?
            public init(
                album: Swift.String? = nil,
                appleDigitalMaster: Swift.Bool? = nil,
                area: Swift.String? = nil,
                artistType: Swift.String? = nil,
                artworkPath: Components.Schemas.ArtworkPath? = nil,
                bio: Swift.String? = nil,
                collapsedArtists: [Components.Schemas.CollapsedArtistDTO]? = nil,
                composer: Swift.String? = nil,
                copyright: Swift.String? = nil,
                disambiguation: Swift.String? = nil,
                discNumber: Swift.Int? = nil,
                duration: Swift.Int? = nil,
                explicit: Swift.Bool? = nil,
                featuredArtists: [Components.Schemas.SearchFeaturedArtistDTO]? = nil,
                genre: Swift.String? = nil,
                genreId: Swift.Int? = nil,
                hasLyrics: Swift.Bool? = nil,
                isrc: Swift.String? = nil,
                likesCount: Swift.Int? = nil,
                mbTags: Swift.String? = nil,
                mbid: Swift.String? = nil,
                nbFan: Swift.Int? = nil,
                ownedAcquisitionStatus: Components.Schemas.AcquisitionStatusName? = nil,
                ownedCount: Swift.Int? = nil,
                ownedTrackId: Swift.String? = nil,
                playbackCount: Swift.Int? = nil,
                previewUrl: Swift.String? = nil,
                rank: Swift.Int? = nil,
                recordLabel: Swift.String? = nil,
                recordType: Components.Schemas.RecordType? = nil,
                releaseDate: Swift.String? = nil,
                repostsCount: Swift.Int? = nil,
                resolutionTier: Components.Schemas.ResolutionTierName? = nil,
                secondaryTypes: Swift.String? = nil,
                source: Components.Schemas.ExtrasSourceName? = nil,
                topPick: Swift.Bool? = nil,
                trackCount: Swift.Int? = nil,
                trackNumber: Swift.Int? = nil,
                upc: Swift.String? = nil,
                year: Swift.Int? = nil
            ) {
                self.album = album
                self.appleDigitalMaster = appleDigitalMaster
                self.area = area
                self.artistType = artistType
                self.artworkPath = artworkPath
                self.bio = bio
                self.collapsedArtists = collapsedArtists
                self.composer = composer
                self.copyright = copyright
                self.disambiguation = disambiguation
                self.discNumber = discNumber
                self.duration = duration
                self.explicit = explicit
                self.featuredArtists = featuredArtists
                self.genre = genre
                self.genreId = genreId
                self.hasLyrics = hasLyrics
                self.isrc = isrc
                self.likesCount = likesCount
                self.mbTags = mbTags
                self.mbid = mbid
                self.nbFan = nbFan
                self.ownedAcquisitionStatus = ownedAcquisitionStatus
                self.ownedCount = ownedCount
                self.ownedTrackId = ownedTrackId
                self.playbackCount = playbackCount
                self.previewUrl = previewUrl
                self.rank = rank
                self.recordLabel = recordLabel
                self.recordType = recordType
                self.releaseDate = releaseDate
                self.repostsCount = repostsCount
                self.resolutionTier = resolutionTier
                self.secondaryTypes = secondaryTypes
                self.source = source
                self.topPick = topPick
                self.trackCount = trackCount
                self.trackNumber = trackNumber
                self.upc = upc
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case album
                case appleDigitalMaster = "apple_digital_master"
                case area
                case artistType = "artist_type"
                case artworkPath = "artwork_path"
                case bio
                case collapsedArtists = "collapsed_artists"
                case composer
                case copyright
                case disambiguation
                case discNumber = "disc_number"
                case duration
                case explicit
                case featuredArtists = "featured_artists"
                case genre
                case genreId = "genre_id"
                case hasLyrics = "has_lyrics"
                case isrc
                case likesCount = "likes_count"
                case mbTags = "mb_tags"
                case mbid
                case nbFan = "nb_fan"
                case ownedAcquisitionStatus = "owned_acquisition_status"
                case ownedCount = "owned_count"
                case ownedTrackId = "owned_track_id"
                case playbackCount = "playback_count"
                case previewUrl = "preview_url"
                case rank
                case recordLabel = "record_label"
                case recordType = "record_type"
                case releaseDate = "release_date"
                case repostsCount = "reposts_count"
                case resolutionTier = "resolution_tier"
                case secondaryTypes = "secondary_types"
                case source
                case topPick = "top_pick"
                case trackCount = "track_count"
                case trackNumber = "track_number"
                case upc
                case year
            }
        }
        @frozen public enum ExtrasSourceName: String, Codable, Hashable, Sendable, CaseIterable {
            case library = "library"
        }
        public struct FavoriteDTO: Codable, Hashable, Sendable {
            public var externalId: Swift.String?
            public var imageUrl: Swift.String?
            public var key: Swift.String
            public var kind: Components.Schemas.ResultKindName
            public var provider: Components.Schemas.Provider?
            public var subtitle: Swift.String?
            public var title: Swift.String
            public init(
                externalId: Swift.String? = nil,
                imageUrl: Swift.String? = nil,
                key: Swift.String,
                kind: Components.Schemas.ResultKindName,
                provider: Components.Schemas.Provider? = nil,
                subtitle: Swift.String? = nil,
                title: Swift.String
            ) {
                self.externalId = externalId
                self.imageUrl = imageUrl
                self.key = key
                self.kind = kind
                self.provider = provider
                self.subtitle = subtitle
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case imageUrl = "image_url"
                case key
                case kind
                case provider
                case subtitle
                case title
            }
        }
        public struct FavoriteRequest: Codable, Hashable, Sendable {
            public var externalId: Swift.String?
            public var imageUrl: Swift.String?
            public var kind: Swift.String?
            public var provider: Components.Schemas.Provider?
            public var subtitle: Swift.String?
            public var title: Swift.String?
            public init(
                externalId: Swift.String? = nil,
                imageUrl: Swift.String? = nil,
                kind: Swift.String? = nil,
                provider: Components.Schemas.Provider? = nil,
                subtitle: Swift.String? = nil,
                title: Swift.String? = nil
            ) {
                self.externalId = externalId
                self.imageUrl = imageUrl
                self.kind = kind
                self.provider = provider
                self.subtitle = subtitle
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case imageUrl = "image_url"
                case kind
                case provider
                case subtitle
                case title
            }
        }
        public struct FavoritesResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.FavoriteDTO]
            public var total: Swift.Int
            public init(
                items: [Components.Schemas.FavoriteDTO],
                total: Swift.Int
            ) {
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case total
            }
        }
        public struct FeaturedArtistDTO: Codable, Hashable, Sendable {
            public var deezerId: Swift.Int?
            public var mbid: Swift.String?
            public var name: Swift.String
            public init(
                deezerId: Swift.Int? = nil,
                mbid: Swift.String? = nil,
                name: Swift.String
            ) {
                self.deezerId = deezerId
                self.mbid = mbid
                self.name = name
            }
            public enum CodingKeys: String, CodingKey {
                case deezerId = "deezer_id"
                case mbid
                case name
            }
        }
        public struct FeaturedArtistRequest: Codable, Hashable, Sendable {
            public var deezerId: Swift.Int?
            public var mbid: Swift.String?
            public var name: Swift.String?
            public init(
                deezerId: Swift.Int? = nil,
                mbid: Swift.String? = nil,
                name: Swift.String? = nil
            ) {
                self.deezerId = deezerId
                self.mbid = mbid
                self.name = name
            }
            public enum CodingKeys: String, CodingKey {
                case deezerId = "deezer_id"
                case mbid
                case name
            }
        }
        @frozen public enum FeaturedRoleName: String, Codable, Hashable, Sendable, CaseIterable {
            case featured = "featured"
        }
        public struct FindResponse: Codable, Hashable, Sendable {
            public var query: Swift.String
            public var searchId: Swift.String
            public var sections: [Components.Schemas.FindSectionDTO]
            public var topResult: Components.Schemas.FoundItemDTO?
            public init(
                query: Swift.String,
                searchId: Swift.String,
                sections: [Components.Schemas.FindSectionDTO],
                topResult: Components.Schemas.FoundItemDTO? = nil
            ) {
                self.query = query
                self.searchId = searchId
                self.sections = sections
                self.topResult = topResult
            }
            public enum CodingKeys: String, CodingKey {
                case query
                case searchId = "search_id"
                case sections
                case topResult = "top_result"
            }
        }
        public struct FindSectionDTO: Codable, Hashable, Sendable {
            public var hasMore: Swift.Bool
            public var items: [Components.Schemas.FoundItemDTO]
            public var kind: Components.Schemas.ResultKindName
            public init(
                hasMore: Swift.Bool,
                items: [Components.Schemas.FoundItemDTO],
                kind: Components.Schemas.ResultKindName
            ) {
                self.hasMore = hasMore
                self.items = items
                self.kind = kind
            }
            public enum CodingKeys: String, CodingKey {
                case hasMore = "has_more"
                case items
                case kind
            }
        }
        public struct FoundItemDTO: Codable, Hashable, Sendable {
            public var album: Swift.String?
            public var artists: [Swift.String]
            public var durationSeconds: Swift.Int?
            public var explicit: Swift.Bool
            public var favoriteKey: Swift.String
            public var identityKey: Swift.String
            public var imageUrl: Swift.String?
            public var kind: Components.Schemas.ResultKindName
            public var owned: Components.Schemas.OwnedTrackDTO?
            public var sources: [Components.Schemas.ProviderLink]
            public var title: Swift.String
            public var year: Swift.Int?
            public init(
                album: Swift.String? = nil,
                artists: [Swift.String],
                durationSeconds: Swift.Int? = nil,
                explicit: Swift.Bool,
                favoriteKey: Swift.String,
                identityKey: Swift.String,
                imageUrl: Swift.String? = nil,
                kind: Components.Schemas.ResultKindName,
                owned: Components.Schemas.OwnedTrackDTO? = nil,
                sources: [Components.Schemas.ProviderLink],
                title: Swift.String,
                year: Swift.Int? = nil
            ) {
                self.album = album
                self.artists = artists
                self.durationSeconds = durationSeconds
                self.explicit = explicit
                self.favoriteKey = favoriteKey
                self.identityKey = identityKey
                self.imageUrl = imageUrl
                self.kind = kind
                self.owned = owned
                self.sources = sources
                self.title = title
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case album
                case artists
                case durationSeconds = "duration_seconds"
                case explicit
                case favoriteKey = "favorite_key"
                case identityKey = "identity_key"
                case imageUrl = "image_url"
                case kind
                case owned
                case sources
                case title
                case year
            }
        }
        public struct IdentityBody: Codable, Hashable, Sendable {
            public var createdAt: Foundation.Date?
            public var email: Swift.String?
            public var id: Swift.String
            public var identityData: Components.Schemas.MetadataBody?
            public var identityId: Swift.String?
            public var lastSignInAt: Foundation.Date?
            public var provider: Components.Schemas.IdentityProviderName
            public var updatedAt: Foundation.Date?
            public var userId: Swift.String?
            public init(
                createdAt: Foundation.Date? = nil,
                email: Swift.String? = nil,
                id: Swift.String,
                identityData: Components.Schemas.MetadataBody? = nil,
                identityId: Swift.String? = nil,
                lastSignInAt: Foundation.Date? = nil,
                provider: Components.Schemas.IdentityProviderName,
                updatedAt: Foundation.Date? = nil,
                userId: Swift.String? = nil
            ) {
                self.createdAt = createdAt
                self.email = email
                self.id = id
                self.identityData = identityData
                self.identityId = identityId
                self.lastSignInAt = lastSignInAt
                self.provider = provider
                self.updatedAt = updatedAt
                self.userId = userId
            }
            public enum CodingKeys: String, CodingKey {
                case createdAt = "created_at"
                case email
                case id
                case identityData = "identity_data"
                case identityId = "identity_id"
                case lastSignInAt = "last_sign_in_at"
                case provider
                case updatedAt = "updated_at"
                case userId = "user_id"
            }
        }
        @frozen public enum IdentityProviderName: String, Codable, Hashable, Sendable, CaseIterable {
            case email = "email"
            case google = "google"
        }
        @frozen public enum Kind: String, Codable, Hashable, Sendable, CaseIterable {
            case invalidCredentials = "invalid_credentials"
            case emailNotConfirmed = "email_not_confirmed"
            case userAlreadyExists = "user_already_exists"
            case weakPassword = "weak_password"
            case validationFailed = "validation_failed"
            case badJson = "bad_json"
            case signupDisabled = "signup_disabled"
            case refreshTokenNotFound = "refresh_token_not_found"
            case refreshTokenAlreadyUsed = "refresh_token_already_used"
            case sessionExpired = "session_expired"
            case sessionNotFound = "session_not_found"
            case flowStateNotFound = "flow_state_not_found"
            case flowStateExpired = "flow_state_expired"
            case badCodeVerifier = "bad_code_verifier"
            case otpExpired = "otp_expired"
            case userNotFound = "user_not_found"
            case userBanned = "user_banned"
            case overRequestRateLimit = "over_request_rate_limit"
            case overEmailSendRateLimit = "over_email_send_rate_limit"
            case badJwt = "bad_jwt"
            case noAuthorization = "no_authorization"
            case samePassword = "same_password"
            case insufficientAal = "insufficient_aal"
            case badOauthState = "bad_oauth_state"
            case badOauthCallback = "bad_oauth_callback"
            case oauthProviderNotSupported = "oauth_provider_not_supported"
            case emailExists = "email_exists"
            case unexpectedFailure = "unexpected_failure"
            case providerEmailNeedsVerification = "provider_email_needs_verification"
        }
        public struct ListAlbumsResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.AlbumGroupDTO]
            public var total: Swift.Int
            public init(
                items: [Components.Schemas.AlbumGroupDTO],
                total: Swift.Int
            ) {
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case total
            }
        }
        public struct ListArtistsResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.ArtistGroupDTO]
            public var total: Swift.Int
            public init(
                items: [Components.Schemas.ArtistGroupDTO],
                total: Swift.Int
            ) {
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case total
            }
        }
        public struct ListFeaturingResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.TrackDTO]
            public var total: Swift.Int
            public init(
                items: [Components.Schemas.TrackDTO],
                total: Swift.Int
            ) {
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case total
            }
        }
        public struct ListPlaylistsResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.PlaylistResponse]
            public var total: Swift.Int
            public init(
                items: [Components.Schemas.PlaylistResponse],
                total: Swift.Int
            ) {
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case total
            }
        }
        public struct ListTracksResponse: Codable, Hashable, Sendable {
            public var hasMore: Swift.Bool
            public var items: [Components.Schemas.TrackDTO]
            public var limit: Swift.Int
            public var offset: Swift.Int
            public var total: Swift.Int
            public init(
                hasMore: Swift.Bool,
                items: [Components.Schemas.TrackDTO],
                limit: Swift.Int,
                offset: Swift.Int,
                total: Swift.Int
            ) {
                self.hasMore = hasMore
                self.items = items
                self.limit = limit
                self.offset = offset
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case hasMore = "has_more"
                case items
                case limit
                case offset
                case total
            }
        }
        public struct LyricsResponseDTO: Codable, Hashable, Sendable {
            public var copyright: Swift.String
            public var degraded: Swift.Bool
            public var plain: Swift.String
            public var syncedLines: [Components.Schemas.SyncedLineDTO]
            public var writers: [Swift.String]
            public init(
                copyright: Swift.String,
                degraded: Swift.Bool,
                plain: Swift.String,
                syncedLines: [Components.Schemas.SyncedLineDTO],
                writers: [Swift.String]
            ) {
                self.copyright = copyright
                self.degraded = degraded
                self.plain = plain
                self.syncedLines = syncedLines
                self.writers = writers
            }
            public enum CodingKeys: String, CodingKey {
                case copyright
                case degraded
                case plain
                case syncedLines = "synced_lines"
                case writers
            }
        }
        public struct MetadataBody: Codable, Hashable, Sendable {
            public var additionalProperties: OpenAPIRuntime.OpenAPIObjectContainer
            public init(additionalProperties: OpenAPIRuntime.OpenAPIObjectContainer = .init()) {
                self.additionalProperties = additionalProperties
            }
            public init(from decoder: any Swift.Decoder) throws {
                additionalProperties = try decoder.decodeAdditionalProperties(knownKeys: [])
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                try encoder.encodeAdditionalProperties(additionalProperties)
            }
        }
        public struct OwnedTrackDTO: Codable, Hashable, Sendable {
            public var status: Components.Schemas.AcquisitionStatusName
            public var trackId: Swift.String
            public init(
                status: Components.Schemas.AcquisitionStatusName,
                trackId: Swift.String
            ) {
                self.status = status
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case status
                case trackId = "track_id"
            }
        }
        public struct PlaylistCreated: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var name: Swift.String
            public var playlistId: Swift.String
            public init(
                correlationId: Swift.String? = nil,
                name: Swift.String,
                playlistId: Swift.String
            ) {
                self.correlationId = correlationId
                self.name = name
                self.playlistId = playlistId
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case name
                case playlistId = "playlist_id"
            }
        }
        public struct PlaylistCreatedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.PlaylistCreated
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case playlistCreated = "playlist_created"
            }
            public var event: Components.Schemas.PlaylistCreatedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.PlaylistCreated,
                event: Components.Schemas.PlaylistCreatedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct PlaylistDeleted: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var playlistId: Swift.String
            public init(
                correlationId: Swift.String? = nil,
                playlistId: Swift.String
            ) {
                self.correlationId = correlationId
                self.playlistId = playlistId
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case playlistId = "playlist_id"
            }
        }
        public struct PlaylistDeletedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.PlaylistDeleted
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case playlistDeleted = "playlist_deleted"
            }
            public var event: Components.Schemas.PlaylistDeletedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.PlaylistDeleted,
                event: Components.Schemas.PlaylistDeletedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct PlaylistDetailResponse: Codable, Hashable, Sendable {
            public var createdAt: Foundation.Date
            public var id: Components.Schemas.Uuid
            public var name: Swift.String
            public var previewArtworkUrls: [Swift.String]
            public var totalDurationSeconds: Swift.Double
            public var trackCount: Swift.Int
            public var tracks: [Components.Schemas.TrackDTO]
            public var updatedAt: Foundation.Date
            public init(
                createdAt: Foundation.Date,
                id: Components.Schemas.Uuid,
                name: Swift.String,
                previewArtworkUrls: [Swift.String],
                totalDurationSeconds: Swift.Double,
                trackCount: Swift.Int,
                tracks: [Components.Schemas.TrackDTO],
                updatedAt: Foundation.Date
            ) {
                self.createdAt = createdAt
                self.id = id
                self.name = name
                self.previewArtworkUrls = previewArtworkUrls
                self.totalDurationSeconds = totalDurationSeconds
                self.trackCount = trackCount
                self.tracks = tracks
                self.updatedAt = updatedAt
            }
            public enum CodingKeys: String, CodingKey {
                case createdAt = "created_at"
                case id
                case name
                case previewArtworkUrls = "preview_artwork_urls"
                case totalDurationSeconds = "total_duration_seconds"
                case trackCount = "track_count"
                case tracks
                case updatedAt = "updated_at"
            }
        }
        public struct PlaylistRenamed: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var name: Swift.String
            public var playlistId: Swift.String
            public init(
                correlationId: Swift.String? = nil,
                name: Swift.String,
                playlistId: Swift.String
            ) {
                self.correlationId = correlationId
                self.name = name
                self.playlistId = playlistId
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case name
                case playlistId = "playlist_id"
            }
        }
        public struct PlaylistRenamedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.PlaylistRenamed
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case playlistRenamed = "playlist_renamed"
            }
            public var event: Components.Schemas.PlaylistRenamedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.PlaylistRenamed,
                event: Components.Schemas.PlaylistRenamedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct PlaylistReordered: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var playlistId: Swift.String
            public var trackIds: [Swift.String]
            public init(
                correlationId: Swift.String? = nil,
                playlistId: Swift.String,
                trackIds: [Swift.String]
            ) {
                self.correlationId = correlationId
                self.playlistId = playlistId
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case playlistId = "playlist_id"
                case trackIds = "track_ids"
            }
        }
        public struct PlaylistReorderedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.PlaylistReordered
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case playlistReordered = "playlist_reordered"
            }
            public var event: Components.Schemas.PlaylistReorderedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.PlaylistReordered,
                event: Components.Schemas.PlaylistReorderedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct PlaylistResponse: Codable, Hashable, Sendable {
            public var createdAt: Foundation.Date
            public var id: Components.Schemas.Uuid
            public var name: Swift.String
            public var previewArtworkUrls: [Swift.String]
            public var trackCount: Swift.Int
            public var updatedAt: Foundation.Date
            public init(
                createdAt: Foundation.Date,
                id: Components.Schemas.Uuid,
                name: Swift.String,
                previewArtworkUrls: [Swift.String],
                trackCount: Swift.Int,
                updatedAt: Foundation.Date
            ) {
                self.createdAt = createdAt
                self.id = id
                self.name = name
                self.previewArtworkUrls = previewArtworkUrls
                self.trackCount = trackCount
                self.updatedAt = updatedAt
            }
            public enum CodingKeys: String, CodingKey {
                case createdAt = "created_at"
                case id
                case name
                case previewArtworkUrls = "preview_artwork_urls"
                case trackCount = "track_count"
                case updatedAt = "updated_at"
            }
        }
        public struct Problem: Codable, Hashable, Sendable {
            @frozen public enum CodePayload: String, Codable, Hashable, Sendable, CaseIterable {
                case _internal = "internal"
                case request_invalidId = "request.invalid_id"
                case request_invalidBody = "request.invalid_body"
                case request_tooLarge = "request.too_large"
                case request_timeout = "request.timeout"
                case service_unavailable = "service.unavailable"
                case auth_throttled = "auth.throttled"
                case auth_unavailable = "auth.unavailable"
                case auth_tokenInvalid = "auth.token_invalid"
                case auth_tokenMissing = "auth.token_missing"
                case auth_tokenMalformed = "auth.token_malformed"
                case auth_tokenSignatureInvalid = "auth.token_signature_invalid"
                case auth_tokenExpired = "auth.token_expired"
                case auth_tokenRevoked = "auth.token_revoked"
                case auth_tokenClaimMissingExp = "auth.token_claim_missing_exp"
                case auth_tokenClaimInvalidIss = "auth.token_claim_invalid_iss"
                case auth_tokenClaimInvalidAud = "auth.token_claim_invalid_aud"
                case auth_tokenClaimInvalidSub = "auth.token_claim_invalid_sub"
                case auth_tokenClaimInvalidIat = "auth.token_claim_invalid_iat"
                case authFailure_invalidBody = "auth_failure.invalid_body"
                case eventstream_streamingUnsupported = "eventstream.streaming_unsupported"
                case eventstream_tooManyStreams = "eventstream.too_many_streams"
                case observe_principalRequired = "observe.principal_required"
                case observe_invalidGroupBy = "observe.invalid_group_by"
                case observe_invalidWindowDays = "observe.invalid_window_days"
                case observe_discographyQualityTimeout = "observe.discography_quality_timeout"
                case observe_eventFeedUnavailable = "observe.event_feed_unavailable"
                case observe_streamSubscriberLimit = "observe.stream_subscriber_limit"
                case observe_streamingUnsupported = "observe.streaming_unsupported"
                case observe_streamUnavailable = "observe.stream_unavailable"
                case catalog_trackNotFound = "catalog.track_not_found"
                case library_trackNotFound = "library.track_not_found"
                case catalog_playlistNotFound = "catalog.playlist_not_found"
                case library_playlistNotFound = "library.playlist_not_found"
                case catalog_audioNotAvailable = "catalog.audio_not_available"
                case library_audioNotAvailable = "library.audio_not_available"
                case catalog_audioTemporarilyUnavailable = "catalog.audio_temporarily_unavailable"
                case library_audioTemporarilyUnavailable = "library.audio_temporarily_unavailable"
                case catalog_temporarilyUnavailable = "catalog.temporarily_unavailable"
                case library_temporarilyUnavailable = "library.temporarily_unavailable"
                case catalog_audioOrphaned = "catalog.audio_orphaned"
                case library_audioOrphaned = "library.audio_orphaned"
                case catalog_trackAlreadyInPlaylist = "catalog.track_already_in_playlist"
                case library_trackAlreadyInPlaylist = "library.track_already_in_playlist"
                case catalog_trackIdsRequired = "catalog.track_ids_required"
                case library_trackIdsRequired = "library.track_ids_required"
                case catalog_batchTooLarge = "catalog.batch_too_large"
                case library_batchTooLarge = "library.batch_too_large"
                case catalog_invalidTrackId = "catalog.invalid_track_id"
                case library_invalidTrackId = "library.invalid_track_id"
                case catalog_featuredArtistKeyRequired = "catalog.featured_artist_key_required"
                case library_featuredArtistKeyRequired = "library.featured_artist_key_required"
                case catalog_invalidDeezerId = "catalog.invalid_deezer_id"
                case library_invalidDeezerId = "library.invalid_deezer_id"
                case catalog_playlistFull = "catalog.playlist_full"
                case library_playlistFull = "library.playlist_full"
                case catalog_tooManyPlaylists = "catalog.too_many_playlists"
                case library_tooManyPlaylists = "library.too_many_playlists"
                case catalog_libraryFull = "catalog.library_full"
                case library_libraryFull = "library.library_full"
                case catalog_backfillCoolingDown = "catalog.backfill_cooling_down"
                case library_backfillCoolingDown = "library.backfill_cooling_down"
                case catalog_backfillInProgress = "catalog.backfill_in_progress"
                case library_backfillInProgress = "library.backfill_in_progress"
                case catalog_audioRateLimited = "catalog.audio_rate_limited"
                case library_audioRateLimited = "library.audio_rate_limited"
                case catalog_writeRateLimited = "catalog.write_rate_limited"
                case library_writeRateLimited = "library.write_rate_limited"
                case catalog_validationError = "catalog.validation_error"
                case library_validationError = "library.validation_error"
                case discovery_rateLimited = "discovery.rate_limited"
                case search_rateLimited = "search.rate_limited"
                case discovery_invalidFavorite = "discovery.invalid_favorite"
                case search_invalidFavorite = "search.invalid_favorite"
                case discovery_favoritesFull = "discovery.favorites_full"
                case search_favoritesFull = "search.favorites_full"
                case discovery_invalidEvent = "discovery.invalid_event"
                case search_invalidEvent = "search.invalid_event"
                case discovery_invalidBody = "discovery.invalid_body"
                case search_invalidBody = "search.invalid_body"
                case discovery_invalidEventType = "discovery.invalid_event_type"
                case search_invalidEventType = "search.invalid_event_type"
                case discovery_invalidKind = "discovery.invalid_kind"
                case search_invalidKind = "search.invalid_kind"
                case discovery_invalidParam = "discovery.invalid_param"
                case search_invalidParam = "search.invalid_param"
                case discovery_invalidProvider = "discovery.invalid_provider"
                case search_invalidProvider = "search.invalid_provider"
                case discovery_qRequired = "discovery.q_required"
                case search_qRequired = "search.q_required"
                case discovery_allProvidersFailed = "discovery.all_providers_failed"
                case search_allProvidersFailed = "search.all_providers_failed"
                case discovery_contentUnserved = "discovery.content_unserved"
                case search_contentUnserved = "search.content_unserved"
                case discovery_providerTimeout = "discovery.provider_timeout"
                case search_providerTimeout = "search.provider_timeout"
                case discovery_providerRateLimited = "discovery.provider_rate_limited"
                case search_providerRateLimited = "search.provider_rate_limited"
                case discovery_providerCircuitOpen = "discovery.provider_circuit_open"
                case search_providerCircuitOpen = "search.provider_circuit_open"
                case enrichmentUnavailable = "enrichment_unavailable"
                case discovery_providerError = "discovery.provider_error"
                case search_providerError = "search.provider_error"
                case playback_rateLimited = "playback.rate_limited"
                case playback_unavailable = "playback.unavailable"
                case playback_staleQueueWrite = "playback.stale_queue_write"
                case playback_queuePositionMismatch = "playback.queue_position_mismatch"
                case playback_positionMsNegative = "playback.position_ms_negative"
                case playback_queueTooLong = "playback.queue_too_long"
                case playback_stringTooLong = "playback.string_too_long"
                case playback_stringContainsNul = "playback.string_contains_nul"
                case playback_currentIdxOutOfRange = "playback.current_idx_out_of_range"
                case playback_currentTrackIdMissing = "playback.current_track_id_missing"
                case playback_unknownRepeatMode = "playback.unknown_repeat_mode"
                case playback_unknownSourceKind = "playback.unknown_source_kind"
                case playback_unrecognizedSourceId = "playback.unrecognized_source_id"
                case playback_malformedTrackId = "playback.malformed_track_id"
                case playback_naturalOrderMismatch = "playback.natural_order_mismatch"
                case playback_invalidLyricsQuery = "playback.invalid_lyrics_query"
                case playback_lyricsRateLimited = "playback.lyrics_rate_limited"
                case acquisition_retryNotFailed = "acquisition.retry_not_failed"
                case download_retryNotFailed = "download.retry_not_failed"
                case acquisition_cooldownActive = "acquisition.cooldown_active"
                case download_cooldownActive = "download.cooldown_active"
                case acquisition_reacquireNotReady = "acquisition.reacquire_not_ready"
                case download_reacquireNotReady = "download.reacquire_not_ready"
                case acquisition_jobInFlight = "acquisition.job_in_flight"
                case download_jobInFlight = "download.job_in_flight"
                case acquisition_shuttingDown = "acquisition.shutting_down"
                case download_shuttingDown = "download.shutting_down"
                case acquisition_paused = "acquisition.paused"
                case download_paused = "download.paused"
                case acquisition_rateLimited = "acquisition.rate_limited"
                case download_rateLimited = "download.rate_limited"
            }
            public var code: Components.Schemas.Problem.CodePayload
            public var detail: Swift.String
            public var instance: Swift.String?
            public var status: Swift.Int
            public var title: Swift.String
            public var _type: Swift.String
            public init(
                code: Components.Schemas.Problem.CodePayload,
                detail: Swift.String,
                instance: Swift.String? = nil,
                status: Swift.Int,
                title: Swift.String,
                _type: Swift.String
            ) {
                self.code = code
                self.detail = detail
                self.instance = instance
                self.status = status
                self.title = title
                self._type = _type
            }
            public enum CodingKeys: String, CodingKey {
                case code
                case detail
                case instance
                case status
                case title
                case _type = "type"
            }
        }
        @frozen public enum Provider: String, Codable, Hashable, Sendable, CaseIterable {
            case unknown = "unknown"
            case deezer = "deezer"
            case musicbrainz = "musicbrainz"
            case soundcloud = "soundcloud"
            case itunes = "itunes"
            case theaudiodb = "theaudiodb"
            case discogs = "discogs"
            case youtube = "youtube"
            case applemusic = "applemusic"
            case spotify = "spotify"
            case wikidata = "wikidata"
            case coverartarchive = "coverartarchive"
            case fanart = "fanart"
            case genius = "genius"
            case ytmusic = "ytmusic"
        }
        public struct ProviderLink: Codable, Hashable, Sendable {
            public var externalId: Swift.String
            public var provider: Components.Schemas.Provider
            public var url: Swift.String
            public init(
                externalId: Swift.String,
                provider: Components.Schemas.Provider,
                url: Swift.String
            ) {
                self.externalId = externalId
                self.provider = provider
                self.url = url
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case provider
                case url
            }
        }
        public struct ProviderStatusDTO: Codable, Hashable, Sendable {
            public var latencyMs: Swift.Int
            public var provider: Components.Schemas.Provider
            public var resultCount: Swift.Int
            public var status: Components.Schemas.ProviderStatusName
            public init(
                latencyMs: Swift.Int,
                provider: Components.Schemas.Provider,
                resultCount: Swift.Int,
                status: Components.Schemas.ProviderStatusName
            ) {
                self.latencyMs = latencyMs
                self.provider = provider
                self.resultCount = resultCount
                self.status = status
            }
            public enum CodingKeys: String, CodingKey {
                case latencyMs = "latency_ms"
                case provider
                case resultCount = "result_count"
                case status
            }
        }
        @frozen public enum ProviderStatusName: String, Codable, Hashable, Sendable, CaseIterable {
            case ok = "ok"
            case timeout = "timeout"
            case error = "error"
            case rateLimited = "rate_limited"
            case circuitOpen = "circuit_open"
            case pending = "pending"
        }
        @frozen public enum QueueSourceDTO: Codable, Hashable, Sendable {
            case library(Components.Schemas.QueueSourceLibraryDTO)
            case playlist(Components.Schemas.QueueSourcePlaylistDTO)
            case search(Components.Schemas.QueueSourceSearchDTO)
            public enum CodingKeys: String, CodingKey {
                case kind
            }
            public init(from decoder: any Swift.Decoder) throws {
                let container = try decoder.container(keyedBy: CodingKeys.self)
                let discriminator = try container.decode(
                    Swift.String.self,
                    forKey: .kind
                )
                switch discriminator {
                case "library":
                    self = .library(try .init(from: decoder))
                case "playlist":
                    self = .playlist(try .init(from: decoder))
                case "search":
                    self = .search(try .init(from: decoder))
                default:
                    throw Swift.DecodingError.unknownOneOfDiscriminator(
                        discriminatorKey: CodingKeys.kind,
                        discriminatorValue: discriminator,
                        codingPath: decoder.codingPath
                    )
                }
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                switch self {
                case let .library(value):
                    try value.encode(to: encoder)
                case let .playlist(value):
                    try value.encode(to: encoder)
                case let .search(value):
                    try value.encode(to: encoder)
                }
            }
        }
        @frozen public enum QueueSourceKind: String, Codable, Hashable, Sendable, CaseIterable {
            case library = "library"
            case playlist = "playlist"
            case search = "search"
        }
        public struct QueueSourceLibraryDTO: Codable, Hashable, Sendable {
            @frozen public enum KindPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case library = "library"
            }
            public var kind: Components.Schemas.QueueSourceLibraryDTO.KindPayload
            public init(kind: Components.Schemas.QueueSourceLibraryDTO.KindPayload) {
                self.kind = kind
            }
            public enum CodingKeys: String, CodingKey {
                case kind
            }
        }
        public struct QueueSourcePlaylistDTO: Codable, Hashable, Sendable {
            @frozen public enum KindPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case playlist = "playlist"
            }
            public var kind: Components.Schemas.QueueSourcePlaylistDTO.KindPayload
            public var name: Swift.String?
            public var playlistId: Swift.String
            public init(
                kind: Components.Schemas.QueueSourcePlaylistDTO.KindPayload,
                name: Swift.String? = nil,
                playlistId: Swift.String
            ) {
                self.kind = kind
                self.name = name
                self.playlistId = playlistId
            }
            public enum CodingKeys: String, CodingKey {
                case kind
                case name
                case playlistId = "playlist_id"
            }
        }
        public struct QueueSourceRequest: Codable, Hashable, Sendable {
            public var kind: Components.Schemas.QueueSourceKind
            public var name: Swift.String?
            public var playlistId: Swift.String?
            public var query: Swift.String?
            public init(
                kind: Components.Schemas.QueueSourceKind,
                name: Swift.String? = nil,
                playlistId: Swift.String? = nil,
                query: Swift.String? = nil
            ) {
                self.kind = kind
                self.name = name
                self.playlistId = playlistId
                self.query = query
            }
            public enum CodingKeys: String, CodingKey {
                case kind
                case name
                case playlistId = "playlist_id"
                case query
            }
        }
        public struct QueueSourceSearchDTO: Codable, Hashable, Sendable {
            @frozen public enum KindPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case search = "search"
            }
            public var kind: Components.Schemas.QueueSourceSearchDTO.KindPayload
            public var query: Swift.String?
            public init(
                kind: Components.Schemas.QueueSourceSearchDTO.KindPayload,
                query: Swift.String? = nil
            ) {
                self.kind = kind
                self.query = query
            }
            public enum CodingKeys: String, CodingKey {
                case kind
                case query
            }
        }
        public struct QueueStateResponse: Codable, Hashable, Sendable {
            public var currentIndex: Swift.Int
            public var currentTrack: Components.Schemas.CurrentTrackResponse?
            public var currentTrackUnavailable: Swift.Bool?
            public var naturalOrder: [Swift.String]
            public var positionMs: Swift.Int
            public var repeatMode: Components.Schemas.RepeatModeName
            public var shuffled: Swift.Bool
            public var source: Components.Schemas.QueueSourceDTO?
            public var sourceId: Swift.String?
            public var trackIds: [Swift.String]
            public init(
                currentIndex: Swift.Int,
                currentTrack: Components.Schemas.CurrentTrackResponse? = nil,
                currentTrackUnavailable: Swift.Bool? = nil,
                naturalOrder: [Swift.String],
                positionMs: Swift.Int,
                repeatMode: Components.Schemas.RepeatModeName,
                shuffled: Swift.Bool,
                source: Components.Schemas.QueueSourceDTO? = nil,
                sourceId: Swift.String? = nil,
                trackIds: [Swift.String]
            ) {
                self.currentIndex = currentIndex
                self.currentTrack = currentTrack
                self.currentTrackUnavailable = currentTrackUnavailable
                self.naturalOrder = naturalOrder
                self.positionMs = positionMs
                self.repeatMode = repeatMode
                self.shuffled = shuffled
                self.source = source
                self.sourceId = sourceId
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case currentIndex = "current_index"
                case currentTrack = "current_track"
                case currentTrackUnavailable = "current_track_unavailable"
                case naturalOrder = "natural_order"
                case positionMs = "position_ms"
                case repeatMode = "repeat_mode"
                case shuffled
                case source
                case sourceId = "source_id"
                case trackIds = "track_ids"
            }
        }
        public struct RecordSearchHistoryRequest: Codable, Hashable, Sendable {
            public var query: Swift.String?
            public init(query: Swift.String? = nil) {
                self.query = query
            }
            public enum CodingKeys: String, CodingKey {
                case query
            }
        }
        @frozen public enum RecordType: String, Codable, Hashable, Sendable, CaseIterable {
            case _empty_ = ""
            case album = "album"
            case single = "single"
            case ep = "ep"
            case compilation = "compilation"
        }
        public struct RecoverRequest: Codable, Hashable, Sendable {
            public var codeChallenge: Swift.String?
            public var codeChallengeMethod: Swift.String?
            public var email: Swift.String?
            public init(
                codeChallenge: Swift.String? = nil,
                codeChallengeMethod: Swift.String? = nil,
                email: Swift.String? = nil
            ) {
                self.codeChallenge = codeChallenge
                self.codeChallengeMethod = codeChallengeMethod
                self.email = email
            }
            public enum CodingKeys: String, CodingKey {
                case codeChallenge = "code_challenge"
                case codeChallengeMethod = "code_challenge_method"
                case email
            }
        }
        public struct RelatedGroupDTO: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.SearchResultDTO]
            public var relatedTo: Swift.String
            public var relationship: Components.Schemas.RelationshipKind
            public init(
                items: [Components.Schemas.SearchResultDTO],
                relatedTo: Swift.String,
                relationship: Components.Schemas.RelationshipKind
            ) {
                self.items = items
                self.relatedTo = relatedTo
                self.relationship = relationship
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case relatedTo = "related_to"
                case relationship
            }
        }
        @frozen public enum RelationshipKind: String, Codable, Hashable, Sendable, CaseIterable {
            case libraryMatches = "library_matches"
            case albumTracks = "album_tracks"
            case artistAlbums = "artist_albums"
        }
        public struct RemoveTracksFromPlaylistRequest: Codable, Hashable, Sendable {
            public var trackIds: [Components.Schemas.Uuid]?
            public init(trackIds: [Components.Schemas.Uuid]? = nil) {
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case trackIds = "track_ids"
            }
        }
        public struct RemoveTracksFromPlaylistResponse: Codable, Hashable, Sendable {
            public var removed: Swift.Int
            public init(removed: Swift.Int) {
                self.removed = removed
            }
            public enum CodingKeys: String, CodingKey {
                case removed
            }
        }
        public struct RenamePlaylistRequest: Codable, Hashable, Sendable {
            public var name: Swift.String?
            public init(name: Swift.String? = nil) {
                self.name = name
            }
            public enum CodingKeys: String, CodingKey {
                case name
            }
        }
        public struct ReorderTracksRequest: Codable, Hashable, Sendable {
            public var trackIds: [Components.Schemas.Uuid]?
            public init(trackIds: [Components.Schemas.Uuid]? = nil) {
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case trackIds = "track_ids"
            }
        }
        @frozen public enum RepeatModeName: String, Codable, Hashable, Sendable, CaseIterable {
            case off = "off"
            case all = "all"
            case one = "one"
        }
        @frozen public enum ResolutionTierName: String, Codable, Hashable, Sendable, CaseIterable {
            case none = "none"
            case isrc = "isrc"
            case upc = "upc"
            case mbid = "mbid"
            case bridge = "bridge"
        }
        public struct ResolveAudioURLsRequest: Codable, Hashable, Sendable {
            public var trackIds: [Swift.String]?
            public init(trackIds: [Swift.String]? = nil) {
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case trackIds = "track_ids"
            }
        }
        public struct ResolveAudioURLsResponse: Codable, Hashable, Sendable {
            public var prefetchEnabled: Swift.Bool
            public var urls: [Components.Schemas.AudioURLDTO]
            public init(
                prefetchEnabled: Swift.Bool,
                urls: [Components.Schemas.AudioURLDTO]
            ) {
                self.prefetchEnabled = prefetchEnabled
                self.urls = urls
            }
            public enum CodingKeys: String, CodingKey {
                case prefetchEnabled = "prefetch_enabled"
                case urls
            }
        }
        @frozen public enum ResultKindName: String, Codable, Hashable, Sendable, CaseIterable {
            case unknown = "unknown"
            case artist = "artist"
            case album = "album"
            case track = "track"
            case playlist = "playlist"
        }
        public struct ResultSectionDTO: Codable, Hashable, Sendable {
            public var hasMore: Swift.Bool
            public var items: [Components.Schemas.SearchResultDTO]
            public var kind: Components.Schemas.ResultKindName
            public init(
                hasMore: Swift.Bool,
                items: [Components.Schemas.SearchResultDTO],
                kind: Components.Schemas.ResultKindName
            ) {
                self.hasMore = hasMore
                self.items = items
                self.kind = kind
            }
            public enum CodingKeys: String, CodingKey {
                case hasMore = "has_more"
                case items
                case kind
            }
        }
        public typealias ResyncData = OpenAPIRuntime.OpenAPIObjectContainer
        public struct ResyncFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.ResyncData
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case resync = "resync"
            }
            public var event: Components.Schemas.ResyncFrame.EventPayload
            public init(
                data: Components.Schemas.ResyncData,
                event: Components.Schemas.ResyncFrame.EventPayload
            ) {
                self.data = data
                self.event = event
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
            }
        }
        public struct RunningDownloadResponse: Codable, Hashable, Sendable {
            public var artist: Swift.String
            public var stage: Components.Schemas.AcquisitionStage?
            public var title: Swift.String
            public var trackId: Components.Schemas.Uuid
            public init(
                artist: Swift.String,
                stage: Components.Schemas.AcquisitionStage? = nil,
                title: Swift.String,
                trackId: Components.Schemas.Uuid
            ) {
                self.artist = artist
                self.stage = stage
                self.title = title
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case artist
                case stage
                case title
                case trackId = "track_id"
            }
        }
        public struct RunningDownloadsResponse: Codable, Hashable, Sendable {
            public var hasMore: Swift.Bool
            public var items: [Components.Schemas.RunningDownloadResponse]
            public var total: Swift.Int
            public init(
                hasMore: Swift.Bool,
                items: [Components.Schemas.RunningDownloadResponse],
                total: Swift.Int
            ) {
                self.hasMore = hasMore
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case hasMore = "has_more"
                case items
                case total
            }
        }
        public struct SaveQueuePositionRequest: Codable, Hashable, Sendable {
            public var currentIndex: Swift.Int?
            public var currentTrackId: Swift.String?
            public var positionMs: Swift.Int?
            public init(
                currentIndex: Swift.Int? = nil,
                currentTrackId: Swift.String? = nil,
                positionMs: Swift.Int? = nil
            ) {
                self.currentIndex = currentIndex
                self.currentTrackId = currentTrackId
                self.positionMs = positionMs
            }
            public enum CodingKeys: String, CodingKey {
                case currentIndex = "current_index"
                case currentTrackId = "current_track_id"
                case positionMs = "position_ms"
            }
        }
        public struct SaveQueueRequest: Codable, Hashable, Sendable {
            public var currentIndex: Swift.Int?
            public var naturalOrder: [Swift.String]?
            public var positionMs: Swift.Int?
            public var repeatMode: Swift.String?
            public var shuffled: Swift.Bool?
            public var source: Components.Schemas.QueueSourceRequest?
            public var sourceId: Swift.String?
            public var trackIds: [Swift.String]?
            public init(
                currentIndex: Swift.Int? = nil,
                naturalOrder: [Swift.String]? = nil,
                positionMs: Swift.Int? = nil,
                repeatMode: Swift.String? = nil,
                shuffled: Swift.Bool? = nil,
                source: Components.Schemas.QueueSourceRequest? = nil,
                sourceId: Swift.String? = nil,
                trackIds: [Swift.String]? = nil
            ) {
                self.currentIndex = currentIndex
                self.naturalOrder = naturalOrder
                self.positionMs = positionMs
                self.repeatMode = repeatMode
                self.shuffled = shuffled
                self.source = source
                self.sourceId = sourceId
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case currentIndex = "current_index"
                case naturalOrder = "natural_order"
                case positionMs = "position_ms"
                case repeatMode = "repeat_mode"
                case shuffled
                case source
                case sourceId = "source_id"
                case trackIds = "track_ids"
            }
        }
        public struct SearchFeaturedArtistDTO: Codable, Hashable, Sendable {
            public var deezerId: Swift.Int?
            public var mbid: Swift.String?
            public var name: Swift.String
            public var role: Components.Schemas.FeaturedRoleName
            public init(
                deezerId: Swift.Int? = nil,
                mbid: Swift.String? = nil,
                name: Swift.String,
                role: Components.Schemas.FeaturedRoleName
            ) {
                self.deezerId = deezerId
                self.mbid = mbid
                self.name = name
                self.role = role
            }
            public enum CodingKeys: String, CodingKey {
                case deezerId = "deezer_id"
                case mbid
                case name
                case role
            }
        }
        public struct SearchHistoryItemDTO: Codable, Hashable, Sendable {
            public var executedAt: Swift.String
            public var query: Swift.String
            public var queryNorm: Swift.String
            public init(
                executedAt: Swift.String,
                query: Swift.String,
                queryNorm: Swift.String
            ) {
                self.executedAt = executedAt
                self.query = query
                self.queryNorm = queryNorm
            }
            public enum CodingKeys: String, CodingKey {
                case executedAt = "executed_at"
                case query
                case queryNorm = "query_norm"
            }
        }
        public struct SearchHistoryResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.SearchHistoryItemDTO]
            public var total: Swift.Int
            public init(
                items: [Components.Schemas.SearchHistoryItemDTO],
                total: Swift.Int
            ) {
                self.items = items
                self.total = total
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case total
            }
        }
        public struct SearchResultDTO: Codable, Hashable, Sendable {
            public var artworkSource: Components.Schemas.Provider?
            public var confidence: Components.Schemas.ConfidenceName
            public var extras: Components.Schemas.ExtrasDTO
            public var favoriteKey: Swift.String
            public var identityKey: Swift.String?
            public var imageUrl: Swift.String?
            public var kind: Components.Schemas.ResultKindName
            public var resultSignature: Swift.String
            public var sources: [Components.Schemas.SourceRefDTO]
            public var subtitle: Swift.String?
            public var title: Swift.String
            public init(
                artworkSource: Components.Schemas.Provider? = nil,
                confidence: Components.Schemas.ConfidenceName,
                extras: Components.Schemas.ExtrasDTO,
                favoriteKey: Swift.String,
                identityKey: Swift.String? = nil,
                imageUrl: Swift.String? = nil,
                kind: Components.Schemas.ResultKindName,
                resultSignature: Swift.String,
                sources: [Components.Schemas.SourceRefDTO],
                subtitle: Swift.String? = nil,
                title: Swift.String
            ) {
                self.artworkSource = artworkSource
                self.confidence = confidence
                self.extras = extras
                self.favoriteKey = favoriteKey
                self.identityKey = identityKey
                self.imageUrl = imageUrl
                self.kind = kind
                self.resultSignature = resultSignature
                self.sources = sources
                self.subtitle = subtitle
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case artworkSource = "artwork_source"
                case confidence
                case extras
                case favoriteKey = "favorite_key"
                case identityKey = "identity_key"
                case imageUrl = "image_url"
                case kind
                case resultSignature = "result_signature"
                case sources
                case subtitle
                case title
            }
        }
        public struct SetTrackNumberRequest: Codable, Hashable, Sendable {
            public var trackNumber: Swift.Int?
            public init(trackNumber: Swift.Int? = nil) {
                self.trackNumber = trackNumber
            }
            public enum CodingKeys: String, CodingKey {
                case trackNumber = "track_number"
            }
        }
        public struct SignUpRequest: Codable, Hashable, Sendable {
            public var codeChallenge: Swift.String?
            public var codeChallengeMethod: Swift.String?
            public var email: Swift.String?
            public var password: Swift.String?
            public init(
                codeChallenge: Swift.String? = nil,
                codeChallengeMethod: Swift.String? = nil,
                email: Swift.String? = nil,
                password: Swift.String? = nil
            ) {
                self.codeChallenge = codeChallenge
                self.codeChallengeMethod = codeChallengeMethod
                self.email = email
                self.password = password
            }
            public enum CodingKeys: String, CodingKey {
                case codeChallenge = "code_challenge"
                case codeChallengeMethod = "code_challenge_method"
                case email
                case password
            }
        }
        @frozen public enum SignUpResponse: Codable, Hashable, Sendable {
            case TokenBody(Components.Schemas.TokenBody)
            case UserBody(Components.Schemas.UserBody)
            public init(from decoder: any Swift.Decoder) throws {
                var errors: [any Swift.Error] = []
                do {
                    self = .TokenBody(try .init(from: decoder))
                    return
                } catch {
                    errors.append(error)
                }
                do {
                    self = .UserBody(try .init(from: decoder))
                    return
                } catch {
                    errors.append(error)
                }
                throw Swift.DecodingError.failedToDecodeOneOfSchema(
                    type: Self.self,
                    codingPath: decoder.codingPath,
                    errors: errors
                )
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                switch self {
                case let .TokenBody(value):
                    try value.encode(to: encoder)
                case let .UserBody(value):
                    try value.encode(to: encoder)
                }
            }
        }
        public struct SourceRefDTO: Codable, Hashable, Sendable {
            public var externalId: Swift.String
            public var provider: Components.Schemas.Provider
            public var url: Swift.String
            public init(
                externalId: Swift.String,
                provider: Components.Schemas.Provider,
                url: Swift.String
            ) {
                self.externalId = externalId
                self.provider = provider
                self.url = url
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case provider
                case url
            }
        }
        @frozen public enum SpellingHintsKind: String, Codable, Hashable, Sendable, CaseIterable {
            case artist = "artist"
            case track = "track"
            case album = "album"
            case query = "query"
        }
        @frozen public enum StreamFrame: Codable, Hashable, Sendable {
            case playlistCreated(Components.Schemas.PlaylistCreatedFrame)
            case playlistDeleted(Components.Schemas.PlaylistDeletedFrame)
            case playlistRenamed(Components.Schemas.PlaylistRenamedFrame)
            case playlistReordered(Components.Schemas.PlaylistReorderedFrame)
            case resync(Components.Schemas.ResyncFrame)
            case trackAcquisitionCompleted(Components.Schemas.TrackAcquisitionCompletedFrame)
            case trackAcquisitionFailed(Components.Schemas.TrackAcquisitionFailedFrame)
            case trackAcquisitionProgress(Components.Schemas.TrackAcquisitionProgressFrame)
            case trackAcquisitionStarted(Components.Schemas.TrackAcquisitionStartedFrame)
            case trackAddedToLibrary(Components.Schemas.TrackAddedToLibraryFrame)
            case trackAddedToPlaylist(Components.Schemas.TrackAddedToPlaylistFrame)
            case trackDeleted(Components.Schemas.TrackDeletedFrame)
            case trackRemovedFromPlaylist(Components.Schemas.TrackRemovedFromPlaylistFrame)
            case trackReplaceFailed(Components.Schemas.TrackReplaceFailedFrame)
            case tracksAddedToPlaylist(Components.Schemas.TracksAddedToPlaylistFrame)
            case tracksRemovedFromPlaylist(Components.Schemas.TracksRemovedFromPlaylistFrame)
            public enum CodingKeys: String, CodingKey {
                case event
            }
            public init(from decoder: any Swift.Decoder) throws {
                let container = try decoder.container(keyedBy: CodingKeys.self)
                let discriminator = try container.decode(
                    Swift.String.self,
                    forKey: .event
                )
                switch discriminator {
                case "playlist_created":
                    self = .playlistCreated(try .init(from: decoder))
                case "playlist_deleted":
                    self = .playlistDeleted(try .init(from: decoder))
                case "playlist_renamed":
                    self = .playlistRenamed(try .init(from: decoder))
                case "playlist_reordered":
                    self = .playlistReordered(try .init(from: decoder))
                case "resync":
                    self = .resync(try .init(from: decoder))
                case "track_acquisition_completed":
                    self = .trackAcquisitionCompleted(try .init(from: decoder))
                case "track_acquisition_failed":
                    self = .trackAcquisitionFailed(try .init(from: decoder))
                case "track_acquisition_progress":
                    self = .trackAcquisitionProgress(try .init(from: decoder))
                case "track_acquisition_started":
                    self = .trackAcquisitionStarted(try .init(from: decoder))
                case "track_added_to_library":
                    self = .trackAddedToLibrary(try .init(from: decoder))
                case "track_added_to_playlist":
                    self = .trackAddedToPlaylist(try .init(from: decoder))
                case "track_deleted":
                    self = .trackDeleted(try .init(from: decoder))
                case "track_removed_from_playlist":
                    self = .trackRemovedFromPlaylist(try .init(from: decoder))
                case "track_replace_failed":
                    self = .trackReplaceFailed(try .init(from: decoder))
                case "tracks_added_to_playlist":
                    self = .tracksAddedToPlaylist(try .init(from: decoder))
                case "tracks_removed_from_playlist":
                    self = .tracksRemovedFromPlaylist(try .init(from: decoder))
                default:
                    throw Swift.DecodingError.unknownOneOfDiscriminator(
                        discriminatorKey: CodingKeys.event,
                        discriminatorValue: discriminator,
                        codingPath: decoder.codingPath
                    )
                }
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                switch self {
                case let .playlistCreated(value):
                    try value.encode(to: encoder)
                case let .playlistDeleted(value):
                    try value.encode(to: encoder)
                case let .playlistRenamed(value):
                    try value.encode(to: encoder)
                case let .playlistReordered(value):
                    try value.encode(to: encoder)
                case let .resync(value):
                    try value.encode(to: encoder)
                case let .trackAcquisitionCompleted(value):
                    try value.encode(to: encoder)
                case let .trackAcquisitionFailed(value):
                    try value.encode(to: encoder)
                case let .trackAcquisitionProgress(value):
                    try value.encode(to: encoder)
                case let .trackAcquisitionStarted(value):
                    try value.encode(to: encoder)
                case let .trackAddedToLibrary(value):
                    try value.encode(to: encoder)
                case let .trackAddedToPlaylist(value):
                    try value.encode(to: encoder)
                case let .trackDeleted(value):
                    try value.encode(to: encoder)
                case let .trackRemovedFromPlaylist(value):
                    try value.encode(to: encoder)
                case let .trackReplaceFailed(value):
                    try value.encode(to: encoder)
                case let .tracksAddedToPlaylist(value):
                    try value.encode(to: encoder)
                case let .tracksRemovedFromPlaylist(value):
                    try value.encode(to: encoder)
                }
            }
        }
        public struct SuggestResponse: Codable, Hashable, Sendable {
            public var suggestions: [Components.Schemas.SuggestionDTO]
            public init(suggestions: [Components.Schemas.SuggestionDTO]) {
                self.suggestions = suggestions
            }
            public enum CodingKeys: String, CodingKey {
                case suggestions
            }
        }
        public struct SuggestionDTO: Codable, Hashable, Sendable {
            public var kind: Components.Schemas.SpellingHintsKind
            public var popularity: Swift.Int
            public var text: Swift.String
            public init(
                kind: Components.Schemas.SpellingHintsKind,
                popularity: Swift.Int,
                text: Swift.String
            ) {
                self.kind = kind
                self.popularity = popularity
                self.text = text
            }
            public enum CodingKeys: String, CodingKey {
                case kind
                case popularity
                case text
            }
        }
        public struct SyncedLineDTO: Codable, Hashable, Sendable {
            public var duration: Swift.Int
            public var line: Swift.String
            public var milliseconds: Swift.Int
            public var timecode: Swift.String
            public init(
                duration: Swift.Int,
                line: Swift.String,
                milliseconds: Swift.Int,
                timecode: Swift.String
            ) {
                self.duration = duration
                self.line = line
                self.milliseconds = milliseconds
                self.timecode = timecode
            }
            public enum CodingKeys: String, CodingKey {
                case duration
                case line
                case milliseconds
                case timecode
            }
        }
        public struct TokenBody: Codable, Hashable, Sendable {
            public var accessToken: Swift.String
            public var expiresAt: Swift.Int
            public var expiresIn: Swift.Int
            public var providerRefreshToken: Swift.String?
            public var providerToken: Swift.String?
            public var refreshToken: Swift.String?
            public var tokenType: Components.Schemas.TokenTypeName
            public var user: Components.Schemas.UserBody
            public var weakPassword: Components.Schemas.WeakPassword?
            public init(
                accessToken: Swift.String,
                expiresAt: Swift.Int,
                expiresIn: Swift.Int,
                providerRefreshToken: Swift.String? = nil,
                providerToken: Swift.String? = nil,
                refreshToken: Swift.String? = nil,
                tokenType: Components.Schemas.TokenTypeName,
                user: Components.Schemas.UserBody,
                weakPassword: Components.Schemas.WeakPassword? = nil
            ) {
                self.accessToken = accessToken
                self.expiresAt = expiresAt
                self.expiresIn = expiresIn
                self.providerRefreshToken = providerRefreshToken
                self.providerToken = providerToken
                self.refreshToken = refreshToken
                self.tokenType = tokenType
                self.user = user
                self.weakPassword = weakPassword
            }
            public enum CodingKeys: String, CodingKey {
                case accessToken = "access_token"
                case expiresAt = "expires_at"
                case expiresIn = "expires_in"
                case providerRefreshToken = "provider_refresh_token"
                case providerToken = "provider_token"
                case refreshToken = "refresh_token"
                case tokenType = "token_type"
                case user
                case weakPassword = "weak_password"
            }
        }
        public struct TokenRequest: Codable, Hashable, Sendable {
            public var authCode: Swift.String?
            public var codeVerifier: Swift.String?
            public var email: Swift.String?
            public var password: Swift.String?
            public var refreshToken: Swift.String?
            public init(
                authCode: Swift.String? = nil,
                codeVerifier: Swift.String? = nil,
                email: Swift.String? = nil,
                password: Swift.String? = nil,
                refreshToken: Swift.String? = nil
            ) {
                self.authCode = authCode
                self.codeVerifier = codeVerifier
                self.email = email
                self.password = password
                self.refreshToken = refreshToken
            }
            public enum CodingKeys: String, CodingKey {
                case authCode = "auth_code"
                case codeVerifier = "code_verifier"
                case email
                case password
                case refreshToken = "refresh_token"
            }
        }
        @frozen public enum TokenTypeName: String, Codable, Hashable, Sendable, CaseIterable {
            case bearer = "bearer"
        }
        public struct TrackAcquisitionCompleted: Codable, Hashable, Sendable {
            public var attempt: Swift.Int?
            public var audioRef: Swift.String?
            public var correlationId: Swift.String?
            public var trackId: Swift.String
            public init(
                attempt: Swift.Int? = nil,
                audioRef: Swift.String? = nil,
                correlationId: Swift.String? = nil,
                trackId: Swift.String
            ) {
                self.attempt = attempt
                self.audioRef = audioRef
                self.correlationId = correlationId
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case attempt
                case audioRef = "audio_ref"
                case correlationId = "correlation_id"
                case trackId = "track_id"
            }
        }
        public struct TrackAcquisitionCompletedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackAcquisitionCompleted
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackAcquisitionCompleted = "track_acquisition_completed"
            }
            public var event: Components.Schemas.TrackAcquisitionCompletedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackAcquisitionCompleted,
                event: Components.Schemas.TrackAcquisitionCompletedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackAcquisitionFailed: Codable, Hashable, Sendable {
            public var attempt: Swift.Int?
            public var correlationId: Swift.String?
            public var reason: Swift.String
            public var trackId: Swift.String
            public init(
                attempt: Swift.Int? = nil,
                correlationId: Swift.String? = nil,
                reason: Swift.String,
                trackId: Swift.String
            ) {
                self.attempt = attempt
                self.correlationId = correlationId
                self.reason = reason
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case attempt
                case correlationId = "correlation_id"
                case reason
                case trackId = "track_id"
            }
        }
        public struct TrackAcquisitionFailedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackAcquisitionFailed
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackAcquisitionFailed = "track_acquisition_failed"
            }
            public var event: Components.Schemas.TrackAcquisitionFailedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackAcquisitionFailed,
                event: Components.Schemas.TrackAcquisitionFailedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackAcquisitionProgress: Codable, Hashable, Sendable {
            public var artist: Swift.String
            public var correlationId: Swift.String?
            public var stage: Components.Schemas.AcquisitionStage
            public var title: Swift.String
            public var trackId: Swift.String
            public init(
                artist: Swift.String,
                correlationId: Swift.String? = nil,
                stage: Components.Schemas.AcquisitionStage,
                title: Swift.String,
                trackId: Swift.String
            ) {
                self.artist = artist
                self.correlationId = correlationId
                self.stage = stage
                self.title = title
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case artist
                case correlationId = "correlation_id"
                case stage
                case title
                case trackId = "track_id"
            }
        }
        public struct TrackAcquisitionProgressFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackAcquisitionProgress
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackAcquisitionProgress = "track_acquisition_progress"
            }
            public var event: Components.Schemas.TrackAcquisitionProgressFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackAcquisitionProgress,
                event: Components.Schemas.TrackAcquisitionProgressFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackAcquisitionStarted: Codable, Hashable, Sendable {
            public var artist: Swift.String
            public var attempt: Swift.Int?
            public var correlationId: Swift.String?
            public var title: Swift.String
            public var trackId: Swift.String
            public init(
                artist: Swift.String,
                attempt: Swift.Int? = nil,
                correlationId: Swift.String? = nil,
                title: Swift.String,
                trackId: Swift.String
            ) {
                self.artist = artist
                self.attempt = attempt
                self.correlationId = correlationId
                self.title = title
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case artist
                case attempt
                case correlationId = "correlation_id"
                case title
                case trackId = "track_id"
            }
        }
        public struct TrackAcquisitionStartedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackAcquisitionStarted
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackAcquisitionStarted = "track_acquisition_started"
            }
            public var event: Components.Schemas.TrackAcquisitionStartedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackAcquisitionStarted,
                event: Components.Schemas.TrackAcquisitionStartedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackAddedToLibraryData: Codable, Hashable, Sendable {
            public var value1: Components.Schemas.TrackDTO
            public struct Value2Payload: Codable, Hashable, Sendable {
                public var correlationId: Swift.String?
                public var trackId: Swift.String
                public init(
                    correlationId: Swift.String? = nil,
                    trackId: Swift.String
                ) {
                    self.correlationId = correlationId
                    self.trackId = trackId
                }
                public enum CodingKeys: String, CodingKey {
                    case correlationId = "correlation_id"
                    case trackId = "track_id"
                }
            }
            public var value2: Components.Schemas.TrackAddedToLibraryData.Value2Payload
            public init(
                value1: Components.Schemas.TrackDTO,
                value2: Components.Schemas.TrackAddedToLibraryData.Value2Payload
            ) {
                self.value1 = value1
                self.value2 = value2
            }
            public init(from decoder: any Swift.Decoder) throws {
                self.value1 = try .init(from: decoder)
                self.value2 = try .init(from: decoder)
            }
            public func encode(to encoder: any Swift.Encoder) throws {
                try self.value1.encode(to: encoder)
                try self.value2.encode(to: encoder)
            }
        }
        public struct TrackAddedToLibraryFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackAddedToLibraryData
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackAddedToLibrary = "track_added_to_library"
            }
            public var event: Components.Schemas.TrackAddedToLibraryFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackAddedToLibraryData,
                event: Components.Schemas.TrackAddedToLibraryFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackAddedToPlaylist: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var playlistId: Swift.String
            public var trackId: Swift.String
            public init(
                correlationId: Swift.String? = nil,
                playlistId: Swift.String,
                trackId: Swift.String
            ) {
                self.correlationId = correlationId
                self.playlistId = playlistId
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case playlistId = "playlist_id"
                case trackId = "track_id"
            }
        }
        public struct TrackAddedToPlaylistFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackAddedToPlaylist
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackAddedToPlaylist = "track_added_to_playlist"
            }
            public var event: Components.Schemas.TrackAddedToPlaylistFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackAddedToPlaylist,
                event: Components.Schemas.TrackAddedToPlaylistFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackDTO: Codable, Hashable, Sendable {
            public var acquisitionStatus: Components.Schemas.AcquisitionStatusName
            public var addedAt: Foundation.Date
            public var album: Swift.String?
            public var albumArtist: Swift.String?
            public var albumIdentityKey: Swift.String?
            public var artist: Swift.String
            public var artistIdentityKey: Swift.String?
            public var artworkUrl: Swift.String?
            public var durationSeconds: Swift.Double?
            public var failureMessage: Swift.String?
            public var failureReason: Swift.String?
            public var featuredArtists: [Components.Schemas.FeaturedArtistDTO]?
            public var genre: Swift.String?
            public var id: Components.Schemas.Uuid
            public var identityKey: Swift.String
            public var isrc: Swift.String?
            public var title: Swift.String
            public var trackNumber: Swift.Int?
            public var year: Swift.Int?
            public init(
                acquisitionStatus: Components.Schemas.AcquisitionStatusName,
                addedAt: Foundation.Date,
                album: Swift.String? = nil,
                albumArtist: Swift.String? = nil,
                albumIdentityKey: Swift.String? = nil,
                artist: Swift.String,
                artistIdentityKey: Swift.String? = nil,
                artworkUrl: Swift.String? = nil,
                durationSeconds: Swift.Double? = nil,
                failureMessage: Swift.String? = nil,
                failureReason: Swift.String? = nil,
                featuredArtists: [Components.Schemas.FeaturedArtistDTO]? = nil,
                genre: Swift.String? = nil,
                id: Components.Schemas.Uuid,
                identityKey: Swift.String,
                isrc: Swift.String? = nil,
                title: Swift.String,
                trackNumber: Swift.Int? = nil,
                year: Swift.Int? = nil
            ) {
                self.acquisitionStatus = acquisitionStatus
                self.addedAt = addedAt
                self.album = album
                self.albumArtist = albumArtist
                self.albumIdentityKey = albumIdentityKey
                self.artist = artist
                self.artistIdentityKey = artistIdentityKey
                self.artworkUrl = artworkUrl
                self.durationSeconds = durationSeconds
                self.failureMessage = failureMessage
                self.failureReason = failureReason
                self.featuredArtists = featuredArtists
                self.genre = genre
                self.id = id
                self.identityKey = identityKey
                self.isrc = isrc
                self.title = title
                self.trackNumber = trackNumber
                self.year = year
            }
            public enum CodingKeys: String, CodingKey {
                case acquisitionStatus = "acquisition_status"
                case addedAt = "added_at"
                case album
                case albumArtist = "album_artist"
                case albumIdentityKey = "album_identity_key"
                case artist
                case artistIdentityKey = "artist_identity_key"
                case artworkUrl = "artwork_url"
                case durationSeconds = "duration_seconds"
                case failureMessage = "failure_message"
                case failureReason = "failure_reason"
                case featuredArtists = "featured_artists"
                case genre
                case id
                case identityKey = "identity_key"
                case isrc
                case title
                case trackNumber = "track_number"
                case year
            }
        }
        public struct TrackDeleted: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var trackId: Swift.String
            public init(
                correlationId: Swift.String? = nil,
                trackId: Swift.String
            ) {
                self.correlationId = correlationId
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case trackId = "track_id"
            }
        }
        public struct TrackDeletedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackDeleted
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackDeleted = "track_deleted"
            }
            public var event: Components.Schemas.TrackDeletedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackDeleted,
                event: Components.Schemas.TrackDeletedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackRemovedFromPlaylist: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var playlistId: Swift.String
            public var trackId: Swift.String
            public init(
                correlationId: Swift.String? = nil,
                playlistId: Swift.String,
                trackId: Swift.String
            ) {
                self.correlationId = correlationId
                self.playlistId = playlistId
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case playlistId = "playlist_id"
                case trackId = "track_id"
            }
        }
        public struct TrackRemovedFromPlaylistFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackRemovedFromPlaylist
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackRemovedFromPlaylist = "track_removed_from_playlist"
            }
            public var event: Components.Schemas.TrackRemovedFromPlaylistFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackRemovedFromPlaylist,
                event: Components.Schemas.TrackRemovedFromPlaylistFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackReplaceFailed: Codable, Hashable, Sendable {
            public var attempt: Swift.Int?
            public var correlationId: Swift.String?
            public var reason: Swift.String
            public var trackId: Swift.String
            public init(
                attempt: Swift.Int? = nil,
                correlationId: Swift.String? = nil,
                reason: Swift.String,
                trackId: Swift.String
            ) {
                self.attempt = attempt
                self.correlationId = correlationId
                self.reason = reason
                self.trackId = trackId
            }
            public enum CodingKeys: String, CodingKey {
                case attempt
                case correlationId = "correlation_id"
                case reason
                case trackId = "track_id"
            }
        }
        public struct TrackReplaceFailedFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TrackReplaceFailed
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case trackReplaceFailed = "track_replace_failed"
            }
            public var event: Components.Schemas.TrackReplaceFailedFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TrackReplaceFailed,
                event: Components.Schemas.TrackReplaceFailedFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TrackStatusResponse: Codable, Hashable, Sendable {
            public var acquisitionStatus: Components.Schemas.AcquisitionStatusName
            public var attempt: Swift.Int?
            public var failureReason: Swift.String?
            public var id: Components.Schemas.Uuid
            public var isRunning: Swift.Bool?
            public var serverFacts: Components.Schemas.AcquisitionFactsResponse?
            public init(
                acquisitionStatus: Components.Schemas.AcquisitionStatusName,
                attempt: Swift.Int? = nil,
                failureReason: Swift.String? = nil,
                id: Components.Schemas.Uuid,
                isRunning: Swift.Bool? = nil,
                serverFacts: Components.Schemas.AcquisitionFactsResponse? = nil
            ) {
                self.acquisitionStatus = acquisitionStatus
                self.attempt = attempt
                self.failureReason = failureReason
                self.id = id
                self.isRunning = isRunning
                self.serverFacts = serverFacts
            }
            public enum CodingKeys: String, CodingKey {
                case acquisitionStatus = "acquisition_status"
                case attempt
                case failureReason = "failure_reason"
                case id
                case isRunning = "is_running"
                case serverFacts = "server_facts"
            }
        }
        public struct TracksAddedToPlaylist: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var playlistId: Swift.String
            public var trackIds: [Swift.String]
            public init(
                correlationId: Swift.String? = nil,
                playlistId: Swift.String,
                trackIds: [Swift.String]
            ) {
                self.correlationId = correlationId
                self.playlistId = playlistId
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case playlistId = "playlist_id"
                case trackIds = "track_ids"
            }
        }
        public struct TracksAddedToPlaylistFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TracksAddedToPlaylist
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case tracksAddedToPlaylist = "tracks_added_to_playlist"
            }
            public var event: Components.Schemas.TracksAddedToPlaylistFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TracksAddedToPlaylist,
                event: Components.Schemas.TracksAddedToPlaylistFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public struct TracksRemovedFromPlaylist: Codable, Hashable, Sendable {
            public var correlationId: Swift.String?
            public var playlistId: Swift.String
            public var trackIds: [Swift.String]
            public init(
                correlationId: Swift.String? = nil,
                playlistId: Swift.String,
                trackIds: [Swift.String]
            ) {
                self.correlationId = correlationId
                self.playlistId = playlistId
                self.trackIds = trackIds
            }
            public enum CodingKeys: String, CodingKey {
                case correlationId = "correlation_id"
                case playlistId = "playlist_id"
                case trackIds = "track_ids"
            }
        }
        public struct TracksRemovedFromPlaylistFrame: Codable, Hashable, Sendable {
            public var data: Components.Schemas.TracksRemovedFromPlaylist
            @frozen public enum EventPayload: String, Codable, Hashable, Sendable, CaseIterable {
                case tracksRemovedFromPlaylist = "tracks_removed_from_playlist"
            }
            public var event: Components.Schemas.TracksRemovedFromPlaylistFrame.EventPayload
            public var id: Swift.String
            public init(
                data: Components.Schemas.TracksRemovedFromPlaylist,
                event: Components.Schemas.TracksRemovedFromPlaylistFrame.EventPayload,
                id: Swift.String
            ) {
                self.data = data
                self.event = event
                self.id = id
            }
            public enum CodingKeys: String, CodingKey {
                case data
                case event
                case id
            }
        }
        public typealias Uuid = Swift.String
        public struct UnreleasedArtistDTO: Codable, Hashable, Sendable {
            public var externalId: Swift.String
            public var name: Swift.String
            public var provider: Components.Schemas.Provider
            public init(
                externalId: Swift.String,
                name: Swift.String,
                provider: Components.Schemas.Provider
            ) {
                self.externalId = externalId
                self.name = name
                self.provider = provider
            }
            public enum CodingKeys: String, CodingKey {
                case externalId = "external_id"
                case name
                case provider
            }
        }
        public struct UnreleasedHitsResponse: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.UnreleasedSongDTO]
            public init(items: [Components.Schemas.UnreleasedSongDTO]) {
                self.items = items
            }
            public enum CodingKeys: String, CodingKey {
                case items
            }
        }
        public struct UnreleasedItemDTO: Codable, Hashable, Sendable {
            public var audioLinks: [Components.Schemas.AudioLinkDTO]
            public var bestVersionTitle: Swift.String
            public var coverUrl: Swift.String?
            public var extras: Components.Schemas.ExtrasDTO
            public var geniusId: Swift.Int?
            public var geniusUrl: Swift.String?
            public var hasMedia: Swift.Bool?
            public var identityKey: Swift.String
            public var offStreaming: Swift.Bool
            public var openHost: Swift.String?
            public var openUrl: Swift.String?
            public var quality: Swift.String?
            public var qualityRank: Swift.Int
            public var releaseDate: Swift.String?
            public var title: Swift.String
            public var trackerKey: Swift.String?
            public var versions: [Components.Schemas.UnreleasedVersionDTO]?
            public init(
                audioLinks: [Components.Schemas.AudioLinkDTO],
                bestVersionTitle: Swift.String,
                coverUrl: Swift.String? = nil,
                extras: Components.Schemas.ExtrasDTO,
                geniusId: Swift.Int? = nil,
                geniusUrl: Swift.String? = nil,
                hasMedia: Swift.Bool? = nil,
                identityKey: Swift.String,
                offStreaming: Swift.Bool,
                openHost: Swift.String? = nil,
                openUrl: Swift.String? = nil,
                quality: Swift.String? = nil,
                qualityRank: Swift.Int,
                releaseDate: Swift.String? = nil,
                title: Swift.String,
                trackerKey: Swift.String? = nil,
                versions: [Components.Schemas.UnreleasedVersionDTO]? = nil
            ) {
                self.audioLinks = audioLinks
                self.bestVersionTitle = bestVersionTitle
                self.coverUrl = coverUrl
                self.extras = extras
                self.geniusId = geniusId
                self.geniusUrl = geniusUrl
                self.hasMedia = hasMedia
                self.identityKey = identityKey
                self.offStreaming = offStreaming
                self.openHost = openHost
                self.openUrl = openUrl
                self.quality = quality
                self.qualityRank = qualityRank
                self.releaseDate = releaseDate
                self.title = title
                self.trackerKey = trackerKey
                self.versions = versions
            }
            public enum CodingKeys: String, CodingKey {
                case audioLinks = "audio_links"
                case bestVersionTitle = "best_version_title"
                case coverUrl = "cover_url"
                case extras
                case geniusId = "genius_id"
                case geniusUrl = "genius_url"
                case hasMedia = "has_media"
                case identityKey = "identity_key"
                case offStreaming = "off_streaming"
                case openHost = "open_host"
                case openUrl = "open_url"
                case quality
                case qualityRank = "quality_rank"
                case releaseDate = "release_date"
                case title
                case trackerKey = "tracker_key"
                case versions
            }
        }
        public struct UnreleasedPageResponse: Codable, Hashable, Sendable {
            public var count: Swift.Int
            public var items: [Components.Schemas.UnreleasedSongDTO]
            public var pending: Swift.Bool
            public init(
                count: Swift.Int,
                items: [Components.Schemas.UnreleasedSongDTO],
                pending: Swift.Bool
            ) {
                self.count = count
                self.items = items
                self.pending = pending
            }
            public enum CodingKeys: String, CodingKey {
                case count
                case items
                case pending
            }
        }
        public struct UnreleasedResponseDTO: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.UnreleasedItemDTO]
            public var pending: Swift.Bool
            public init(
                items: [Components.Schemas.UnreleasedItemDTO],
                pending: Swift.Bool
            ) {
                self.items = items
                self.pending = pending
            }
            public enum CodingKeys: String, CodingKey {
                case items
                case pending
            }
        }
        public struct UnreleasedSearchItemDTO: Codable, Hashable, Sendable {
            public var artist: Components.Schemas.UnreleasedArtistDTO
            public var audioLinks: [Components.Schemas.AudioLinkDTO]
            public var bestVersionTitle: Swift.String
            public var coverUrl: Swift.String?
            public var extras: Components.Schemas.ExtrasDTO
            public var geniusId: Swift.Int?
            public var geniusUrl: Swift.String?
            public var hasMedia: Swift.Bool?
            public var identityKey: Swift.String
            public var offStreaming: Swift.Bool
            public var openHost: Swift.String?
            public var openUrl: Swift.String?
            public var quality: Swift.String?
            public var qualityRank: Swift.Int
            public var releaseDate: Swift.String?
            public var title: Swift.String
            public var trackerKey: Swift.String?
            public var versions: [Components.Schemas.UnreleasedVersionDTO]?
            public init(
                artist: Components.Schemas.UnreleasedArtistDTO,
                audioLinks: [Components.Schemas.AudioLinkDTO],
                bestVersionTitle: Swift.String,
                coverUrl: Swift.String? = nil,
                extras: Components.Schemas.ExtrasDTO,
                geniusId: Swift.Int? = nil,
                geniusUrl: Swift.String? = nil,
                hasMedia: Swift.Bool? = nil,
                identityKey: Swift.String,
                offStreaming: Swift.Bool,
                openHost: Swift.String? = nil,
                openUrl: Swift.String? = nil,
                quality: Swift.String? = nil,
                qualityRank: Swift.Int,
                releaseDate: Swift.String? = nil,
                title: Swift.String,
                trackerKey: Swift.String? = nil,
                versions: [Components.Schemas.UnreleasedVersionDTO]? = nil
            ) {
                self.artist = artist
                self.audioLinks = audioLinks
                self.bestVersionTitle = bestVersionTitle
                self.coverUrl = coverUrl
                self.extras = extras
                self.geniusId = geniusId
                self.geniusUrl = geniusUrl
                self.hasMedia = hasMedia
                self.identityKey = identityKey
                self.offStreaming = offStreaming
                self.openHost = openHost
                self.openUrl = openUrl
                self.quality = quality
                self.qualityRank = qualityRank
                self.releaseDate = releaseDate
                self.title = title
                self.trackerKey = trackerKey
                self.versions = versions
            }
            public enum CodingKeys: String, CodingKey {
                case artist
                case audioLinks = "audio_links"
                case bestVersionTitle = "best_version_title"
                case coverUrl = "cover_url"
                case extras
                case geniusId = "genius_id"
                case geniusUrl = "genius_url"
                case hasMedia = "has_media"
                case identityKey = "identity_key"
                case offStreaming = "off_streaming"
                case openHost = "open_host"
                case openUrl = "open_url"
                case quality
                case qualityRank = "quality_rank"
                case releaseDate = "release_date"
                case title
                case trackerKey = "tracker_key"
                case versions
            }
        }
        public struct UnreleasedSearchResponseDTO: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.UnreleasedSearchItemDTO]
            public init(items: [Components.Schemas.UnreleasedSearchItemDTO]) {
                self.items = items
            }
            public enum CodingKeys: String, CodingKey {
                case items
            }
        }
        public struct UnreleasedSongDTO: Codable, Hashable, Sendable {
            public var artistName: Swift.String?
            public var audioLinks: [Components.Schemas.AudioLinkDTO]
            public var bestVersionTitle: Swift.String
            public var coverUrl: Swift.String?
            public var geniusUrl: Swift.String?
            public var hasMedia: Swift.Bool
            public var identityKey: Swift.String
            public var offStreaming: Swift.Bool
            public var openHost: Swift.String?
            public var openUrl: Swift.String?
            public var owned: Components.Schemas.OwnedTrackDTO?
            public var quality: Swift.String?
            public var releaseDate: Swift.String?
            public var title: Swift.String
            public var versions: [Components.Schemas.UnreleasedSongVersion]
            public init(
                artistName: Swift.String? = nil,
                audioLinks: [Components.Schemas.AudioLinkDTO],
                bestVersionTitle: Swift.String,
                coverUrl: Swift.String? = nil,
                geniusUrl: Swift.String? = nil,
                hasMedia: Swift.Bool,
                identityKey: Swift.String,
                offStreaming: Swift.Bool,
                openHost: Swift.String? = nil,
                openUrl: Swift.String? = nil,
                owned: Components.Schemas.OwnedTrackDTO? = nil,
                quality: Swift.String? = nil,
                releaseDate: Swift.String? = nil,
                title: Swift.String,
                versions: [Components.Schemas.UnreleasedSongVersion]
            ) {
                self.artistName = artistName
                self.audioLinks = audioLinks
                self.bestVersionTitle = bestVersionTitle
                self.coverUrl = coverUrl
                self.geniusUrl = geniusUrl
                self.hasMedia = hasMedia
                self.identityKey = identityKey
                self.offStreaming = offStreaming
                self.openHost = openHost
                self.openUrl = openUrl
                self.owned = owned
                self.quality = quality
                self.releaseDate = releaseDate
                self.title = title
                self.versions = versions
            }
            public enum CodingKeys: String, CodingKey {
                case artistName = "artist_name"
                case audioLinks = "audio_links"
                case bestVersionTitle = "best_version_title"
                case coverUrl = "cover_url"
                case geniusUrl = "genius_url"
                case hasMedia = "has_media"
                case identityKey = "identity_key"
                case offStreaming = "off_streaming"
                case openHost = "open_host"
                case openUrl = "open_url"
                case owned
                case quality
                case releaseDate = "release_date"
                case title
                case versions
            }
        }
        public struct UnreleasedSongVersion: Codable, Hashable, Sendable {
            public var audioLinks: [Components.Schemas.AudioLinkDTO]
            public var label: Swift.String?
            public var openHost: Swift.String?
            public var openUrl: Swift.String?
            public var quality: Swift.String?
            public var title: Swift.String
            public init(
                audioLinks: [Components.Schemas.AudioLinkDTO],
                label: Swift.String? = nil,
                openHost: Swift.String? = nil,
                openUrl: Swift.String? = nil,
                quality: Swift.String? = nil,
                title: Swift.String
            ) {
                self.audioLinks = audioLinks
                self.label = label
                self.openHost = openHost
                self.openUrl = openUrl
                self.quality = quality
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case audioLinks = "audio_links"
                case label
                case openHost = "open_host"
                case openUrl = "open_url"
                case quality
                case title
            }
        }
        public struct UnreleasedVersionDTO: Codable, Hashable, Sendable {
            public var audioLinks: [Components.Schemas.AudioLinkDTO]?
            public var extras: Components.Schemas.ExtrasDTO
            public var label: Swift.String?
            public var openHost: Swift.String?
            public var openUrl: Swift.String?
            public var quality: Swift.String?
            public var title: Swift.String
            public init(
                audioLinks: [Components.Schemas.AudioLinkDTO]? = nil,
                extras: Components.Schemas.ExtrasDTO,
                label: Swift.String? = nil,
                openHost: Swift.String? = nil,
                openUrl: Swift.String? = nil,
                quality: Swift.String? = nil,
                title: Swift.String
            ) {
                self.audioLinks = audioLinks
                self.extras = extras
                self.label = label
                self.openHost = openHost
                self.openUrl = openUrl
                self.quality = quality
                self.title = title
            }
            public enum CodingKeys: String, CodingKey {
                case audioLinks = "audio_links"
                case extras
                case label
                case openHost = "open_host"
                case openUrl = "open_url"
                case quality
                case title
            }
        }
        public struct UpdateUserRequest: Codable, Hashable, Sendable {
            public var email: Swift.String?
            public var password: Swift.String?
            public init(
                email: Swift.String? = nil,
                password: Swift.String? = nil
            ) {
                self.email = email
                self.password = password
            }
            public enum CodingKeys: String, CodingKey {
                case email
                case password
            }
        }
        public struct UserBody: Codable, Hashable, Sendable {
            public var aud: Swift.String
            public var confirmationSentAt: Foundation.Date?
            public var confirmedAt: Foundation.Date?
            public var createdAt: Foundation.Date
            public var email: Swift.String
            public var emailConfirmedAt: Foundation.Date?
            public var id: Swift.String
            public var identities: [Components.Schemas.IdentityBody]
            public var isAnonymous: Swift.Bool
            public var lastSignInAt: Foundation.Date?
            public var phone: Swift.String
            public var recoverySentAt: Foundation.Date?
            public var role: Swift.String
            public var updatedAt: Foundation.Date
            public init(
                aud: Swift.String,
                confirmationSentAt: Foundation.Date? = nil,
                confirmedAt: Foundation.Date? = nil,
                createdAt: Foundation.Date,
                email: Swift.String,
                emailConfirmedAt: Foundation.Date? = nil,
                id: Swift.String,
                identities: [Components.Schemas.IdentityBody],
                isAnonymous: Swift.Bool,
                lastSignInAt: Foundation.Date? = nil,
                phone: Swift.String,
                recoverySentAt: Foundation.Date? = nil,
                role: Swift.String,
                updatedAt: Foundation.Date
            ) {
                self.aud = aud
                self.confirmationSentAt = confirmationSentAt
                self.confirmedAt = confirmedAt
                self.createdAt = createdAt
                self.email = email
                self.emailConfirmedAt = emailConfirmedAt
                self.id = id
                self.identities = identities
                self.isAnonymous = isAnonymous
                self.lastSignInAt = lastSignInAt
                self.phone = phone
                self.recoverySentAt = recoverySentAt
                self.role = role
                self.updatedAt = updatedAt
            }
            public enum CodingKeys: String, CodingKey {
                case aud
                case confirmationSentAt = "confirmation_sent_at"
                case confirmedAt = "confirmed_at"
                case createdAt = "created_at"
                case email
                case emailConfirmedAt = "email_confirmed_at"
                case id
                case identities
                case isAnonymous = "is_anonymous"
                case lastSignInAt = "last_sign_in_at"
                case phone
                case recoverySentAt = "recovery_sent_at"
                case role
                case updatedAt = "updated_at"
            }
        }
        public struct VerifyRequest: Codable, Hashable, Sendable {
            public var email: Swift.String?
            public var redirectTo: Swift.String?
            public var token: Swift.String?
            public var tokenHash: Swift.String?
            public var _type: Components.Schemas.VerifyTypeName?
            public init(
                email: Swift.String? = nil,
                redirectTo: Swift.String? = nil,
                token: Swift.String? = nil,
                tokenHash: Swift.String? = nil,
                _type: Components.Schemas.VerifyTypeName? = nil
            ) {
                self.email = email
                self.redirectTo = redirectTo
                self.token = token
                self.tokenHash = tokenHash
                self._type = _type
            }
            public enum CodingKeys: String, CodingKey {
                case email
                case redirectTo = "redirect_to"
                case token
                case tokenHash = "token_hash"
                case _type = "type"
            }
        }
        @frozen public enum VerifyTypeName: String, Codable, Hashable, Sendable, CaseIterable {
            case signup = "signup"
            case recovery = "recovery"
            case email = "email"
        }
        public struct WeakPassword: Codable, Hashable, Sendable {
            public var reasons: [Swift.String]
            public init(reasons: [Swift.String]) {
                self.reasons = reasons
            }
            public enum CodingKeys: String, CodingKey {
                case reasons
            }
        }
    }
}
