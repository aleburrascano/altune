public enum TrackSaveRequestedStart: JourneyStart {
    public static let eventType = EventType.trackSaveRequested
}

public enum TrackPlayableStart: JourneyStart {
    public static let eventType = EventType.trackPlayable
}

public protocol TrackPlayableStarts: JourneyStart {}

extension TrackSaveRequestedStart: TrackPlayableStarts {}

public enum EventAcquireFinishedFailureReason: String, EventValue, Sendable {
    case noSource = "no_source"
    case sourceBlocked = "source_blocked"
    case rejectedAllCandidates = "rejected_all_candidates"
    case timeout
    case storeError = "store_error"
    case other
}

public enum EventAcquireFinishedStageWhenStuck: String, EventValue, Sendable {
    case queueWait = "queue_wait"
    case search
    case select
    case download
    case verify
    case tag
    case store
    case updateTrack = "update_track"
}

public protocol AcquireFinishedStarts: JourneyStart {}

extension RetryTappedStart: AcquireFinishedStarts {}
extension TrackSaveRequestedStart: AcquireFinishedStarts {}

public enum EventRetryTappedEntryPoint: String, EventValue, Sendable {
    case libraryRow = "library_row"
    case detail
    case albumRow = "album_row"
    case artistRow = "artist_row"
    case playlist
    case featuring
}

public enum EventRetryTappedReasonBefore: String, EventValue, Sendable {
    case noSource = "no_source"
    case sourceBlocked = "source_blocked"
    case rejectedAllCandidates = "rejected_all_candidates"
    case timeout
    case storeError = "store_error"
    case other
}

public enum RetryTappedStart: JourneyStart {
    public static let eventType = EventType.retryTapped
}

extension ClientEvent {
    public static func beginTrackSaveRequested(
        env: JourneyEnv
    ) -> StartedJourney<TrackSaveRequestedStart> {
        let journey = Journey<TrackSaveRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .trackSaveRequested,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildTrackPlayable(
        queueWaitMs: Int?? = nil,
        searchMs: Int?? = nil,
        selectMs: Int?? = nil,
        downloadMs: Int?? = nil,
        verifyMs: Int?? = nil,
        tagMs: Int?? = nil,
        storeMs: Int?? = nil,
        updateTrackMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .trackPlayable,
            payload: EventPayload.object([
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "search_ms": EventPayload.field(searchMs),
                "select_ms": EventPayload.field(selectMs),
                "download_ms": EventPayload.field(downloadMs),
                "verify_ms": EventPayload.field(verifyMs),
                "tag_ms": EventPayload.field(tagMs),
                "store_ms": EventPayload.field(storeMs),
                "update_track_ms": EventPayload.field(updateTrackMs),
            ])
        )
    }

