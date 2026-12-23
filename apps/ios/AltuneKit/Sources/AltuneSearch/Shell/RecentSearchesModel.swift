import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class RecentSearchesModel {
    private var entries: Load<[HistoryEntry]> = .loading

    public var list: RecentList {
        RecentList(entries)
    }
    public private(set) var isClearing = false
    public private(set) var clearFailure: String?
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let loads = ReadSite<ReadEnded>()
    @ObservationIgnored private let clears = ReadSite<ReadEnded>()
    @ObservationIgnored private let writes: WriteMarks<HistoryWrite>

    init(search: any SearchServer, readCounter: ReadCounter, signals: SearchSignals = .silent) {
        self.search = search
        self.signals = signals
        reads = ReadQueue(readCounter: readCounter)
        writes = WriteMarks(readCounter: readCounter)
    }

    func load() async {
        await readInTurn()
    }

    @discardableResult
    private func readInTurn() async -> ReadEnded {
        await reads.run(at: loads) { _ in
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
        let failure = await writes.write(.record) { writing in await send(query, writing) }
        if let failure { signals.report(.recordSearch, failure) }
        await load()
    }

    public func clear() async {
        guard let before = entries.clearable(isClearing: isClearing) else { return }
        isClearing = true
        await reads.run(at: clears) { _ in
            await clearThenRead(before)
            return ReadEnded.read
        }
        isClearing = false
    }

    private func clearThenRead(_ before: [HistoryEntry]) async {
        clearFailure = nil
        let clearing = HistoryClearing(before: before)
        entries = clearing.shownFirst
        let failure = await writes.write(.clear) { writing in await clear(writing) }
        let cleared = failure == nil
        if let failure {
            entries = clearing.shownOnFailure
            clearFailure = FailureMessage.text(failure, Strings.Search.Recent.Clear.failed(reason:))
        }
        await read()
        if cleared { signals.historyRead(entries.value?.count ?? 0, true) }
    }

    private func send(_ query: String, _ writing: Writing) async -> RequestFailure? {
        do throws(RequestFailure) {
            try await search.record(query: query, writing)
            return nil
        } catch {
            return error
        }
    }

    private func clear(_ writing: Writing) async -> RequestFailure? {
        do throws(RequestFailure) {
            try await search.clearHistory(writing)
            return nil
        } catch {
            return error
        }
    }
}
