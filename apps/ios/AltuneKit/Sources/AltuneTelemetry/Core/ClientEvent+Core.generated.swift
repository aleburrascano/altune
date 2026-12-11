public enum EventResultClickedKind: String, EventValue, Sendable {
    case track
    case album
    case artist
    case playlist
    case unknown
    case other
}

public enum EventResultClickedConfidence: String, EventValue, Sendable {
    case low
    case medium
    case high
}

public enum EventPlaySourceKind: String, EventValue, Sendable {
    case library
    case preview
}

public enum EventSkipSourceKind: String, EventValue, Sendable {
    case library
    case preview
}

public enum EventCompletedSourceKind: String, EventValue, Sendable {
    case library
    case preview
}

public enum EventWrongAlbumKind: String, EventValue, Sendable {
    case track
    case album
    case artist
    case playlist
    case unknown
    case other
}

public enum EventSearchFailedSource: String, EventValue, Sendable {
    case search
    case unreleasedSearch = "unreleased_search"
    case suggest
    case history
    case recordHistory = "record_history"
    case clearHistory = "clear_history"
}

public struct EventSearchDegradedDegradedProvidersRow: EventValue, Sendable {
    public let provider: EventProviderID??
    public let status: EventProviderStatusID??

    public init(
        provider: EventProviderID?? = nil,
        status: EventProviderStatusID?? = nil
    ) {
        self.provider = provider
        self.status = status
    }

    var json: JSONValue {
        EventPayload.row([
            "provider": EventPayload.field(provider),
            "status": EventPayload.field(status),
        ])
    }
}

public enum EventClientErrorSource: String, EventValue, Sendable {
    case uncaught
    case unhandledRejection = "unhandled_rejection"
    case boundary
    case query
    case mutation
    case playback
}

public enum EventScreenViewScreen: String, EventValue, Sendable {
    case home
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
    case notFound = "not_found"
    case signIn = "sign_in"
    case signUp = "sign_up"
    case forgotPassword = "forgot_password"
    case resetPassword = "reset_password"
    case checkEmail = "check_email"
    case linkFailure = "link_failure"
    case linkFailureInSession = "link_failure_in_session"
    case resetLinkExpired = "reset_link_expired"
    case authCallback = "auth_callback"
    case authConfirm = "auth_confirm"
    case authRecovery = "auth_recovery"
}

public enum EventPlayStartOutcome: String, EventValue, Sendable {
    case playing
    case neverStarted = "never_started"
}

