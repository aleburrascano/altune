import AltuneShared
import Foundation

/// Deletes many tracks with at most `concurrency` requests in flight, as the Expo app does.
/// A track the server says is already gone counts as deleted: the person wanted it gone.
struct BulkDelete: Sendable {
    static let concurrency = 4
    /// No request starts after this long; the ones in flight finish.
    static let deadline: TimeInterval = 60

    let library: any LibraryContentServer
    let clock: any WallClock

    func run(_ trackIDs: [String]) async -> BulkDeleteResult {
        var seen: Set<String> = []
        let ids = trackIDs.filter { seen.insert($0).inserted }
        let expiry = clock.now().addingTimeInterval(Self.deadline)
        var queue = ids[...]
        var deleted: [String] = []
        var failures: [String: RequestFailure] = [:]
        var stopped = false

        await withTaskGroup(of: (String, RequestFailure?).self) { group in
            var inFlight = 0
            while true {
                while inFlight < Self.concurrency, !Task.isCancelled, clock.now() < expiry {
                    guard let id = queue.popFirst() else { break }
                    group.addTask { [library] in (id, await Self.delete(id, on: library)) }
                    inFlight += 1
                }
                guard inFlight > 0, let (id, failure) = await group.next() else { break }
                inFlight -= 1
                switch failure {
                case nil:
                    deleted.append(id)
                case .some(.cancelled):
                    stopped = true
                case .some(let failure):
                    failures[id] = failure
                }
            }
        }
        return BulkDeleteResult(
            requested: ids.count,
            deletedIDs: deleted,
            failures: failures,
            cancelled: stopped || Task.isCancelled
        )
    }

    private static func delete(
        _ id: String,
        on library: any LibraryContentServer
    ) async -> RequestFailure? {
        do throws(RequestFailure) {
            try await library.deleteTrack(id: id)
            return nil
        } catch {
            return error.isGone ? nil : error
        }
    }
}
