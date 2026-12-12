public enum PlaylistChangeKind: Equatable, Sendable {
    case create
    case rename
    case add
    case remove
    case delete
    case reorder
}

public struct LibrarySignals: Sendable {
    public typealias Finish = @MainActor @Sendable (_ succeeded: Bool) -> Void
    public typealias FinishSelection = @MainActor @Sendable (_ done: Int, _ failed: Int) -> Void

    public var playlistChange: @MainActor @Sendable (_ kind: PlaylistChangeKind) -> Finish
    public var selectionDelete: @MainActor @Sendable (_ items: Int) -> FinishSelection

    public init(
        playlistChange: @escaping @MainActor @Sendable (PlaylistChangeKind) -> Finish = { _ in
            { _ in }
        },
        selectionDelete: @escaping @MainActor @Sendable (Int) -> FinishSelection = { _ in
            { _, _ in }
        }
    ) {
        self.playlistChange = playlistChange
        self.selectionDelete = selectionDelete
    }

    public static let silent = LibrarySignals()
}
