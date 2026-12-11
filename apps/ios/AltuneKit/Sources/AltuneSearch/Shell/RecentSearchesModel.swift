import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class RecentSearchesModel {
    public private(set) var entries: Load<[HistoryEntry]> = .loading
    public private(set) var isClearing = false
    public private(set) var clearFailure: String?

    @ObservationIgnored private let search: any SearchServer

    init(search: any SearchServer) {
        self.search = search
    }

    public func load() async {
        do throws(RequestFailure) {
            entries = .loaded(try await search.history())
        } catch .cancelled {
            return
        } catch {
            if entries.value == nil { entries = .failed(error) }
        }
    }

    public func reload() async {
        entries = .loading
        await load()
    }

    func record(_ query: String) async {
        _ = try? await search.record(query: query)
        await load()
    }

    public func clear() async {
        guard !isClearing, let before = entries.value else { return }
        isClearing = true
        clearFailure = nil
        entries = .loaded([])
        do throws(RequestFailure) {
            try await search.clearHistory()
        } catch {
            entries = .loaded(before)
            if error != .cancelled {
                clearFailure = Strings.Search.Recent.Clear.failed(reason: error.reason)
            }
        }
        isClearing = false
        await load()
    }
}
