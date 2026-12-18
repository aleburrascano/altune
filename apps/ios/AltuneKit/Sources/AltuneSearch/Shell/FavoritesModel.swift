import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class FavoritesModel {
    public private(set) var state: Load<FavoritesView> = .loading
    public private(set) var removeFailure: String?

    @ObservationIgnored public var onRemoved: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored private let favorites: any FavoritesServer
    @ObservationIgnored private let signals: SearchSignals
    private var removing: Set<FavoriteKey> = []

    init(favorites: any FavoritesServer, signals: SearchSignals) {
        self.favorites = favorites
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
        removing.contains(entry.key)
    }

    public func remove(_ entry: FavoriteEntry) async {
        guard !removing.contains(entry.key) else { return }
        removing.insert(entry.key)
        removeFailure = nil
        defer { removing.remove(entry.key) }
        do throws(RequestFailure) {
            try await favorites.remove(FavoriteRef(entry))
        } catch {
            if error != .cancelled {
                removeFailure = Strings.Favorites.Remove.failed(reason: error.reason)
            }
            return
        }
        await fetch()
        await onRemoved?()
    }

    private func fetch() async {
        do throws(RequestFailure) {
            state = .loaded(FavoritesView(list: try await favorites.list()))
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
