public enum ClearHistoryConfirmedStart: JourneyStart {
    public typealias Step = ClearHistoryConfirmedStep
    public static let eventType = EventType.clearHistoryConfirmed
}

public enum ClearHistoryConfirmedStep: String, Sendable {
    case localCacheClearMs = "local_cache_clear_ms"
    case repaintMs = "repaint_ms"
}

public enum EventHistoryClearFinishedOutcome: String, EventValue, Sendable {
    case cleared
    case failed
}

public enum EventHistoryClearFinishedFailureCause: String, EventValue, Sendable {
    case network
    case server
    case sessionExpired = "session_expired"
}

public protocol HistoryClearFinishedStarts: JourneyStart {}

extension ClearHistoryConfirmedStart: HistoryClearFinishedStarts {}

public enum BackfillTappedStart: JourneyStart {
    public typealias Step = BackfillTappedStep
    public static let eventType = EventType.backfillTapped
}

public enum BackfillTappedStep: String, Sendable {
    case repaintMs = "repaint_ms"
}

public enum EventBackfillFinishedOutcome: String, EventValue, Sendable {
    case done
    case failed
}

public protocol BackfillFinishedStarts: JourneyStart {}

extension BackfillTappedStart: BackfillFinishedStarts {}

public enum RemoveDownloadsConfirmedStart: JourneyStart {
    public typealias Step = RemoveDownloadsConfirmedStep
    public static let eventType = EventType.removeDownloadsConfirmed
}

public enum RemoveDownloadsConfirmedStep: String, Sendable {
    case removeOfflineFilesMs = "remove_offline_files_ms"
    case repaintMs = "repaint_ms"
    case updateUsageStatsMs = "update_usage_stats_ms"
}

public protocol RemoveResultShownStarts: JourneyStart {}

extension RemoveDownloadsConfirmedStart: RemoveResultShownStarts {}

extension ClientEvent {
    public static func beginClearHistoryConfirmed(
        env: JourneyEnv
    ) -> StartedJourney<ClearHistoryConfirmedStart> {
        let journey = Journey<ClearHistoryConfirmedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .clearHistoryConfirmed,
                correlationID: journey.correlationID
            )
        )
    }

    private static let historyClearFinishedStepLimits: [String: Int] = [
        "local_cache_clear_ms": 86_400_000,
        "repaint_ms": 86_400_000,
    ]

    public static func endHistoryClearFinished<Start: HistoryClearFinishedStarts>(
        journey: Journey<Start>,
        outcome: EventHistoryClearFinishedOutcome?? = nil,
        failureCause: EventHistoryClearFinishedFailureCause?? = nil,
        serverDeleteMs: Int?? = nil,
        localCacheClearMs: Int?? = nil,
        repaintMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .historyClearFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "outcome": EventPayload.field(outcome),
                "failure_cause": EventPayload.field(failureCause),
                "server_delete_ms": EventPayload.field(serverDeleteMs),
                "local_cache_clear_ms": EventPayload.field(localCacheClearMs),
                "repaint_ms": EventPayload.field(repaintMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.historyClearFinishedStepLimits)
    }

    public static func buildSearchHistoryRead(
        reappeared: Int?? = nil,
        afterClear: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .searchHistoryRead,
            payload: EventPayload.object([
                "reappeared": EventPayload.field(reappeared),
                "after_clear": EventPayload.field(afterClear),
            ])
        )
    }

    public static func beginBackfillTapped(
        env: JourneyEnv,
        rerun: Bool?? = nil
    ) -> StartedJourney<BackfillTappedStart> {
        let journey = Journey<BackfillTappedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .backfillTapped,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "rerun": EventPayload.field(rerun)
                ])
            )
        )
    }

    private static let backfillFinishedStepLimits: [String: Int] = ["repaint_ms": 86_400_000]

    public static func endBackfillFinished<Start: BackfillFinishedStarts>(
        journey: Journey<Start>,
        outcome: EventBackfillFinishedOutcome?? = nil,
        updated: Int?? = nil,
        scanned: Int?? = nil,
        candidates: Int?? = nil,
        scannedOverCandidates: Double?? = nil,
        serverScanMs: Int?? = nil,
        serverResolveBatchMs: Int?? = nil,
        repaintMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .backfillFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "outcome": EventPayload.field(outcome),
                "updated": EventPayload.field(updated),
                "scanned": EventPayload.field(scanned),
                "candidates": EventPayload.field(candidates),
                "scanned_over_candidates": EventPayload.field(scannedOverCandidates),
                "server_scan_ms": EventPayload.field(serverScanMs),
                "server_resolve_batch_ms": EventPayload.field(serverResolveBatchMs),
                "repaint_ms": EventPayload.field(repaintMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.backfillFinishedStepLimits)
    }

    public static func beginRemoveDownloadsConfirmed(
        env: JourneyEnv
    ) -> StartedJourney<RemoveDownloadsConfirmedStart> {
        let journey = Journey<RemoveDownloadsConfirmedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .removeDownloadsConfirmed,
                correlationID: journey.correlationID
            )
        )
    }

    private static let removeResultShownStepLimits: [String: Int] = [
        "remove_offline_files_ms": 86_400_000,
        "update_usage_stats_ms": 86_400_000,
        "repaint_ms": 86_400_000,
    ]

    public static func endRemoveResultShown<Start: RemoveResultShownStarts>(
        journey: Journey<Start>,
        resultMatchesUsage: Bool?? = nil,
        removeOfflineFilesMs: Int?? = nil,
        updateUsageStatsMs: Int?? = nil,
        repaintMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .removeResultShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "result_matches_usage": EventPayload.field(resultMatchesUsage),
                "remove_offline_files_ms": EventPayload.field(removeOfflineFilesMs),
                "update_usage_stats_ms": EventPayload.field(updateUsageStatsMs),
                "repaint_ms": EventPayload.field(repaintMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.removeResultShownStepLimits)
    }
}
