public enum EventType: String, CaseIterable, Codable, Sendable {
    case resultsShown = "results_shown"
    case resultClicked = "result_clicked"
    case play
    case skip
    case completed
    case libraryAdd = "library_add"
    case wrongAlbum = "wrong_album"
    case searchFailed = "search_failed"
    case searchDegraded = "search_degraded"
    case playbackHealth = "playback_health"
    case searchDetailHealth = "search_detail_health"
    case downloadUi = "download_ui"
    case clientError = "client_error"
    case userAction = "user_action"
    case failureShown = "failure_shown"
    case sseReconnect = "sse_reconnect"
    case outboxFlushFailed = "outbox_flush_failed"
    case downloadFailed = "download_failed"
    case screenView = "screen_view"
    case playStart = "play_start"

    public var isOperational: Bool {
        switch self {
        case .resultsShown: return false
        case .resultClicked: return false
        case .play: return false
        case .skip: return false
        case .completed: return false
        case .libraryAdd: return false
        case .wrongAlbum: return false
        case .searchFailed: return false
        case .searchDegraded: return false
        case .playbackHealth: return true
        case .searchDetailHealth: return true
        case .downloadUi: return true
        case .clientError: return true
        case .userAction: return true
        case .failureShown: return true
        case .sseReconnect: return true
        case .outboxFlushFailed: return true
        case .downloadFailed: return true
        case .screenView: return true
        case .playStart: return true
        }
    }
}

extension ClientEvent {
    public static func buildResultsShown(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .resultsShown, searchID: searchID, payload: payload)
    }

    public static func buildResultClicked(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .resultClicked, searchID: searchID, payload: payload)
    }

    public static func buildPlay(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .play, searchID: searchID, payload: payload)
    }

    public static func buildSkip(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .skip, searchID: searchID, payload: payload)
    }

    public static func buildCompleted(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .completed, searchID: searchID, payload: payload)
    }

    public static func buildLibraryAdd(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .libraryAdd, searchID: searchID, payload: payload)
    }

    public static func buildSearchFailed(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .searchFailed, searchID: searchID, payload: payload)
    }

    public static func buildSearchDegraded(
        searchID: String? = nil, payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .searchDegraded, searchID: searchID, payload: payload)
    }

    public static func buildClientError(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .clientError, payload: payload)
    }

    public static func buildScreenView(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .screenView, payload: payload)
    }

    public static func buildPlayStart(
        payload: Payload? = nil
    ) -> ClientEvent {
        ClientEvent(type: .playStart, payload: payload)
    }
}

public enum Screen: String, CaseIterable, Sendable {
    case search
    case track
    case album
    case artist
    case artistUnreleased = "artist_unreleased"
    case library
    case libraryAlbum = "library_album"
    case libraryArtist = "library_artist"
    case libraryPlaylist = "library_playlist"
    case libraryFeaturing = "library_featuring"
    case settings
    case signIn = "sign_in"
    case signUp = "sign_up"
    case forgotPassword = "forgot_password"
    case resetPassword = "reset_password"
    case checkEmail = "check_email"
    case linkFailure = "link_failure"
    case linkFailureInSession = "link_failure_in_session"
    case resetLinkExpired = "reset_link_expired"

    public var route: String {
        switch self {
        case .search: return "/search"
        case .track: return "/track/:provider/:externalId"
        case .album: return "/album/:provider/:externalId"
        case .artist: return "/artist/:provider/:externalId"
        case .artistUnreleased: return "/artist/:provider/:externalId/unreleased"
        case .library: return "/library"
        case .libraryAlbum: return "/library/albums/:identityKey"
        case .libraryArtist: return "/library/artists/:identityKey"
        case .libraryPlaylist: return "/library/playlists/:playlistId"
        case .libraryFeaturing: return "/library/featuring"
        case .settings: return "/settings"
        case .signIn: return "/sign-in"
        case .signUp: return "/sign-up"
        case .forgotPassword: return "/forgot-password"
        case .resetPassword: return "/reset-password"
        case .checkEmail: return "/check-email"
        case .linkFailure: return "/link-failure"
        case .linkFailureInSession: return "/link-failure/session"
        case .resetLinkExpired: return "/reset-password/expired"
        }
    }

    public var isSignedIn: Bool {
        switch self {
        case .search: return true
        case .track: return true
        case .album: return true
        case .artist: return true
        case .artistUnreleased: return true
        case .library: return true
        case .libraryAlbum: return true
        case .libraryArtist: return true
        case .libraryPlaylist: return true
        case .libraryFeaturing: return true
        case .settings: return true
        case .signIn: return false
        case .signUp: return false
        case .forgotPassword: return false
        case .resetPassword: return true
        case .checkEmail: return false
        case .linkFailure: return false
        case .linkFailureInSession: return true
        case .resetLinkExpired: return true
        }
    }
}
