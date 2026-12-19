import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class FavoritesModel {
    private var asked: Load<FavoriteList> = .loading
    public private(set) var removeFailure: String?

    @ObservationIgnored public var onRemoved: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let signals: SearchSignals
    init(marks: FavoriteMarks, signals: SearchSignals) {
        self.marks = marks
        self.signals = signals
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
        guard asked.value != nil else { return await load() }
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

    private func show(_ answer: Result<FavoriteList, RequestFailure>) {
        do throws(RequestFailure) {
            asked = .loaded(try answer.get())
        } catch {
            if asked.reports(error) { signals.report(.readFavorites, error) }
            asked = asked.after(error)
        }
    }
}
