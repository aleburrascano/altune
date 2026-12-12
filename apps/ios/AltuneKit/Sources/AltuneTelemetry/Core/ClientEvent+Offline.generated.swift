public enum PlayRequestedStart: JourneyStart {
    public typealias Step = PlayRequestedStep
    public static let eventType = EventType.playRequested
}

public enum PlayRequestedStep: String, Sendable {
    case decodeToAudibleMs = "decode_to_audible_ms"
    case fileOpenMs = "file_open_ms"
    case firstByteToAudibleMs = "first_byte_to_audible_ms"
    case indexLookupMs = "index_lookup_ms"
    case tapToRequestMs = "tap_to_request_ms"
}

public enum AudioAudibleStart: JourneyStart {
    public typealias Step = AudioAudibleStep
    public static let eventType = EventType.audioAudible
}

public enum AudioAudibleStep: String, Sendable {
    case stallMs = "stall_ms"
}

public protocol AudioAudibleStarts: JourneyStart {}

extension PlayRequestedStart: AudioAudibleStarts {}
extension TrackEndedStart: AudioAudibleStarts {}

public enum EventTrackLeftStallCause: String, EventValue, Sendable {
    case network
    case decode
    case auth
    case fileRead = "file_read"
    case interruption
    case other
}

public protocol TrackLeftStarts: JourneyStart {}

extension AudioAudibleStart: TrackLeftStarts {}

public enum EventSaveRequestedSaveSize: String, EventValue, Sendable {
    case song
    case playlistUpTo50 = "playlist_up_to_50"
    case playlistOver50 = "playlist_over_50"
}

public enum SaveRequestedStart: JourneyStart {
    public typealias Step = SaveRequestedStep
    public static let eventType = EventType.saveRequested
}

public enum SaveRequestedStep: String, Sendable {
    case bytesTransferMs = "bytes_transfer_ms"
    case queueWaitMs = "queue_wait_ms"
    case resolveSignedUrlMs = "resolve_signed_url_ms"
    case stateShownMs = "state_shown_ms"
    case waitBetweenAttemptsMs = "wait_between_attempts_ms"
    case writeAndVerifyMs = "write_and_verify_ms"
}

public protocol SaveReadyStarts: JourneyStart {}

extension SaveRequestedStart: SaveReadyStarts {}

