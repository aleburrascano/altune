/// The button in the middle of the transport, and what it does.
public enum PlayerControl: Equatable, Sendable {
    case pause
    case play
    /// The track ended: play it again.
    case replay
    /// The audio could not be fetched: ask again.
    case retry
    /// The track cannot be played: move on.
    case skip

    public var label: String {
        switch self {
        case .pause: "Pause"
        case .play: "Play"
        case .replay: "Play again"
        case .retry: "Retry"
        case .skip: "Skip track"
        }
    }
}

public enum StatusTone: Equatable, Sendable {
    case normal
    case warning
    case error
}

/// What the mini and full players say about the current track, from the snapshot alone.
extension PlayerSnapshot {
    private static let restartAfterMs = 3_000

    /// What the center button does now. A track that cannot be played shows skip, not retry.
    public var control: PlayerControl {
        switch phase {
        case .failed: failure?.canRetry == false ? .skip : .retry
        case .playing, .loading: .pause
        case .ended: .replay
        case .idle, .paused: .play
        }
    }

    public var hasNext: Bool {
        currentIndex + 1 < queue.count || (repeatMode == .all && !queue.isEmpty)
    }

    /// Previous goes back a track, or restarts this one when it has played for a while.
    public var canGoPrevious: Bool {
        let wrapsAround = repeatMode == .all && queue.count > 1
        return currentIndex > 0 || positionMs > Self.restartAfterMs || wrapsAround
    }

    public var statusLabel: String {
        let preview = current?.isPreview == true
        switch phase {
        case .failed: return "Error"
        case .ended: return preview ? "Preview ended" : "Finished"
        default: return preview ? "Preview" : "Now Playing"
        }
    }

    public var statusTone: StatusTone {
        switch phase {
        case .failed: .error
        case .ended: .warning
        default: current?.isPreview == true ? .warning : .normal
        }
    }

    /// The line under the title in the mini player: the failure while one shows.
    public var miniSubtitle: String {
        guard let current else { return "" }
        if phase == .failed { return failure?.message ?? "Playback error" }
        if phase == .ended { return statusLabel }
        return current.artist
    }

    /// What VoiceOver reads for the mini player.
    public var miniDescription: String {
        guard let current else { return "" }
        let kind = current.isPreview ? "Preview" : "Now playing"
        return "\(kind): \(current.title) by \(current.artist)"
    }

    /// Tracks that come after the current one, with their place in the queue.
    public var upNext: [QueueEntry] {
        guard currentIndex + 1 < queue.count else { return [] }
        return (currentIndex + 1..<queue.count).map { QueueEntry(index: $0, track: queue[$0]) }
    }
}

/// A track and its place in the play order. The place is its identity: a track can be queued
/// twice.
public struct QueueEntry: Identifiable, Equatable, Sendable {
    public let index: Int
    public let track: QueueTrack

    public var id: Int { index }
}
