public enum PlayRequestedStart: JourneyStart {
    public static let eventType = EventType.playRequested
}

public enum AudioAudibleStart: JourneyStart {
    public static let eventType = EventType.audioAudible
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
    public static let eventType = EventType.saveRequested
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

    public static func buildAudioAudible(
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
    ) -> ClientEvent {
        ClientEvent(
            type: .audioAudible,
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
    }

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
        return ClientEvent(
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

    public static func buildTrackLeft(
        noError: Bool?? = nil,
        stallMs: Int?? = nil,
        stallCause: EventTrackLeftStallCause?? = nil,
        completed: Bool?? = nil,
        bytesRatio: Double?? = nil,
        bytesFromNetwork: Int?? = nil,
        bytesFromCache: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .trackLeft,
            payload: EventPayload.object([
                "no_error": EventPayload.field(noError),
                "stall_ms": EventPayload.field(stallMs),
                "stall_cause": EventPayload.field(stallCause),
                "completed": EventPayload.field(completed),
                "bytes_ratio": EventPayload.field(bytesRatio),
                "bytes_from_network": EventPayload.field(bytesFromNetwork),
                "bytes_from_cache": EventPayload.field(bytesFromCache),
            ])
        )
    }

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
        return ClientEvent(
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
}
