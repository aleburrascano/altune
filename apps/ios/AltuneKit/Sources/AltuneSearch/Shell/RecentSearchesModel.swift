import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class RecentSearchesModel {
    public private(set) var entries: Load<[HistoryEntry]> = .loading

    public var list: RecentList {
        RecentList(entries)
    }
    public private(set) var isClearing = false
    public private(set) var clearFailure: String?
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let reads = ReadQueue()

    package var waitingReads: Int {
        reads.waiting
    }

    init(search: any SearchServer, signals: SearchSignals = .silent) {
        self.search = search
        self.signals = signals
    }

    public func load() async {
        await reads.run { await read() }
    }

    private func read() async {
        do throws(RequestFailure) {
            entries = .loaded(try await search.history())
            refreshFailure = nil
        } catch {
            switch ReadFailure(error, isShowingValue: entries.value != nil) {
            case .cancelled: return
            case .reported:
                signals.report(.readHistory, error)
                refreshFailure = FailureMessage.refresh(error)
            case .shown: entries = .failed(error)
            }
        }
    }

    public func reload() async {
        entries = .loading
        await load()
    }

    func record(_ query: String) async {
        do throws(RequestFailure) {
            try await search.record(query: query)
        } catch {
            signals.report(.recordSearch, error)
        }
        await load()
    }

    public func clear() async {
        guard !isClearing else { return }
        await reads.run { await clearThenRead() }
    }

    private func clearThenRead() async {
        guard !isClearing, let before = entries.value else { return }
        isClearing = true
        clearFailure = nil
        entries = .loaded([])
        var cleared = false
        do throws(RequestFailure) {
            try await search.clearHistory()
            cleared = true
        } catch {
            entries = .loaded(before)
            clearFailure = FailureMessage.text(error, Strings.Search.Recent.Clear.failed(reason:))
        }
        isClearing = false
        await read()
        if cleared { signals.historyRead(entries.value?.count ?? 0, true) }
    }
}
