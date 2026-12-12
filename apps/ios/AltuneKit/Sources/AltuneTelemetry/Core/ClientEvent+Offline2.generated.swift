public protocol SaveReadyStarts: JourneyStart {}

extension SaveRequestedStart: SaveReadyStarts {}

public enum EventSaveFinishedFailureCause: String, EventValue, Sendable {
    case network
    case signedUrl = "signed_url"
    case storageFull = "storage_full"
    case notAcquiredYet = "not_acquired_yet"
    case other
}

public enum EventSaveFinishedRedownloadCause: String, EventValue, Sendable {
    case noneValue = "none"
    case retry
    case versionMismatch = "version_mismatch"
    case lostFile = "lost_file"
}

public protocol SaveFinishedStarts: JourneyStart {}

extension SaveRequestedStart: SaveFinishedStarts {}

public enum EventSaveStateShownState: String, EventValue, Sendable {
    case queued
    case downloading
    case refused
}

public protocol SaveStateShownStarts: JourneyStart {}

extension SaveRequestedStart: SaveStateShownStarts {}

public protocol SavedListShownStarts: JourneyStart {}

extension AppOpenedStart: SavedListShownStarts {}

public enum EventSavedVerifiedFailureCause: String, EventValue, Sendable {
    case fileMissing = "file_missing"
    case sizeMismatch = "size_mismatch"
    case unreadable
}

public protocol SavedVerifiedStarts: JourneyStart {}

extension AppOpenedStart: SavedVerifiedStarts {}
extension StorageShownStart: SavedVerifiedStarts {}

