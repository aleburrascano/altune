public enum PlaylistChangeKind: Equatable, Sendable {
    case create
    case rename
    case add
    case remove
    case delete
    case reorder
}

public typealias NextPageSignal = @MainActor @Sendable () -> @MainActor @Sendable () -> Void

public struct LibrarySignals: Sendable {
    public typealias Finish = @MainActor @Sendable (_ succeeded: Bool) -> Void
    public typealias FinishSelection = @MainActor @Sendable (_ done: Int, _ failed: Int) -> Void

    public var playlistChange: @MainActor @Sendable (_ kind: PlaylistChangeKind) -> Finish
    public var selectionDelete: @MainActor @Sendable (_ items: Int) -> FinishSelection
    public var listEndNear: NextPageSignal

    public init(
        playlistChange: @escaping @MainActor @Sendable (PlaylistChangeKind) -> Finish = { _ in
            { _ in }
        },
        selectionDelete: @escaping @MainActor @Sendable (Int) -> FinishSelection = { _ in
            { _, _ in }
        },
        listEndNear: @escaping NextPageSignal = { {} }
    ) {
        self.playlistChange = playlistChange
        self.selectionDelete = selectionDelete
        self.listEndNear = listEndNear
    }

    public static let silent = LibrarySignals()
}
