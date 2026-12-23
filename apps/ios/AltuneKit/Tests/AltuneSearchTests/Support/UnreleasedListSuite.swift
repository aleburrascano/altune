import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import Testing

@MainActor
protocol UnreleasedListSuite {
    var rig: Rig { get }
    var artist: Hit { get }
}

extension UnreleasedListSuite {
    nonisolated func leak(_ id: String, versions: Int = 0) -> UnreleasedHit {
        UnreleasedHit(identityKey: IdentityKey(id), title: "Leak \(id)") {
            $0.versions = (0..<versions).map { UnreleasedVersion(title: "v\($0)") }
        }
    }

    nonisolated func found(_ items: [UnreleasedHit], pending: Bool = false) -> UnreleasedList {
        UnreleasedList(items: items, outcome: pending ? .pending : .answered)
    }

    nonisolated func asked(_ query: String) -> FakeDetailServer.Call {
        .artistUnreleased(Fixture.source("r1"), "Artist r1", matching: query)
    }

    func makeModel() async throws -> UnreleasedListModel {
        await rig.search.onSearch { _ in Fixture.page([Fixture.artist("r1")]) }
        return rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
    }

    func cancelledReads() async -> [String] {
        await rig.detail.log.calls.compactMap {
            if case .unreleasedCancelled(let query) = $0 { return query }
            return nil
        }
    }

    func unreleasedCalls() async -> [FakeDetailServer.Call] {
        await rig.detail.log.calls.filter {
            if case .artistUnreleased = $0 { return true }
            return false
        }
    }
}
