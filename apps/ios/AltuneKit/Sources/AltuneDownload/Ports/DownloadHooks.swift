public enum StateSource: Equatable, Sendable {
    case sse
    case poll
}

public enum EndNews: Equatable, Sendable {
    case ended(EndReport)
    case stillRunning
}

public struct DownloadReporting: Sendable {
    public typealias StateShown = @MainActor (_ matchesServer: Bool) -> Void
    public typealias EndKnown = @MainActor (EndNews) -> Void

    let onStateChanged: @MainActor @Sendable (StateSource) -> StateShown
    let onEnding: @MainActor @Sendable (TrackID) -> EndKnown

    public init(
        onStateChanged: @escaping @MainActor @Sendable (StateSource) -> StateShown,
        onEnding: @escaping @MainActor @Sendable (TrackID) -> EndKnown
    ) {
        self.onStateChanged = onStateChanged
        self.onEnding = onEnding
    }

    package static let silent = DownloadReporting(
        onStateChanged: { _ in { _ in } }, onEnding: { _ in { _ in } })
}

public struct DownloadHooks: Sendable {
    let onLibraryChanged: @MainActor @Sendable () -> Void
    let onAudioReplaced: @MainActor @Sendable (TrackID) -> Void
    let reporting: DownloadReporting

    public init(
        onLibraryChanged: @escaping @MainActor @Sendable () -> Void,
        onAudioReplaced: @escaping @MainActor @Sendable (TrackID) -> Void,
        reporting: DownloadReporting
    ) {
        self.onLibraryChanged = onLibraryChanged
        self.onAudioReplaced = onAudioReplaced
        self.reporting = reporting
    }
}