    public static func endTrackPlayable<Start: TrackPlayableStarts>(
        journey: Journey<Start>,
        queueWaitMs: Int?? = nil,
        searchMs: Int?? = nil,
        selectMs: Int?? = nil,
        downloadMs: Int?? = nil,
        verifyMs: Int?? = nil,
        tagMs: Int?? = nil,
        storeMs: Int?? = nil,
        updateTrackMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .trackPlayable,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "search_ms": EventPayload.field(searchMs),
                "select_ms": EventPayload.field(selectMs),
                "download_ms": EventPayload.field(downloadMs),
                "verify_ms": EventPayload.field(verifyMs),
                "tag_ms": EventPayload.field(tagMs),
                "store_ms": EventPayload.field(storeMs),
                "update_track_ms": EventPayload.field(updateTrackMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginTrackPlayable(
        env: JourneyEnv,
        queueWaitMs: Int?? = nil,
        searchMs: Int?? = nil,
        selectMs: Int?? = nil,
        downloadMs: Int?? = nil,
        verifyMs: Int?? = nil,
        tagMs: Int?? = nil,
        storeMs: Int?? = nil,
        updateTrackMs: Int?? = nil
    ) -> StartedJourney<TrackPlayableStart> {
        let journey = Journey<TrackPlayableStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .trackPlayable,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "queue_wait_ms": EventPayload.field(queueWaitMs),
                    "search_ms": EventPayload.field(searchMs),
                    "select_ms": EventPayload.field(selectMs),
                    "download_ms": EventPayload.field(downloadMs),
                    "verify_ms": EventPayload.field(verifyMs),
                    "tag_ms": EventPayload.field(tagMs),
                    "store_ms": EventPayload.field(storeMs),
                    "update_track_ms": EventPayload.field(updateTrackMs),
                ])
            )
        )
    }

    public static func buildAcquireFinished(
        playable: Bool?? = nil,
        failed: Bool?? = nil,
        failureReason: EventAcquireFinishedFailureReason?? = nil,
        tries: Int?? = nil,
        settledMs: Int?? = nil,
        stageWhenStuck: EventAcquireFinishedStageWhenStuck?? = nil,
        longWait: Bool?? = nil,
        progressGapMs: Int?? = nil,
        percentPresent: Bool?? = nil,
        interruptOffered: Bool?? = nil,
        failureShown: Bool?? = nil,
        retryOffered: Bool?? = nil,
        sourcesTried: Int?? = nil,
        candidatesRejected: Int?? = nil,
        bytesDownloaded: Int?? = nil,
        bytesStored: Int?? = nil,
        sourcesDownloaded: Int?? = nil,
        jobsPerTrack: Int?? = nil,
        duplicateRequestsDeduped: Int?? = nil,
        retriesAutomatic: Int?? = nil,
        queueWaitMs: Int?? = nil,
        concurrentJobs: Int?? = nil,
        stageChanges: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .acquireFinished,
            payload: EventPayload.object([
                "playable": EventPayload.field(playable),
                "failed": EventPayload.field(failed),
                "failure_reason": EventPayload.field(failureReason),
                "tries": EventPayload.field(tries),
                "settled_ms": EventPayload.field(settledMs),
                "stage_when_stuck": EventPayload.field(stageWhenStuck),
                "long_wait": EventPayload.field(longWait),
                "progress_gap_ms": EventPayload.field(progressGapMs),
                "percent_present": EventPayload.field(percentPresent),
                "interrupt_offered": EventPayload.field(interruptOffered),
                "failure_shown": EventPayload.field(failureShown),
                "retry_offered": EventPayload.field(retryOffered),
                "sources_tried": EventPayload.field(sourcesTried),
                "candidates_rejected": EventPayload.field(candidatesRejected),
                "bytes_downloaded": EventPayload.field(bytesDownloaded),
                "bytes_stored": EventPayload.field(bytesStored),
                "sources_downloaded": EventPayload.field(sourcesDownloaded),
                "jobs_per_track": EventPayload.field(jobsPerTrack),
                "duplicate_requests_deduped": EventPayload.field(duplicateRequestsDeduped),
                "retries_automatic": EventPayload.field(retriesAutomatic),
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "concurrent_jobs": EventPayload.field(concurrentJobs),
                "stage_changes": EventPayload.field(stageChanges),
            ])
        )
    }

    public static func endAcquireFinished<Start: AcquireFinishedStarts>(
        journey: Journey<Start>,
        playable: Bool?? = nil,
        failed: Bool?? = nil,
        failureReason: EventAcquireFinishedFailureReason?? = nil,
        tries: Int?? = nil,
        settledMs: Int?? = nil,
        stageWhenStuck: EventAcquireFinishedStageWhenStuck?? = nil,
        longWait: Bool?? = nil,
        progressGapMs: Int?? = nil,
        percentPresent: Bool?? = nil,
        interruptOffered: Bool?? = nil,
        failureShown: Bool?? = nil,
        retryOffered: Bool?? = nil,
        sourcesTried: Int?? = nil,
        candidatesRejected: Int?? = nil,
        bytesDownloaded: Int?? = nil,
        bytesStored: Int?? = nil,
        sourcesDownloaded: Int?? = nil,
        jobsPerTrack: Int?? = nil,
        duplicateRequestsDeduped: Int?? = nil,
        retriesAutomatic: Int?? = nil,
        queueWaitMs: Int?? = nil,
        concurrentJobs: Int?? = nil,
        stageChanges: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .acquireFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "playable": EventPayload.field(playable),
                "failed": EventPayload.field(failed),
                "failure_reason": EventPayload.field(failureReason),
                "tries": EventPayload.field(tries),
                "settled_ms": EventPayload.field(settledMs),
                "stage_when_stuck": EventPayload.field(stageWhenStuck),
                "long_wait": EventPayload.field(longWait),
                "progress_gap_ms": EventPayload.field(progressGapMs),
                "percent_present": EventPayload.field(percentPresent),
                "interrupt_offered": EventPayload.field(interruptOffered),
                "failure_shown": EventPayload.field(failureShown),
                "retry_offered": EventPayload.field(retryOffered),
                "sources_tried": EventPayload.field(sourcesTried),
                "candidates_rejected": EventPayload.field(candidatesRejected),
                "bytes_downloaded": EventPayload.field(bytesDownloaded),
                "bytes_stored": EventPayload.field(bytesStored),
                "sources_downloaded": EventPayload.field(sourcesDownloaded),
                "jobs_per_track": EventPayload.field(jobsPerTrack),
                "duplicate_requests_deduped": EventPayload.field(duplicateRequestsDeduped),
                "retries_automatic": EventPayload.field(retriesAutomatic),
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "concurrent_jobs": EventPayload.field(concurrentJobs),
                "stage_changes": EventPayload.field(stageChanges),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginRetryTapped(
        env: JourneyEnv,
        entryPoint: EventRetryTappedEntryPoint?? = nil,
        reasonBefore: EventRetryTappedReasonBefore?? = nil
    ) -> StartedJourney<RetryTappedStart> {
        let journey = Journey<RetryTappedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .retryTapped,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "entry_point": EventPayload.field(entryPoint),
                    "reason_before": EventPayload.field(reasonBefore),
                ])
            )
        )
    }
}
