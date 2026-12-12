import AltuneOffline
import AltuneTelemetry

public enum OfflineEvents {
    public static func saveSize(forCount count: Int) -> EventSaveRequestedSaveSize {
        switch count {
        case ..<2: .song
        case 2...50: .playlistUpTo50
        default: .playlistOver50
        }
    }

    public static func savedVerified<Start: SavedVerifiedStarts>(
        _ journey: Journey<Start>,
        intact: Bool,
        failure: EventSavedVerifiedFailureCause?,
        errorPct: Double
    ) -> ClientEvent? {
        ClientEvent.endSavedVerified(
            journey: journey, intact: intact, failureCause: failure.map { Optional($0) },
            errorPct: errorPct)
    }

    public static func savedListShown<Start: SavedListShownStarts>(
        _ journey: Journey<Start>,
        indexLoadMs: Int?,
        fileCheckMs: Int?
    ) -> ClientEvent? {
        ClientEvent.endSavedListShown(
            journey: journey, indexLoadMs: indexLoadMs.map { Optional($0) },
            fileCheckMs: fileCheckMs.map { Optional($0) })
    }

    public static func removeFinished<Start: RemoveFinishedStarts>(
        _ journey: Journey<Start>,
        requested: Int,
        failed: Int
    ) -> ClientEvent? {
        ClientEvent.endRemoveFinished(
            journey: journey, requested: requested, removed: max(requested - failed, 0),
            leftBehind: failed)
    }

    public static func failureCause(_ failure: AttemptFailure) -> EventSaveFinishedFailureCause {
        switch failure {
        case .network, .timedOut: .network
        case .expiredLink: .signedUrl
        case .storageFull, .disk: .storageFull
        case .notFound: .notAcquiredYet
        case .server, .rejected, .signedOut, .cancelled: .other
        }
    }
}

private struct SongSave {
    let ready: Journey<SaveRequestedStart>
    let finished: Journey<SaveRequestedStart>
}

@MainActor
public final class OfflineJourneys {
    private let recorder: TelemetryRecorder
    private var songs: [String: SongSave] = [:]

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public func dropped(_ trackID: String) {
        songs[trackID] = nil
    }

    public func requested(
        _ trackIDs: [String], count: Int, savedBytes: Int64, freeBytes: Int64?
    ) {
        let size = OfflineEvents.saveSize(forCount: count)
        for id in trackIDs {
            let started = recorder.begin { ClientEvent.beginSaveRequested(env: $0, saveSize: size) }
            let state = companion(of: started, size: size)
            recorder.record(
                ClientEvent.endSaveStateShown(
                    journey: state, state: .queued, refusedUpFront: false,
                    savedBytes: Int(savedBytes), freeBytes: Self.known(freeBytes)))
            songs[id] = SongSave(
                ready: companion(of: started, size: size),
                finished: companion(of: started, size: size))
        }
    }

    public func refused(count: Int, savedBytes: Int64, freeBytes: Int64?) {
        let size = OfflineEvents.saveSize(forCount: count)
        let started = recorder.begin { ClientEvent.beginSaveRequested(env: $0, saveSize: size) }
        recorder.record(
            ClientEvent.endSaveStateShown(
                journey: started, state: .refused, refusedUpFront: true,
                savedBytes: Int(savedBytes), freeBytes: Self.known(freeBytes)))
    }

    private static func known(_ bytes: Int64?) -> Int?? {
        bytes.map { .some(Int($0)) }
    }

    public func settled(_ settlement: SaveSettlement) {
        guard let song = songs.removeValue(forKey: settlement.trackID) else { return }
        guard settlement.failure != .cancelled else { return }
        if settlement.ready {
            recorder.record(ClientEvent.endSaveReady(journey: song.ready))
        }
        recorder.record(
            ClientEvent.endSaveFinished(
                journey: song.finished,
                ready: settlement.ready,
                attempts: settlement.attempts,
                failureCause: settlement.failure.map { .some(OfflineEvents.failureCause($0)) },
                fileSize: settlement.ready ? Self.known(settlement.bytes) : nil,
                firstAttemptFailed: settlement.attempts > 1))
    }

    public func storageShown() {
        _ = recorder.begin { ClientEvent.beginStorageShown(env: $0) }
    }

    private func companion(
        of journey: Journey<SaveRequestedStart>, size: EventSaveRequestedSaveSize
    ) -> Journey<SaveRequestedStart> {
        recorder.companion(of: journey) {
            ClientEvent.beginSaveRequested(env: $0, saveSize: size)
        }
    }
}
