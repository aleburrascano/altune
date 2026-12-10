import Foundation

/// Where the audio of the current track came from. `retried` is set once it was reloaded with a
/// fresh url after a failure, so a second failure shows instead of looping.
struct LoadedSource {
    let trackID: String?
    let expiresAt: Date?
    var retried: Bool
    /// True when the audio is a file kept on the device (`LocalAudioSource`).
    var isLocal = false
}

/// The working state of `PlayerController`. `PlayerSnapshot` is what the screens see of it.
struct PlayerState {
    var queue = QueueState.empty
    var entries: [String: QueueTrack] = [:]
    var ordered: [QueueTrack] = []
    var phase = PlayerPhase.idle
    var positionMs = 0
    var durationMs = 0
    var failure: PlayFailure?
    /// Counts loads; a late answer for an older load is dropped.
    var loadSeq = 0
    /// Counts takeovers by the person; a restore that started earlier gives up.
    var generation = 0
    var loaded: LoadedSource?
    var restoring = false
    var started = false
    var lastPositionSaveAtMs = 0
    var rate = PlaybackRate.normal
    var volume = PlaybackVolume.full

    var isActive: Bool {
        phase == .playing || phase == .loading
    }

    var currentTrack: QueueTrack? {
        queue.currentKey.flatMap { entries[$0] }
    }

    /// The track that plays after this one, none when it repeats or the queue ends.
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
