import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class FavoritesModel {
    public private(set) var state: Load<FavoritesView> = .loading
    public private(set) var removeFailure: String?

    @ObservationIgnored public var onRemoved: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let signals: SearchSignals
    init(marks: FavoriteMarks, signals: SearchSignals) {
        self.marks = marks
        self.signals = signals
    }

    public func load() async {
        state = .loading
        await fetch()
    }

    public func refresh() async {
        guard state.value != nil else { return await load() }
        await fetch()
    }

    package var waitingReads: Int {
        marks.waitingReads
    }

    public func isRemoving(_ entry: FavoriteEntry) -> Bool {
        marks.isBusy(entry.key)
    }

    public func remove(_ entry: FavoriteEntry) async {
        guard marks.begin(entry.key) else { return }
        removeFailure = nil
        defer { marks.end(entry.key) }
        do throws(RequestFailure) {
            try await marks.favorites.remove(entry.ref)
        } catch {
            removeFailure = FailureMessage.text(error, Strings.Favorites.Remove.failed(reason:))
            return
        }
        marks.showRemoved(entry.key)
        await fetch()
        await onRemoved?()
    }

    private func fetch() async {
        await marks.read { answer in
            show(answer)
            return ReadEnded.read
        }
    }

    private func show(_ answer: Result<FavoriteList, RequestFailure>) {
        do throws(RequestFailure) {
            state = .loaded(FavoritesView(list: try answer.get()))
        } catch {
            if state.reports(error) { signals.report(.readFavorites, error) }
            state = state.after(error)
        }
    }
}
