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
    @ObservationIgnored private var list: FavoriteList?
    init(marks: FavoriteMarks, signals: SearchSignals) {
        self.marks = marks
        self.signals = signals
    }

    public func load() async {
        let before = state
        state = .loading
        let ended = await fetch()
        state = ended.shown(state, before: before)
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
        let failure = await marks.remove(entry.ref, key: entry.key, showsFirst: false)
        removeFailure = FailureMessage.favoriteRemove(failure)
        guard failure == nil else { return }
        showKept()
        await fetch()
        await onRemoved?()
    }

    @discardableResult
    private func fetch() async -> ReadEnded {
        await marks.read { answer in
            show(answer)
            return ReadEnded.read
        }
    }

    private func showKept() {
        guard let list else { return }
        state = .loaded(FavoritesView(list: list.keeping(marks.keys)))
    }

    private func show(_ answer: Result<FavoriteList, RequestFailure>) {
        do throws(RequestFailure) {
            list = try answer.get()
            showKept()
        } catch {
            if state.reports(error) { signals.report(.readFavorites, error) }
            state = state.after(error)
        }
    }
}
