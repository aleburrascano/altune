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

    public func isRemoving(_ entry: FavoriteEntry) -> Bool {
        marks.isBusy(entry.key)
    }

    public func remove(_ entry: FavoriteEntry) async {
        guard marks.begin(entry.key) else { return }
        removeFailure = nil
        defer { marks.end(entry.key) }
        do throws(RequestFailure) {
            try await marks.favorites.remove(FavoriteRef(entry))
        } catch {
            if error != .cancelled {
                removeFailure = Strings.Favorites.Remove.failed(reason: error.reason)
            }
            return
        }
        marks.showRemoved(entry.key)
        await fetch()
        await onRemoved?()
    }

    private func fetch() async {
        do throws(RequestFailure) {
            state = .loaded(FavoritesView(list: try await marks.list()))
        } catch .cancelled {
            if state.value == nil { state = .loading }
        } catch {
            if state.value == nil {
                state = .failed(error)
            } else {
                signals.report(.readFavorites, error)
            }
        }
    }
}