extension ClientEvent {
    public static func buildResultClicked(
        kind: EventResultClickedKind?? = nil,
        confidence: EventResultClickedConfidence?? = nil,
        provider: EventProviderID?? = nil,
        externalID: EventExternalID?? = nil,
        resultSignature: String?? = nil,
        position: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .resultClicked,
            searchID: searchID,
            payload: EventPayload.object([
                "kind": EventPayload.field(kind),
                "confidence": EventPayload.field(confidence),
                "provider": EventPayload.field(provider),
                "external_id": EventPayload.field(externalID),
                "result_signature": EventPayload.field(resultSignature),
                "position": EventPayload.field(position),
            ])
        )
    }

    public static func buildPlay(
        sourceKind: EventPlaySourceKind?? = nil,
        trackID: EventTrackID?? = nil,
        surface: EventSurfaceID?? = nil,
        resultSignature: String?? = nil,
        dwellMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .play,
            searchID: searchID,
            payload: EventPayload.object([
                "source_kind": EventPayload.field(sourceKind),
                "track_id": EventPayload.field(trackID),
                "surface": EventPayload.field(surface),
                "result_signature": EventPayload.field(resultSignature),
                "dwell_ms": EventPayload.field(dwellMs),
            ])
        )
    }

    public static func buildSkip(
        sourceKind: EventSkipSourceKind?? = nil,
        trackID: EventTrackID?? = nil,
        surface: EventSurfaceID?? = nil,
        resultSignature: String?? = nil,
        dwellMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .skip,
            searchID: searchID,
            payload: EventPayload.object([
                "source_kind": EventPayload.field(sourceKind),
                "track_id": EventPayload.field(trackID),
                "surface": EventPayload.field(surface),
                "result_signature": EventPayload.field(resultSignature),
                "dwell_ms": EventPayload.field(dwellMs),
            ])
        )
    }

    public static func buildCompleted(
        sourceKind: EventCompletedSourceKind?? = nil,
        trackID: EventTrackID?? = nil,
        surface: EventSurfaceID?? = nil,
        resultSignature: String?? = nil,
        dwellMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .completed,
            searchID: searchID,
            payload: EventPayload.object([
                "source_kind": EventPayload.field(sourceKind),
                "track_id": EventPayload.field(trackID),
                "surface": EventPayload.field(surface),
                "result_signature": EventPayload.field(resultSignature),
                "dwell_ms": EventPayload.field(dwellMs),
            ])
        )
    }

    public static func buildLibraryAdd(
        provider: EventProviderID?? = nil,
        externalID: EventExternalID?? = nil,
        resultSignature: String?? = nil,
        year: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .libraryAdd,
            searchID: searchID,
            payload: EventPayload.object([
                "provider": EventPayload.field(provider),
                "external_id": EventPayload.field(externalID),
                "result_signature": EventPayload.field(resultSignature),
                "year": EventPayload.field(year),
            ])
        )
    }

    public static func buildWrongAlbum(
        kind: EventWrongAlbumKind?? = nil,
        provider: EventProviderID?? = nil,
        externalID: EventExternalID?? = nil,
        resultSignature: String?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .wrongAlbum,
            searchID: searchID,
            payload: EventPayload.object([
                "kind": EventPayload.field(kind),
                "provider": EventPayload.field(provider),
                "external_id": EventPayload.field(externalID),
                "result_signature": EventPayload.field(resultSignature),
            ])
        )
    }

    public static func buildSearchFailed(
        source: EventSearchFailedSource?? = nil,
        status: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .searchFailed,
            searchID: searchID,
            payload: EventPayload.object([
                "source": EventPayload.field(source),
                "status": EventPayload.field(status),
            ])
        )
    }

    public static func buildSearchDegraded(
        resultCount: Int?? = nil,
        degradedProviders: [EventSearchDegradedDegradedProvidersRow]?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .searchDegraded,
            searchID: searchID,
            payload: EventPayload.object([
                "result_count": EventPayload.field(resultCount),
                "degraded_providers": EventPayload.field(degradedProviders),
            ])
        )
    }

    public static func buildClientError(
        source: EventClientErrorSource?? = nil,
        message: String?? = nil,
        stack: String?? = nil,
        appVersion: EventAppVersionID?? = nil,
        suppressedRepeats: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .clientError,
            payload: EventPayload.object([
                "source": EventPayload.field(source),
                "message": EventPayload.field(message),
                "stack": EventPayload.field(stack),
                "app_version": EventPayload.field(appVersion),
                "suppressed_repeats": EventPayload.field(suppressedRepeats),
            ])
        )
    }

    public static func buildScreenView(
        route: EventRouteID?? = nil,
        screen: EventScreenViewScreen?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .screenView,
            payload: EventPayload.object([
                "route": EventPayload.field(route),
                "screen": EventPayload.field(screen),
            ])
        )
    }

    public static func buildPlayStart(
        outcome: EventPlayStartOutcome?? = nil,
        route: EventRouteID?? = nil,
        startMs: Int?? = nil,
        urlsMs: Int?? = nil,
        readyMs: Int?? = nil,
        progressMs: Int?? = nil,
        acquireMs: Int?? = nil,
        sinceLaunchMs: Int?? = nil,
        prefetched: Bool?? = nil,
        local: Bool?? = nil,
        cacheHit: Bool?? = nil,
        urlPrefetched: Bool?? = nil,
        acquired: Bool?? = nil,
        firstPlaySinceLaunch: Bool?? = nil,
        sessionRestoring: Bool?? = nil,
        setupNeeded: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .playStart,
            payload: EventPayload.object([
                "outcome": EventPayload.field(outcome),
                "route": EventPayload.field(route),
                "start_ms": EventPayload.field(startMs),
                "urls_ms": EventPayload.field(urlsMs),
                "ready_ms": EventPayload.field(readyMs),
                "progress_ms": EventPayload.field(progressMs),
                "acquire_ms": EventPayload.field(acquireMs),
                "since_launch_ms": EventPayload.field(sinceLaunchMs),
                "prefetched": EventPayload.field(prefetched),
                "local": EventPayload.field(local),
                "cache_hit": EventPayload.field(cacheHit),
                "url_prefetched": EventPayload.field(urlPrefetched),
                "acquired": EventPayload.field(acquired),
                "first_play_since_launch": EventPayload.field(firstPlaySinceLaunch),
                "session_restoring": EventPayload.field(sessionRestoring),
                "setup_needed": EventPayload.field(setupNeeded),
            ])
        )
    }
}
