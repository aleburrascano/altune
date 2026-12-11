import AltuneShared
import AltuneStrings
import Observation

public enum MaintenanceState: Equatable, Sendable {
    case idle
    case running
    case done(String)
    case failed(String)
}

extension MaintenanceState {
    public var isRunning: Bool {
        self == .running
    }

    public var message: String? {
        switch self {
        case .idle, .running: return nil
        case .done(let text), .failed(let text): return text
        }
    }

    public var isFailure: Bool {
        if case .failed = self { return true }
        return false
    }
}

@MainActor
@Observable
public final class MaintenanceModel {
    static let maximumBackfillPages = 1000

    public private(set) var backfill = MaintenanceState.idle
    public private(set) var history = MaintenanceState.idle

    @ObservationIgnored private let server: any MaintenanceServer

    init(server: any MaintenanceServer) {
        self.server = server
    }

    public func backfillFeatured() async {
        guard backfill != .running else { return }
        backfill = .running
        var total = BackfillTotal.none
        var offset = 0
        for _ in 0..<Self.maximumBackfillPages {
            let page: BackfillPage
            do throws(RequestFailure) {
                page = try await server.backfillFeatured(offset: offset)
            } catch {
                backfill = .failed(Strings.Settings.Featured.failed(reason: error.reason))
                return
            }
            total = BackfillTotal(
                scanned: total.scanned + page.scanned, updated: total.updated + page.updated)
            guard page.truncated else {
                backfill = .done(LibraryDisplay.backfillSummary(total))
                return
            }
            guard page.nextOffset > offset else { break }
            offset = page.nextOffset
        }
        backfill = .failed(
            Strings.Settings.Featured.Incomplete.failed(
                summary: LibraryDisplay.backfillSummary(total)))
    }

    public func clearSearchHistory() async {
        guard history != .running else { return }
        history = .running
        do throws(RequestFailure) {
            try await server.clearSearchHistory()
            history = .done(Strings.Library.SearchHistory.Cleared.status)
        } catch {
            history = .failed(Strings.Settings.ClearHistory.failed(reason: error.reason))
        }
    }
}