extension ClientEvent {
    public static func beginPlayRequested(
        env: JourneyEnv,
        savedOffline: Bool?? = nil,
        online: Bool?? = nil
    ) -> StartedJourney<PlayRequestedStart> {
        let journey = Journey<PlayRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .playRequested,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "saved_offline": EventPayload.field(savedOffline),
                    "online": EventPayload.field(online),
                ])
            )
        )
    }

    private static let audioAudibleStepLimits: [String: Int] = [
        "tap_to_request_ms": 86_400_000,
        "first_byte_to_audible_ms": 86_400_000,
        "index_lookup_ms": 86_400_000,
        "file_open_ms": 86_400_000,
        "decode_to_audible_ms": 86_400_000,
    ]

    public static func endAudioAudible<Start: AudioAudibleStarts>(
        journey: Journey<Start>,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        firstByteToAudibleMs: Int?? = nil,
        nextWasPrefetched: Bool?? = nil,
        indexLookupMs: Int?? = nil,
        fileOpenMs: Int?? = nil,
        decodeToAudibleMs: Int?? = nil,
        versionCurrent: Bool?? = nil,
        wrongTrackReported: Bool?? = nil,
        versionMatched: Bool?? = nil,
        redownloadedOnMismatch: Bool?? = nil,
        playedStale: Bool?? = nil,
        savedOffline: Bool?? = nil,
        online: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .audioAudible,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "first_byte_to_audible_ms": EventPayload.field(firstByteToAudibleMs),
                "next_was_prefetched": EventPayload.field(nextWasPrefetched),
                "index_lookup_ms": EventPayload.field(indexLookupMs),
                "file_open_ms": EventPayload.field(fileOpenMs),
                "decode_to_audible_ms": EventPayload.field(decodeToAudibleMs),
                "version_current": EventPayload.field(versionCurrent),
                "wrong_track_reported": EventPayload.field(wrongTrackReported),
                "version_matched": EventPayload.field(versionMatched),
                "redownloaded_on_mismatch": EventPayload.field(redownloadedOnMismatch),
                "played_stale": EventPayload.field(playedStale),
                "saved_offline": EventPayload.field(savedOffline),
                "online": EventPayload.field(online),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.audioAudibleStepLimits)
    }

    public static func beginAudioAudible(
        env: JourneyEnv,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        firstByteToAudibleMs: Int?? = nil,
        nextWasPrefetched: Bool?? = nil,
        indexLookupMs: Int?? = nil,
        fileOpenMs: Int?? = nil,
        decodeToAudibleMs: Int?? = nil,
        versionCurrent: Bool?? = nil,
        wrongTrackReported: Bool?? = nil,
        versionMatched: Bool?? = nil,
        redownloadedOnMismatch: Bool?? = nil,
        playedStale: Bool?? = nil,
        savedOffline: Bool?? = nil,
        online: Bool?? = nil
    ) -> StartedJourney<AudioAudibleStart> {
        let journey = Journey<AudioAudibleStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .audioAudible,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "first_byte_to_audible_ms": EventPayload.field(firstByteToAudibleMs),
                    "next_was_prefetched": EventPayload.field(nextWasPrefetched),
                    "index_lookup_ms": EventPayload.field(indexLookupMs),
                    "file_open_ms": EventPayload.field(fileOpenMs),
                    "decode_to_audible_ms": EventPayload.field(decodeToAudibleMs),
                    "version_current": EventPayload.field(versionCurrent),
                    "wrong_track_reported": EventPayload.field(wrongTrackReported),
                    "version_matched": EventPayload.field(versionMatched),
                    "redownloaded_on_mismatch": EventPayload.field(redownloadedOnMismatch),
                    "played_stale": EventPayload.field(playedStale),
                    "saved_offline": EventPayload.field(savedOffline),
                    "online": EventPayload.field(online),
                ])
            )
        )
    }

    public static func continueAudioAudible<Start: AudioAudibleStarts>(
        journey: Journey<Start>,
        env: JourneyEnv,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        firstByteToAudibleMs: Int?? = nil,
        nextWasPrefetched: Bool?? = nil,
        indexLookupMs: Int?? = nil,
        fileOpenMs: Int?? = nil,
        decodeToAudibleMs: Int?? = nil,
        versionCurrent: Bool?? = nil,
        wrongTrackReported: Bool?? = nil,
        versionMatched: Bool?? = nil,
        redownloadedOnMismatch: Bool?? = nil,
        playedStale: Bool?? = nil,
        savedOffline: Bool?? = nil,
        online: Bool?? = nil
    ) -> StartedJourney<AudioAudibleStart>? {
        guard let elapsedMs = journey.finish() else { return nil }
        let next = Journey<AudioAudibleStart>(env: env.continuing(journey))
        return StartedJourney(
            journey: next,
            event: ClientEvent(
                type: .audioAudible,
                correlationID: next.correlationID,
                payload: EventPayload.object([
                    "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "first_byte_to_audible_ms": EventPayload.field(firstByteToAudibleMs),
                    "next_was_prefetched": EventPayload.field(nextWasPrefetched),
                    "index_lookup_ms": EventPayload.field(indexLookupMs),
                    "file_open_ms": EventPayload.field(fileOpenMs),
                    "decode_to_audible_ms": EventPayload.field(decodeToAudibleMs),
                    "version_current": EventPayload.field(versionCurrent),
                    "wrong_track_reported": EventPayload.field(wrongTrackReported),
                    "version_matched": EventPayload.field(versionMatched),
                    "redownloaded_on_mismatch": EventPayload.field(redownloadedOnMismatch),
                    "played_stale": EventPayload.field(playedStale),
                    "saved_offline": EventPayload.field(savedOffline),
                    "online": EventPayload.field(online),
                    "elapsed_ms": min(elapsedMs, 86_400_000).json,
                ])
            )
        )
    }

    private static let trackLeftStepLimits: [String: Int] = ["stall_ms": 86_400_000]

    public static func endTrackLeft<Start: TrackLeftStarts>(
        journey: Journey<Start>,
        noError: Bool?? = nil,
        stallMs: Int?? = nil,
        stallCause: EventTrackLeftStallCause?? = nil,
        completed: Bool?? = nil,
        bytesRatio: Double?? = nil,
        bytesFromNetwork: Int?? = nil,
        bytesFromCache: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .trackLeft,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "no_error": EventPayload.field(noError),
                "stall_ms": EventPayload.field(stallMs),
                "stall_cause": EventPayload.field(stallCause),
                "completed": EventPayload.field(completed),
                "bytes_ratio": EventPayload.field(bytesRatio),
                "bytes_from_network": EventPayload.field(bytesFromNetwork),
                "bytes_from_cache": EventPayload.field(bytesFromCache),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.trackLeftStepLimits)
    }

    public static func beginSaveRequested(
        env: JourneyEnv,
        saveSize: EventSaveRequestedSaveSize?? = nil
    ) -> StartedJourney<SaveRequestedStart> {
        let journey = Journey<SaveRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .saveRequested,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "save_size": EventPayload.field(saveSize)
                ])
            )
        )
    }

    private static let saveReadyStepLimits: [String: Int] = [
        "queue_wait_ms": 86_400_000,
        "resolve_signed_url_ms": 86_400_000,
        "bytes_transfer_ms": 86_400_000,
        "write_and_verify_ms": 86_400_000,
    ]

    public static func endSaveReady<Start: SaveReadyStarts>(
        journey: Journey<Start>,
        queueWaitMs: Int?? = nil,
        resolveSignedUrlMs: Int?? = nil,
        bytesTransferMs: Int?? = nil,
        writeAndVerifyMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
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
        return journey.withSteps(event, limits: Self.saveReadyStepLimits)
    }
}
