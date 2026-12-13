import Foundation

struct LoadedSource {
    let trackID: String?
    let expiresAt: Date?
    var retried: Bool
    var isLocal = false
}

struct PlayerState {
    var queue = QueueState.empty
    var entries: [String: QueueTrack] = [:]
    var ordered: [QueueTrack] = []
    var phase = PlayerPhase.idle
    var positionMs = 0
    var durationMs = 0
    var failure: PlayFailure?
    var loadSeq = 0
    var generation = 0
    var loaded: LoadedSource?
    var restoring = false
    var started = false
    var lastPositionSaveAtMs = 0
    var rate = PlaybackRate.normal
    var volume = PlaybackVolume.full
    var source: QueueSource?
    var unavailableKey: String?

    var isActive: Bool {
        phase == .playing || phase == .loading
    }

    var currentTrack: QueueTrack? {
        queue.currentKey.flatMap { entries[$0] }
    }

    var nextTrack: QueueTrack? {
        guard queue.repeatMode != .one else { return nil }
        let key =
            queue.key(at: queue.current + 1) ?? (queue.repeatMode == .all ? queue.key(at: 0) : nil)
        return key.flatMap { entries[$0] }
    }

    func isExpired(at now: Date) -> Bool {
        guard let expiresAt = loaded?.expiresAt else { return false }
        return !AudioURLRules.isUsable(expiresAt: expiresAt, now: now)
    }
}
