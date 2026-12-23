import AltuneShared

@MainActor
public final class LibraryTracks {
    private let loader: Loader<LibraryTrackPage>

    init(
        _ filter: LibraryFilter,
        from detail: any DetailServer,
        signals: SearchSignals,
        readCounter: ReadCounter
    ) {
        loader = .libraryTracks(filter, from: detail, signals: signals, readCounter: readCounter)
    }

    public var view: LibraryTracksView {
        loader.view
    }

    public func rowAppeared(_ id: TrackID) async {
        await loader.rowAppeared(id)
    }

    public func retry() async {
        await loader.load()
    }

    public func retryNextPage() async {
        await loader.retryNextPage()
    }

    func loadIfNeeded() async {
        await loader.loadIfNeeded()
    }

    func refresh() async -> RequestFailure? {
        await loader.refresh()
    }
}
