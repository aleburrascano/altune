public protocol DownloadBarShowsTrackNameStarts: JourneyStart {}

extension TrackSaveRequestedStart: DownloadBarShowsTrackNameStarts {}

public enum EventServerStateChangedSource: String, EventValue, Sendable {
    case sse
    case poll
    case response
}

public enum ServerStateChangedStart: JourneyStart {
    public static let eventType = EventType.serverStateChanged
}

public protocol StatusShownStarts: JourneyStart {}

extension ServerStateChangedStart: StatusShownStarts {}

public enum EventGradeWrittenGrade: String, EventValue, Sendable {
    case aValue = "A"
    case bValue = "B"
    case cValue = "C"
    case dValue = "D"
    case fValue = "F"
}

public enum EventGradeWrittenFingerprintResult: String, EventValue, Sendable {
    case match
    case mismatch
    case unknown
}

public enum EventGradeWrittenSourceKind: String, EventValue, Sendable {
    case officialArtTrack = "official_art_track"
    case upload
    case other
}

public protocol GradeWrittenStarts: JourneyStart {}

extension TrackPlayableStart: GradeWrittenStarts {}

public enum EventVersionCheckedTitleLabel: String, EventValue, Sendable {
    case noneValue = "none"
    case live
    case cover
    case karaoke
    case remix
    case spedUp = "sped_up"
    case slowed
}

public protocol VersionCheckedStarts: JourneyStart {}

extension TrackPlayableStart: VersionCheckedStarts {}

public protocol LengthMeasuredStarts: JourneyStart {}

extension TrackPlayableStart: LengthMeasuredStarts {}

extension ClientEvent {
    public static func buildDownloadBarShowsTrackName(
        firstProgressMs: Int?? = nil,
        tapToOptimisticRowMs: Int?? = nil,
        responseToBarMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .downloadBarShowsTrackName,
            payload: EventPayload.object([
                "first_progress_ms": EventPayload.field(firstProgressMs),
                "tap_to_optimistic_row_ms": EventPayload.field(tapToOptimisticRowMs),
                "response_to_bar_ms": EventPayload.field(responseToBarMs),
            ])
        )
    }

    public static func endDownloadBarShowsTrackName<Start: DownloadBarShowsTrackNameStarts>(
        journey: Journey<Start>,
        firstProgressMs: Int?? = nil,
        tapToOptimisticRowMs: Int?? = nil,
        responseToBarMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .downloadBarShowsTrackName,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "first_progress_ms": EventPayload.field(firstProgressMs),
                "tap_to_optimistic_row_ms": EventPayload.field(tapToOptimisticRowMs),
                "response_to_bar_ms": EventPayload.field(responseToBarMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginServerStateChanged(
        env: JourneyEnv,
        source: EventServerStateChangedSource?? = nil,
        lagMs: Int?? = nil
    ) -> StartedJourney<ServerStateChangedStart> {
        let journey = Journey<ServerStateChangedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .serverStateChanged,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "source": EventPayload.field(source),
                    "lag_ms": EventPayload.field(lagMs),
                ])
            )
        )
    }

    public static func buildStatusShown(
        shownMatchesServer: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .statusShown,
            payload: EventPayload.object([
                "shown_matches_server": EventPayload.field(shownMatchesServer)
            ])
        )
    }

    public static func endStatusShown<Start: StatusShownStarts>(
        journey: Journey<Start>,
        shownMatchesServer: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .statusShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "shown_matches_server": EventPayload.field(shownMatchesServer),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildGradeWritten(
        grade: EventGradeWrittenGrade?? = nil,
        fingerprintResult: EventGradeWrittenFingerprintResult?? = nil,
        sourceKind: EventGradeWrittenSourceKind?? = nil,
        measuredSeconds: Int?? = nil,
        targetSeconds: Int?? = nil,
        verified: Bool?? = nil,
        contradicted: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .gradeWritten,
            payload: EventPayload.object([
                "grade": EventPayload.field(grade),
                "fingerprint_result": EventPayload.field(fingerprintResult),
                "source_kind": EventPayload.field(sourceKind),
                "measured_seconds": EventPayload.field(measuredSeconds),
                "target_seconds": EventPayload.field(targetSeconds),
                "verified": EventPayload.field(verified),
                "contradicted": EventPayload.field(contradicted),
            ])
        )
    }

    public static func endGradeWritten<Start: GradeWrittenStarts>(
        journey: Journey<Start>,
        grade: EventGradeWrittenGrade?? = nil,
        fingerprintResult: EventGradeWrittenFingerprintResult?? = nil,
        sourceKind: EventGradeWrittenSourceKind?? = nil,
        measuredSeconds: Int?? = nil,
        targetSeconds: Int?? = nil,
        verified: Bool?? = nil,
        contradicted: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .gradeWritten,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "grade": EventPayload.field(grade),
                "fingerprint_result": EventPayload.field(fingerprintResult),
                "source_kind": EventPayload.field(sourceKind),
                "measured_seconds": EventPayload.field(measuredSeconds),
                "target_seconds": EventPayload.field(targetSeconds),
                "verified": EventPayload.field(verified),
                "contradicted": EventPayload.field(contradicted),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildVersionChecked(
        versionOk: Bool?? = nil,
        titleLabel: EventVersionCheckedTitleLabel?? = nil,
        measuredSecondsVsTarget: Int?? = nil,
        mbidMatchesFixedID: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .versionChecked,
            payload: EventPayload.object([
                "version_ok": EventPayload.field(versionOk),
                "title_label": EventPayload.field(titleLabel),
                "measured_seconds_vs_target": EventPayload.field(measuredSecondsVsTarget),
                "mbid_matches_fixed_id": EventPayload.field(mbidMatchesFixedID),
            ])
        )
    }

    public static func endVersionChecked<Start: VersionCheckedStarts>(
        journey: Journey<Start>,
        versionOk: Bool?? = nil,
        titleLabel: EventVersionCheckedTitleLabel?? = nil,
        measuredSecondsVsTarget: Int?? = nil,
        mbidMatchesFixedID: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .versionChecked,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "version_ok": EventPayload.field(versionOk),
                "title_label": EventPayload.field(titleLabel),
                "measured_seconds_vs_target": EventPayload.field(measuredSecondsVsTarget),
                "mbid_matches_fixed_id": EventPayload.field(mbidMatchesFixedID),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildLengthMeasured(
        lengthAgrees: Bool?? = nil,
        targetKnown: Bool?? = nil,
        targetSeconds: Int?? = nil,
        measuredSeconds: Int?? = nil,
        marginSeconds: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .lengthMeasured,
            payload: EventPayload.object([
                "length_agrees": EventPayload.field(lengthAgrees),
                "target_known": EventPayload.field(targetKnown),
                "target_seconds": EventPayload.field(targetSeconds),
                "measured_seconds": EventPayload.field(measuredSeconds),
                "margin_seconds": EventPayload.field(marginSeconds),
            ])
        )
    }

    public static func endLengthMeasured<Start: LengthMeasuredStarts>(
        journey: Journey<Start>,
        lengthAgrees: Bool?? = nil,
        targetKnown: Bool?? = nil,
        targetSeconds: Int?? = nil,
        measuredSeconds: Int?? = nil,
        marginSeconds: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .lengthMeasured,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "length_agrees": EventPayload.field(lengthAgrees),
                "target_known": EventPayload.field(targetKnown),
                "target_seconds": EventPayload.field(targetSeconds),
                "measured_seconds": EventPayload.field(measuredSeconds),
                "margin_seconds": EventPayload.field(marginSeconds),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }
}
