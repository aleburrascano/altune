import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class FavoritesModel {
    private var asked: Load<FavoriteList> = .loading
    private var removeFailures = RowErrors()
    public private(set) var refreshFailure: String?

    @ObservationIgnored public var onRemoved: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let signals: SearchSignals
    init(marks: FavoriteMarks, signals: SearchSignals) {
        self.marks = marks
        self.signals = signals
    }

    public var removeFailure: String? {
        removeFailures.latest(listed: state.value)
    }

    public var state: Load<FavoritesView> {
        marks.favorites(asked)
    }

    public func load() async {
        let before = asked
        asked = .loading
        let ended = await fetch()
        asked = ended.shown(asked, before: before)
    }

    public func refresh() async {
        guard asked.refreshable != nil else { return await load() }
        let failure = await pull()
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
    }

    package var waitingReads: Int {
        marks.waitingReads
    }

    public func isRemoving(_ entry: FavoriteEntry) -> Bool {
        marks.isBusy(entry.key)
    }

    public func remove(_ entry: FavoriteEntry) async {
        guard marks.begin(entry.key) else { return }
        removeFailures.set(.favorite(entry.key), nil)
        defer { marks.end(entry.key) }
        let failure = await marks.remove(entry.ref, key: entry.key, showsFirst: false)
        removeFailures.set(.favorite(entry.key), FailureMessage.favoriteRemove(failure))
        guard failure == nil else { return }
        let unread = await pull()
        refreshFailure = FailureMessage.refresh(after: unread, shown: refreshFailure)
        await onRemoved?()
    }

    private func pull() async -> RequestFailure? {
        await marks.read { answer in
            show(answer)
            guard case .failure(let failure) = answer else { return nil }
            return failure
        }
    }

    @discardableResult
    private func fetch() async -> ReadEnded {
        await marks.read { answer in
            show(answer)
            return ReadEnded.read
        }
    }

    private func show(_ answer: Result<FavoriteList, RequestFailure>) {
        do throws(RequestFailure) {
            asked = .loaded(try answer.get())
            refreshFailure = nil
        } catch {
            if asked.reports(error) { signals.report(.readFavorites, error) }
            asked = asked.after(error)
        }
    }
}
