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

public enum EventSourceFormatWrittenSourceCodec: String, EventValue, Sendable {
    case aac
    case opus
    case mp3
    case vorbis
    case other
}

public protocol SourceFormatWrittenStarts: JourneyStart {}

extension TrackPlayableStart: SourceFormatWrittenStarts {}

public enum TrackBelowFloorStart: JourneyStart {
    public typealias Step = TrackBelowFloorStep
    public static let eventType = EventType.trackBelowFloor
}

public enum TrackBelowFloorStep: String, Sendable {
    case betterMs = "better_ms"
}

public enum EventUpgradeStoredCooldownReason: String, EventValue, Sendable {
    case noneValue = "none"
    case recentAttempt = "recent_attempt"
    case noBetterSource = "no_better_source"
    case other
}

public protocol UpgradeStoredStarts: JourneyStart {}

extension TrackBelowFloorStart: UpgradeStoredStarts {}

extension ClientEvent {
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

    public static func buildWrongTrackWindowClosed(
        elapsedMs: Int?? = nil,
        wrongTrackReported: Bool?? = nil,
        playedMs: Int?? = nil,
        reportedByTrack: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .wrongTrackWindowClosed,
            payload: EventPayload.object([
                "elapsed_ms": EventPayload.field(elapsedMs),
                "wrong_track_reported": EventPayload.field(wrongTrackReported),
                "played_ms": EventPayload.field(playedMs),
                "reported_by_track": EventPayload.field(reportedByTrack),
            ])
        )
    }

    public static func endSourceFormatWritten<Start: SourceFormatWrittenStarts>(
        journey: Journey<Start>,
        sourceKbps: Int?? = nil,
        sourceCodec: EventSourceFormatWrittenSourceCodec?? = nil,
        muxedFallback: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .sourceFormatWritten,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "source_kbps": EventPayload.field(sourceKbps),
                "source_codec": EventPayload.field(sourceCodec),
                "muxed_fallback": EventPayload.field(muxedFallback),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginTrackBelowFloor(
        env: JourneyEnv
    ) -> StartedJourney<TrackBelowFloorStart> {
        let journey = Journey<TrackBelowFloorStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .trackBelowFloor,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildUpgradeStored(
        betterMs: Int?? = nil,
        upgradeAttempts: Int?? = nil,
        cooldownReason: EventUpgradeStoredCooldownReason?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .upgradeStored,
            payload: EventPayload.object([
                "better_ms": EventPayload.field(betterMs),
                "upgrade_attempts": EventPayload.field(upgradeAttempts),
                "cooldown_reason": EventPayload.field(cooldownReason),
            ])
        )
    }

    private static let upgradeStoredStepLimits: [String: Int] = ["better_ms": 100_000_000]

    public static func endUpgradeStored<Start: UpgradeStoredStarts>(
        journey: Journey<Start>,
        betterMs: Int?? = nil,
        upgradeAttempts: Int?? = nil,
        cooldownReason: EventUpgradeStoredCooldownReason?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .upgradeStored,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "better_ms": EventPayload.field(betterMs),
                "upgrade_attempts": EventPayload.field(upgradeAttempts),
                "cooldown_reason": EventPayload.field(cooldownReason),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.upgradeStoredStepLimits)
    }
}
