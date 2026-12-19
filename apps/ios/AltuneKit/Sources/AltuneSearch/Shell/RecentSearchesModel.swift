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
        await readInTurn()
    }

    @discardableResult
    private func readInTurn() async -> ReadEnded {
        await reads.run { _ in
            await read()
            return ReadEnded.read
        }
    }

    private func read() async {
        do throws(RequestFailure) {
            entries = .loaded(try await search.history())
            refreshFailure = nil
        } catch {
            if entries.reports(error) {
                signals.report(.readHistory, error)
                refreshFailure = FailureMessage.refresh(error)
            }
            entries = entries.after(error)
        }
    }

    public func reload() async {
        let before = entries
        entries = .loading
        let ended = await readInTurn()
        entries = ended.shown(entries, before: before)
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
        guard let before = entries.clearable(isClearing: isClearing) else { return }
        isClearing = true
        await reads.run { _ in
            await clearThenRead(before)
            return ReadEnded.read
        }
        isClearing = false
    }

    private func clearThenRead(_ before: [HistoryEntry]) async {
        clearFailure = nil
        let clearing = HistoryClearing(before: before)
        entries = clearing.shownFirst
        var cleared = false
        do throws(RequestFailure) {
            try await search.clearHistory()
            cleared = true
        } catch {
            entries = clearing.shownOnFailure
            clearFailure = FailureMessage.text(error, Strings.Search.Recent.Clear.failed(reason:))
        }
        await read()
        if cleared { signals.historyRead(entries.value?.count ?? 0, true) }
    }
}