extension ClientEvent {
    public static func buildSaveReady(
        queueWaitMs: Int?? = nil,
        resolveSignedUrlMs: Int?? = nil,
        bytesTransferMs: Int?? = nil,
        writeAndVerifyMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .saveReady,
            payload: EventPayload.object([
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "resolve_signed_url_ms": EventPayload.field(resolveSignedUrlMs),
                "bytes_transfer_ms": EventPayload.field(bytesTransferMs),
                "write_and_verify_ms": EventPayload.field(writeAndVerifyMs),
            ])
        )
    }

    public static func endSaveReady<Start: SaveReadyStarts>(
        journey: Journey<Start>,
        queueWaitMs: Int?? = nil,
        resolveSignedUrlMs: Int?? = nil,
        bytesTransferMs: Int?? = nil,
        writeAndVerifyMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .saveReady,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "resolve_signed_url_ms": EventPayload.field(resolveSignedUrlMs),
                "bytes_transfer_ms": EventPayload.field(bytesTransferMs),
                "write_and_verify_ms": EventPayload.field(writeAndVerifyMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildSaveFinished(
        ready: Bool?? = nil,
        attempts: Int?? = nil,
        failureCause: EventSaveFinishedFailureCause?? = nil,
        bytesRatio: Double?? = nil,
        fileSize: Int?? = nil,
        bytesDownloaded: Int?? = nil,
        firstAttemptFailed: Bool?? = nil,
        attemptsPerSession: Int?? = nil,
        waitBetweenAttemptsMs: Int?? = nil,
        redownloadCause: EventSaveFinishedRedownloadCause?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .saveFinished,
            payload: EventPayload.object([
                "ready": EventPayload.field(ready),
                "attempts": EventPayload.field(attempts),
                "failure_cause": EventPayload.field(failureCause),
                "bytes_ratio": EventPayload.field(bytesRatio),
                "file_size": EventPayload.field(fileSize),
                "bytes_downloaded": EventPayload.field(bytesDownloaded),
                "first_attempt_failed": EventPayload.field(firstAttemptFailed),
                "attempts_per_session": EventPayload.field(attemptsPerSession),
                "wait_between_attempts_ms": EventPayload.field(waitBetweenAttemptsMs),
                "redownload_cause": EventPayload.field(redownloadCause),
            ])
        )
    }

    public static func endSaveFinished<Start: SaveFinishedStarts>(
        journey: Journey<Start>,
        ready: Bool?? = nil,
        attempts: Int?? = nil,
        failureCause: EventSaveFinishedFailureCause?? = nil,
        bytesRatio: Double?? = nil,
        fileSize: Int?? = nil,
        bytesDownloaded: Int?? = nil,
        firstAttemptFailed: Bool?? = nil,
        attemptsPerSession: Int?? = nil,
        waitBetweenAttemptsMs: Int?? = nil,
        redownloadCause: EventSaveFinishedRedownloadCause?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .saveFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "ready": EventPayload.field(ready),
                "attempts": EventPayload.field(attempts),
                "failure_cause": EventPayload.field(failureCause),
                "bytes_ratio": EventPayload.field(bytesRatio),
                "file_size": EventPayload.field(fileSize),
                "bytes_downloaded": EventPayload.field(bytesDownloaded),
                "first_attempt_failed": EventPayload.field(firstAttemptFailed),
                "attempts_per_session": EventPayload.field(attemptsPerSession),
                "wait_between_attempts_ms": EventPayload.field(waitBetweenAttemptsMs),
                "redownload_cause": EventPayload.field(redownloadCause),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildSaveStateShown(
        stateShownMs: Int?? = nil,
        state: EventSaveStateShownState?? = nil,
        refusedUpFront: Bool?? = nil,
        failedLateForStorage: Bool?? = nil,
        savedBytes: Int?? = nil,
        freeBytes: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .saveStateShown,
            payload: EventPayload.object([
                "state_shown_ms": EventPayload.field(stateShownMs),
                "state": EventPayload.field(state),
                "refused_up_front": EventPayload.field(refusedUpFront),
                "failed_late_for_storage": EventPayload.field(failedLateForStorage),
                "saved_bytes": EventPayload.field(savedBytes),
                "free_bytes": EventPayload.field(freeBytes),
            ])
        )
    }

    public static func endSaveStateShown<Start: SaveStateShownStarts>(
        journey: Journey<Start>,
        stateShownMs: Int?? = nil,
        state: EventSaveStateShownState?? = nil,
        refusedUpFront: Bool?? = nil,
        failedLateForStorage: Bool?? = nil,
        savedBytes: Int?? = nil,
        freeBytes: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .saveStateShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "state_shown_ms": EventPayload.field(stateShownMs),
                "state": EventPayload.field(state),
                "refused_up_front": EventPayload.field(refusedUpFront),
                "failed_late_for_storage": EventPayload.field(failedLateForStorage),
                "saved_bytes": EventPayload.field(savedBytes),
                "free_bytes": EventPayload.field(freeBytes),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildSavedListShown(
        indexLoadMs: Int?? = nil,
        fileCheckMs: Int?? = nil,
        renderMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .savedListShown,
            payload: EventPayload.object([
                "index_load_ms": EventPayload.field(indexLoadMs),
                "file_check_ms": EventPayload.field(fileCheckMs),
                "render_ms": EventPayload.field(renderMs),
            ])
        )
    }

    public static func endSavedListShown<Start: SavedListShownStarts>(
        journey: Journey<Start>,
        indexLoadMs: Int?? = nil,
        fileCheckMs: Int?? = nil,
        renderMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .savedListShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "index_load_ms": EventPayload.field(indexLoadMs),
                "file_check_ms": EventPayload.field(fileCheckMs),
                "render_ms": EventPayload.field(renderMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildSavedVerified(
        intact: Bool?? = nil,
        failureCause: EventSavedVerifiedFailureCause?? = nil,
        ageMs: Int?? = nil,
        osVersion: EventOsVersionID?? = nil,
        freeSpaceAtCheck: Int?? = nil,
        errorPct: Double?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .savedVerified,
            payload: EventPayload.object([
                "intact": EventPayload.field(intact),
                "failure_cause": EventPayload.field(failureCause),
                "age_ms": EventPayload.field(ageMs),
                "os_version": EventPayload.field(osVersion),
                "free_space_at_check": EventPayload.field(freeSpaceAtCheck),
                "error_pct": EventPayload.field(errorPct),
            ])
        )
    }

    public static func endSavedVerified<Start: SavedVerifiedStarts>(
        journey: Journey<Start>,
        intact: Bool?? = nil,
        failureCause: EventSavedVerifiedFailureCause?? = nil,
        ageMs: Int?? = nil,
        osVersion: EventOsVersionID?? = nil,
        freeSpaceAtCheck: Int?? = nil,
        errorPct: Double?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .savedVerified,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "intact": EventPayload.field(intact),
                "failure_cause": EventPayload.field(failureCause),
                "age_ms": EventPayload.field(ageMs),
                "os_version": EventPayload.field(osVersion),
                "free_space_at_check": EventPayload.field(freeSpaceAtCheck),
                "error_pct": EventPayload.field(errorPct),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }
}
