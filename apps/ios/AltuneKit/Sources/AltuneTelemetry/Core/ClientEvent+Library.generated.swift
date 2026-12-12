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

public enum EventSelectionActionConfirmedKind: String, EventValue, Sendable {
    case delete
    case addToPlaylist = "add_to_playlist"
    case removeFromPlaylist = "remove_from_playlist"
}

public enum SelectionActionConfirmedStart: JourneyStart {
    public static let eventType = EventType.selectionActionConfirmed
}

public protocol SelectionActionFinishedStarts: JourneyStart {}

extension SelectionActionConfirmedStart: SelectionActionFinishedStarts {}

public enum EventChangeAcknowledgedKind: String, EventValue, Sendable {
    case save
    case playlistCreate = "playlist_create"
    case rename
    case add
    case remove
    case reorder
}

public enum ChangeAcknowledgedStart: JourneyStart {
    public static let eventType = EventType.changeAcknowledged
}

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

    public static func beginSelectionActionConfirmed(
        env: JourneyEnv,
        kind: EventSelectionActionConfirmedKind?? = nil,
        items: Int?? = nil
    ) -> StartedJourney<SelectionActionConfirmedStart> {
        let journey = Journey<SelectionActionConfirmedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .selectionActionConfirmed,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "kind": EventPayload.field(kind),
                    "items": EventPayload.field(items),
                ])
            )
        )
    }

    public static func endSelectionActionFinished<Start: SelectionActionFinishedStarts>(
        journey: Journey<Start>,
        allItemsDone: Bool?? = nil,
        itemsRequested: Int?? = nil,
        itemsDone: Int?? = nil,
        itemsFailed: Int?? = nil,
        runMs: Int?? = nil,
        requestsPerItem: Double?? = nil,
        requestsSent: Int?? = nil,
        retries: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .selectionActionFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "all_items_done": EventPayload.field(allItemsDone),
                "items_requested": EventPayload.field(itemsRequested),
                "items_done": EventPayload.field(itemsDone),
                "items_failed": EventPayload.field(itemsFailed),
                "run_ms": EventPayload.field(runMs),
                "requests_per_item": EventPayload.field(requestsPerItem),
                "requests_sent": EventPayload.field(requestsSent),
                "retries": EventPayload.field(retries),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginChangeAcknowledged(
        env: JourneyEnv,
        kind: EventChangeAcknowledgedKind?? = nil,
        otherDeviceOnline: Bool?? = nil
    ) -> StartedJourney<ChangeAcknowledgedStart> {
        let journey = Journey<ChangeAcknowledgedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .changeAcknowledged,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "kind": EventPayload.field(kind),
                    "other_device_online": EventPayload.field(otherDeviceOnline),
                ])
            )
        )
    }
}
