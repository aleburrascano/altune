import AltuneShared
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

    /// What happened, once it has: the summary or the failure.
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

/// The two Settings actions that change data on the server. Clearing the history cannot be
/// undone, so the screen asks first; this model only runs it.
@MainActor
@Observable
public final class MaintenanceModel {
    /// A backfill that has not finished after this many pages is stopped, not left to run on.
    static let maximumBackfillPages = 1000

    public private(set) var backfill = MaintenanceState.idle
    public private(set) var history = MaintenanceState.idle

    @ObservationIgnored private let server: any MaintenanceServer

    init(server: any MaintenanceServer) {
        self.server = server
    }

    /// Resolves featured artists across the whole library, one page after another.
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
                backfill = .failed(error.message(whileTrying: "update featured artists"))
                return
            }
            total = BackfillTotal(
                scanned: total.scanned + page.scanned, updated: total.updated + page.updated)
            guard page.truncated else {
                backfill = .done(LibraryDisplay.backfillSummary(total))
                return
            }
            // A page that does not move forward would repeat for ever.
            guard page.nextOffset > offset else { break }
            offset = page.nextOffset
        }
        backfill = .failed(
            "Couldn't finish updating featured artists. "
                + "\(LibraryDisplay.backfillSummary(total)) Try again.")
    }

    public func clearSearchHistory() async {
        guard history != .running else { return }
        history = .running
        do throws(RequestFailure) {
            try await server.clearSearchHistory()
            history = .done("Search history cleared.")
        } catch {
            history = .failed(error.message(whileTrying: "clear the search history"))
        }
    }
}
