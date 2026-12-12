public enum EventChangeAcknowledgedKind: String, EventValue, Sendable {
    case save
    case playlistCreate = "playlist_create"
    case rename
    case add
    case remove
    case reorder
}

public enum ChangeAcknowledgedStart: JourneyStart {
    public typealias Step = ChangeAcknowledgedStep
    public static let eventType = EventType.changeAcknowledged
}

public enum ChangeAcknowledgedStep: String, Sendable {
    case eventPushToOtherDeviceMs = "event_push_to_other_device_ms"
    case refetchMs = "refetch_ms"
    case renderMs = "render_ms"
}

public protocol ChangeVisibleStarts: JourneyStart {}

extension ChangeAcknowledgedStart: ChangeVisibleStarts {}

public enum EventLibraryReconciledListKind: String, EventValue, Sendable {
    case tracks
    case albums
    case artists
    case playlist
}

public enum EventLibraryReconciledSort: String, EventValue, Sendable {
    case recent
    case azValue = "az"
    case year
}

public enum EventLibraryReconciledReappearCause: String, EventValue, Sendable {
    case noneValue = "none"
    case staleDevice = "stale_device"
    case eventReplayed = "event_replayed"
    case retryAfterDelete = "retry_after_delete"
    case unknown
}

public enum ChangeRequestedStart: JourneyStart {
    public typealias Step = ChangeRequestedStep
    public static let eventType = EventType.changeRequested
}

public enum ChangeRequestedStep: String, Sendable {
    case knownOutcomeMs = "known_outcome_ms"
}

public enum EventChangeOutcomeKnownOutcome: String, EventValue, Sendable {
    case acknowledged
    case failedShown = "failed_shown"
    case stillUnknownAfter60s = "still_unknown_after_60s"
}

public protocol ChangeOutcomeKnownStarts: JourneyStart {}

extension ChangeRequestedStart: ChangeOutcomeKnownStarts {}

public enum EventGroupTracksReadKind: String, EventValue, Sendable {
    case playlist
    case album
    case artist
}

public enum GroupOpenedStart: JourneyStart {
    public static let eventType = EventType.groupOpened
}

public enum EventGroupSessionEndedGroupKind: String, EventValue, Sendable {
    case album
    case artist
}

public enum EventGroupSessionEndedFixKind: String, EventValue, Sendable {
    case noneValue = "none"
    case rename
    case regroup
    case merge
    case other
}

public protocol GroupSessionEndedStarts: JourneyStart {}

extension GroupOpenedStart: GroupSessionEndedStarts {}

extension ClientEvent {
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

