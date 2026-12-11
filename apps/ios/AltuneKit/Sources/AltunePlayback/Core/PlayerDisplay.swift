import AltuneStrings

public enum PlayerControl: Equatable, Sendable {
    case pause
    case play
    case replay
    case retry
    case skip

    public var label: String {
        switch self {
        case .pause: Strings.Playback.Transport.Pause.action
        case .play: Strings.Playback.Transport.Play.action
        case .replay: Strings.Playback.Transport.Replay.action
        case .retry: Strings.Playback.Transport.Retry.action
        case .skip: Strings.Playback.Transport.Skip.action
        }
    }
}

extension RepeatMode {
    public var label: String {
        switch self {
        case .off: Strings.Playback.RepeatMode.Off.action
        case .all: Strings.Playback.RepeatMode.All.label
        case .one: Strings.Playback.RepeatMode.One.label
        }
    }
}

public enum StatusTone: Equatable, Sendable {
    case normal
    case warning
    case error
}

extension PlayerSnapshot {
    private static let restartAfterMs = 3_000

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

    public var canGoPrevious: Bool {
        let wrapsAround = repeatMode == .all && queue.count > 1
        return currentIndex > 0 || positionMs > Self.restartAfterMs || wrapsAround
    }

    public var statusLabel: String {
        let preview = current?.isPreview == true
        switch phase {
        case .failed: return Strings.Playback.Phase.Failed.status
        case .ended:
            return preview
                ? Strings.Playback.Phase.EndedPreview.status : Strings.Playback.Phase.Ended.status
        default:
            return preview
                ? Strings.Playback.Preview.title : Strings.Playback.NowPlaying.Header.title
        }
    }

    public var statusTone: StatusTone {
        switch phase {
        case .failed: .error
        case .ended: .warning
        default: current?.isPreview == true ? .warning : .normal
        }
    }

    public var miniSubtitle: String {
        guard let current else { return "" }
        if phase == .failed { return failure?.message ?? Strings.Playback.Play.Error.failed }
        if phase == .ended { return statusLabel }
        return current.artist
    }

    public var miniDescription: String {
        guard let current else { return "" }
        if current.isPreview {
            return Strings.Playback.Preview.Described.label(
                title: current.title, artist: current.artist)
        }
        return Strings.Playback.NowPlaying.Described.label(
            title: current.title, artist: current.artist)
    }

    public var upNext: [QueueEntry] {
        guard currentIndex + 1 < queue.count else { return [] }
        return (currentIndex + 1..<queue.count).map { QueueEntry(index: $0, track: queue[$0]) }
    }
}

public struct QueueEntry: Identifiable, Equatable, Sendable {
    public let index: Int
    public let track: QueueTrack

    public var id: Int { index }
}
