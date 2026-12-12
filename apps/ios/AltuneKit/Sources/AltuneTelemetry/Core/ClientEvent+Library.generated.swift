public enum LibraryOpenedStart: JourneyStart {
    public static let eventType = EventType.libraryOpened
}

public protocol LibraryFirstPageShownStarts: JourneyStart {}

extension LibraryOpenedStart: LibraryFirstPageShownStarts {}

public enum ListEndNearStart: JourneyStart {
    public static let eventType = EventType.listEndNear
}

public protocol NextPageShownStarts: JourneyStart {}

extension ListEndNearStart: NextPageShownStarts {}
extension ScrolledToEndOfPageStart: NextPageShownStarts {}

public protocol TrackRowShownStarts: JourneyStart {}

extension TrackSaveRequestedStart: TrackRowShownStarts {}

public enum EventPlaylistChangeRequestedKind: String, EventValue, Sendable {
    case create
    case rename
    case add
    case remove
    case delete
    case reorder
}

public enum PlaylistChangeRequestedStart: JourneyStart {
    public static let eventType = EventType.playlistChangeRequested
}

public enum EventPlaylistChangeFinishedFailureCode: String, EventValue, Sendable {
    case network
    case validation
    case notFound = "not_found"
    case server
}

public protocol PlaylistChangeFinishedStarts: JourneyStart {}

extension PlaylistChangeRequestedStart: PlaylistChangeFinishedStarts {}

extension ClientEvent {
    public static func beginLibraryOpened(
        env: JourneyEnv
    ) -> StartedJourney<LibraryOpenedStart> {
        let journey = Journey<LibraryOpenedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .libraryOpened,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildLibraryFirstPageShown(
        cacheReadMs: Int?? = nil,
        fetchFirstPageMs: Int?? = nil,
        mapAndRenderMs: Int?? = nil,
        requests: Int?? = nil,
        repeatFetchOfSamePage: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .libraryFirstPageShown,
            payload: EventPayload.object([
                "cache_read_ms": EventPayload.field(cacheReadMs),
                "fetch_first_page_ms": EventPayload.field(fetchFirstPageMs),
                "map_and_render_ms": EventPayload.field(mapAndRenderMs),
                "requests": EventPayload.field(requests),
                "repeat_fetch_of_same_page": EventPayload.field(repeatFetchOfSamePage),
            ])
        )
    }

    public static func endLibraryFirstPageShown<Start: LibraryFirstPageShownStarts>(
        journey: Journey<Start>,
        cacheReadMs: Int?? = nil,
        fetchFirstPageMs: Int?? = nil,
        mapAndRenderMs: Int?? = nil,
        requests: Int?? = nil,
        repeatFetchOfSamePage: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .libraryFirstPageShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "cache_read_ms": EventPayload.field(cacheReadMs),
                "fetch_first_page_ms": EventPayload.field(fetchFirstPageMs),
                "map_and_render_ms": EventPayload.field(mapAndRenderMs),
                "requests": EventPayload.field(requests),
                "repeat_fetch_of_same_page": EventPayload.field(repeatFetchOfSamePage),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginListEndNear(
        env: JourneyEnv
    ) -> StartedJourney<ListEndNearStart> {
        let journey = Journey<ListEndNearStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .listEndNear,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildNextPageShown(
        fetchPageMs: Int?? = nil,
        appendAndRenderMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .nextPageShown,
            payload: EventPayload.object([
                "fetch_page_ms": EventPayload.field(fetchPageMs),
                "append_and_render_ms": EventPayload.field(appendAndRenderMs),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "render_ms": EventPayload.field(renderMs),
            ])
        )
    }

    public static func endNextPageShown<Start: NextPageShownStarts>(
        journey: Journey<Start>,
        fetchPageMs: Int?? = nil,
        appendAndRenderMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .nextPageShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "fetch_page_ms": EventPayload.field(fetchPageMs),
                "append_and_render_ms": EventPayload.field(appendAndRenderMs),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "render_ms": EventPayload.field(renderMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildTrackRowShown(
        tapToRequestMs: Int?? = nil,
        serverCommitMs: Int?? = nil,
        responseToRowShownMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .trackRowShown,
            payload: EventPayload.object([
                "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                "server_commit_ms": EventPayload.field(serverCommitMs),
                "response_to_row_shown_ms": EventPayload.field(responseToRowShownMs),
            ])
        )
    }

    public static func endTrackRowShown<Start: TrackRowShownStarts>(
        journey: Journey<Start>,
        tapToRequestMs: Int?? = nil,
        serverCommitMs: Int?? = nil,
        responseToRowShownMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .trackRowShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                "server_commit_ms": EventPayload.field(serverCommitMs),
                "response_to_row_shown_ms": EventPayload.field(responseToRowShownMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginPlaylistChangeRequested(
        env: JourneyEnv,
        kind: EventPlaylistChangeRequestedKind?? = nil
    ) -> StartedJourney<PlaylistChangeRequestedStart> {
        let journey = Journey<PlaylistChangeRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .playlistChangeRequested,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "kind": EventPayload.field(kind)
                ])
            )
        )
    }

    public static func buildPlaylistChangeFinished(
        succeeded: Bool?? = nil,
        failureCode: EventPlaylistChangeFinishedFailureCode?? = nil,
        tapToRequestMs: Int?? = nil,
        serverCommitMs: Int?? = nil,
        responseToShownMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .playlistChangeFinished,
            payload: EventPayload.object([
                "succeeded": EventPayload.field(succeeded),
                "failure_code": EventPayload.field(failureCode),
                "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                "server_commit_ms": EventPayload.field(serverCommitMs),
                "response_to_shown_ms": EventPayload.field(responseToShownMs),
            ])
        )
    }

    public static func endPlaylistChangeFinished<Start: PlaylistChangeFinishedStarts>(
        journey: Journey<Start>,
        succeeded: Bool?? = nil,
        failureCode: EventPlaylistChangeFinishedFailureCode?? = nil,
        tapToRequestMs: Int?? = nil,
        serverCommitMs: Int?? = nil,
        responseToShownMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .playlistChangeFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "succeeded": EventPayload.field(succeeded),
                "failure_code": EventPayload.field(failureCode),
                "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                "server_commit_ms": EventPayload.field(serverCommitMs),
                "response_to_shown_ms": EventPayload.field(responseToShownMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }
}