    public static func buildChangeVisible(
        serverCommitMs: Int?? = nil,
        eventPushToOtherDeviceMs: Int?? = nil,
        refetchMs: Int?? = nil,
        renderMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .changeVisible,
            payload: EventPayload.object([
                "server_commit_ms": EventPayload.field(serverCommitMs),
                "event_push_to_other_device_ms": EventPayload.field(eventPushToOtherDeviceMs),
                "refetch_ms": EventPayload.field(refetchMs),
                "render_ms": EventPayload.field(renderMs),
            ])
        )
    }

    private static let changeVisibleStepLimits: [String: Int] = [
        "event_push_to_other_device_ms": 86_400_000,
        "refetch_ms": 86_400_000,
        "render_ms": 86_400_000,
    ]

    public static func endChangeVisible<Start: ChangeVisibleStarts>(
        journey: Journey<Start>,
        serverCommitMs: Int?? = nil,
        eventPushToOtherDeviceMs: Int?? = nil,
        refetchMs: Int?? = nil,
        renderMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .changeVisible,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "server_commit_ms": EventPayload.field(serverCommitMs),
                "event_push_to_other_device_ms": EventPayload.field(eventPushToOtherDeviceMs),
                "refetch_ms": EventPayload.field(refetchMs),
                "render_ms": EventPayload.field(renderMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.changeVisibleStepLimits)
    }

    public static func buildLibraryReconciled(
        elapsedMs: Int?? = nil,
        ackedChangeMissing: Bool?? = nil,
        ackedDeleteReappeared: Bool?? = nil,
        ageMs: Int?? = nil,
        orderMatches: Bool?? = nil,
        listKind: EventLibraryReconciledListKind?? = nil,
        sort: EventLibraryReconciledSort?? = nil,
        retriedCreate: Bool?? = nil,
        copies: Int?? = nil,
        attemptsSent: Int?? = nil,
        reappearCause: EventLibraryReconciledReappearCause?? = nil,
        checkedDelete: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .libraryReconciled,
            payload: EventPayload.object([
                "elapsed_ms": EventPayload.field(elapsedMs),
                "acked_change_missing": EventPayload.field(ackedChangeMissing),
                "acked_delete_reappeared": EventPayload.field(ackedDeleteReappeared),
                "age_ms": EventPayload.field(ageMs),
                "order_matches": EventPayload.field(orderMatches),
                "list_kind": EventPayload.field(listKind),
                "sort": EventPayload.field(sort),
                "retried_create": EventPayload.field(retriedCreate),
                "copies": EventPayload.field(copies),
                "attempts_sent": EventPayload.field(attemptsSent),
                "reappear_cause": EventPayload.field(reappearCause),
                "checked_delete": EventPayload.field(checkedDelete),
            ])
        )
    }

    public static func beginChangeRequested(
        env: JourneyEnv
    ) -> StartedJourney<ChangeRequestedStart> {
        let journey = Journey<ChangeRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .changeRequested,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildChangeOutcomeKnown(
        knownOutcomeMs: Int?? = nil,
        outcome: EventChangeOutcomeKnownOutcome?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .changeOutcomeKnown,
            payload: EventPayload.object([
                "known_outcome_ms": EventPayload.field(knownOutcomeMs),
                "outcome": EventPayload.field(outcome),
            ])
        )
    }

    private static let changeOutcomeKnownStepLimits: [String: Int] = [
        "known_outcome_ms": 100_000_000
    ]

    public static func endChangeOutcomeKnown<Start: ChangeOutcomeKnownStarts>(
        journey: Journey<Start>,
        knownOutcomeMs: Int?? = nil,
        outcome: EventChangeOutcomeKnownOutcome?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .changeOutcomeKnown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "known_outcome_ms": EventPayload.field(knownOutcomeMs),
                "outcome": EventPayload.field(outcome),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.changeOutcomeKnownStepLimits)
    }

    public static func buildGroupTracksRead(
        countMatchesRows: Bool?? = nil,
        kind: EventGroupTracksReadKind?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .groupTracksRead,
            payload: EventPayload.object([
                "count_matches_rows": EventPayload.field(countMatchesRows),
                "kind": EventPayload.field(kind),
            ])
        )
    }

    public static func beginGroupOpened(
        env: JourneyEnv
    ) -> StartedJourney<GroupOpenedStart> {
        let journey = Journey<GroupOpenedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .groupOpened,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildGroupSessionEnded(
        fixedByHand: Bool?? = nil,
        groupKind: EventGroupSessionEndedGroupKind?? = nil,
        fixKind: EventGroupSessionEndedFixKind?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .groupSessionEnded,
            payload: EventPayload.object([
                "fixed_by_hand": EventPayload.field(fixedByHand),
                "group_kind": EventPayload.field(groupKind),
                "fix_kind": EventPayload.field(fixKind),
            ])
        )
    }

    public static func endGroupSessionEnded<Start: GroupSessionEndedStarts>(
        journey: Journey<Start>,
        fixedByHand: Bool?? = nil,
        groupKind: EventGroupSessionEndedGroupKind?? = nil,
        fixKind: EventGroupSessionEndedFixKind?? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .groupSessionEnded,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "fixed_by_hand": EventPayload.field(fixedByHand),
                "group_kind": EventPayload.field(groupKind),
                "fix_kind": EventPayload.field(fixKind),
            ])
        )
    }
}
