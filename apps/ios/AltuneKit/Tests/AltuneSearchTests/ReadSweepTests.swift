import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Observation
import Testing

private actor Counter {
    private var made = 0

    func next() -> Int {
        made += 1
        return made
    }
}

@MainActor
@Observable
private final class Done {
    var isSet = false
}

private func favorite(_ title: String) -> FavoriteEntry {
    FakeFavoritesServer.entry(
        FavoriteRef(
            kind: .other, title: title, subtitle: nil, imageURL: nil, source: nil,
            section: .track))
}

private func isList(_ call: FakeFavoritesServer.Call) -> Bool {
    call == .list
}

@MainActor
@Suite(
    "Every list a page reads lands in the order asked, and a cancelled read changes nothing",
    .timeLimit(.minutes(1)))
struct ReadSweepTests {
    let rig = Rig()

    private func target(_ hit: Hit) throws -> DetailTarget {
        try #require(DetailTarget(hit: hit))
    }

    @Test(
        "a pull's favourites read that lands after a remove's read does not bring the removed one back"
    )
    func favoritesReadInOrder() async throws {
        let first = favorite("A")
        let second = favorite("B")
        await rig.favorites.holding([first, second])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: isList)
        let done = Done()
        let removing = Task {
            await model.remove(first)
            done.isSet = true
        }
        try await eventually { model.waitingReads == 1 || done.isSet }
        await gate.open()
        await pulling.finished()
        await removing.finished()

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["B"])
    }

    @Test("a cancelled enrichment read is asked again when the page comes back")
    func enrichmentAskedAgain() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        await rig.detail.set(releaseYear: .failure(.cancelled))
        let model = rig.feature.makeTrackDetail(try target(track))
        await model.load()
        model.stopPolling()
        let hit = try #require(model.resolution.hit)
        await rig.detail.set(releaseYear: .success(1999))

        await model.enrichment.load(for: hit)

        #expect(model.enrichment.enrichment.year(of: hit) == 1999)
    }

    @Test("a save's read waiting behind a pull still runs when the pull is cancelled")
    func saveReadOutlivesAPull() async throws {
        let track = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        let gate = Gate()
        let counter = Counter()
        await rig.search.onSearch { _ in
            if await counter.next() == 1 { await gate.pass() }
            if Task.isCancelled { return .failure(.cancelled) }
            return .success(Fixture.page([saved]))
        }

        let pulling = Task { await results.refresh() }
        try await rig.search.log.waitForCalls(
            2,
            matching: {
                if case .search = $0 { return true }
                return false
            })
        let saving = Task { await model.rows.save(track) }
        try await rig.library.log.waitForCalls(1)
        try await rig.search.log.waitForCalls(
            3,
            matching: {
                if case .unreleased = $0 { return true }
                return false
            })
        pulling.cancel()
        await pulling.finished()
        await saving.finished()
        results.stopPolling()

        #expect(!model.rows.isSaving(track))
    }

    @Test("a cancelled refresh leaves a failed list's message on screen")
    func cancelledKeepsAFailedList() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        await rig.detail.set(related: .failure(.refused(.server)))
        let model = rig.feature.makeTrackDetail(try target(track))
        await model.load()
        model.stopPolling()
        await rig.detail.set(related: .failure(.cancelled))

        await model.refresh()
        model.stopPolling()

        #expect(model.related.state == .failed(.refused(.server)))
    }
}
