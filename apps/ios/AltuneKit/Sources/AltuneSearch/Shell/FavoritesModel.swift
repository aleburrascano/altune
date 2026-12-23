import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class FavoritesModel {
    private var asked: Load<FavoriteList> = .loading
    public private(set) var refreshFailure: String?

    @ObservationIgnored private var removed: @MainActor @Sendable () async -> Void = {}
    @ObservationIgnored private let marks: FavoriteMarks
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let pulls = ReadSite<RequestFailure?>()
    @ObservationIgnored private let fetches = ReadSite<ReadEnded>()
    init(marks: FavoriteMarks, signals: SearchSignals) {
        self.marks = marks
        self.signals = signals
    }

    public var onRemoved: (@MainActor @Sendable () async -> Void)? {
        get { removed }
        set {
            guard let newValue else {
                removed = {}
                return
            }
            removed = newValue
        }
    }

    public var removeFailure: String? {
        marks.removeFailures.latest(listed: state.value)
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

    public func isRemoving(_ entry: FavoriteEntry) -> Bool {
        marks.isBusy(entry.key)
    }

    public func remove(_ entry: FavoriteEntry) async {
        guard marks.begin(entry.key) else { return }
        marks.setRemoveFailure(entry.key, nil)
        defer { marks.end(entry.key) }
        let failure = await marks.remove(entry.ref, key: entry.key, showsFirst: false)
        marks.setRemoveFailure(entry.key, FailureMessage.favoriteRemove(failure))
        guard failure == nil else { return }
        let unread = await pull()
        refreshFailure = FailureMessage.refresh(after: unread, shown: refreshFailure)
        await removed()
    }

    private func pull() async -> RequestFailure? {
        await marks.read(at: pulls) { answer in
            show(answer)
            guard case .failure(let failure) = answer else { return nil }
            return failure
        }
    }

    @discardableResult
    private func fetch() async -> ReadEnded {
        await marks.read(at: fetches) { answer in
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
