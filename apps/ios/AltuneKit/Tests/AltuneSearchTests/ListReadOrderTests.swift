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

private func isUnreleased(_ call: FakeDetailServer.Call) -> Bool {
    if case .artistUnreleased = call { return true }
    return false
}

private func leak(_ id: String) -> UnreleasedHit {
    UnreleasedHit(identityKey: IdentityKey(id), title: "Leak \(id)")
}

@MainActor
@Suite("Reads of one list land in the order they were asked", .timeLimit(.minutes(1)))
struct ListReadOrderTests {
    let rig = Rig()

    private func target(_ hit: Hit) throws -> DetailTarget {
        try #require(DetailTarget(hit: hit))
    }

    @Test("favourites reads waiting behind a held read are sent one at a time")
    func favouritesReadsOneAtATime() async throws {
        let rows = rig.rowActions()
        let first = Gate()
        let second = Gate()
        await rig.favorites.holdNextList(behind: first)
        await rig.favorites.holdNextList(behind: second)
        let reading = Task { await rows.loadFavorites() }
        try await rig.favorites.log.waitForCalls(1, matching: { $0 == .list })
        let next = Task { await rows.loadFavorites() }
        let last = Task { await rows.loadFavorites() }

        await first.open()
        await ended(reading)
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        let sentWhileSecondHeld = await rig.favorites.log.count(matching: { $0 == .list })
        await second.open()
        await ended(next)
        await ended(last)

        #expect(sentWhileSecondHeld == 2)
        #expect(await rig.favorites.log.count(matching: { $0 == .list }) == 2)
    }

    @Test("save all stays saving until the album is read again, so a second press sends nothing")
    func saveAllWaitsForTheRead() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1"), Fixture.track("t2")]
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try target(album))
        await model.load()
        model.stopPolling()
        let gate = Gate()
        await rig.detail.holdAlbumTracks(behind: gate)

        let first = Task { await model.saveAll() }
        try await rig.library.log.waitForCalls(2)
        try await eventually { model.rows.isSaving(tracks[0]) || !model.saver.isSaving }
        let second = Task { await model.saveAll() }
        await gate.open()
        await first.finished()
        await second.finished()
        model.stopPolling()

        #expect(await rig.library.log.calls.count == 2)
    }

    @Test("tracks save all added are not offered again when the album could not be read again")
    func saveAllGuardsWhenTheReadFails() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1"), Fixture.track("t2")]
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try target(album))
        await model.load()
        model.stopPolling()
        await rig.detail.set(albumTracks: .failure(.refused(.server)))

        await model.saveAll()
        await model.saveAll()
        model.stopPolling()

        #expect(await rig.library.log.calls.count == 2)
        #expect(model.rows.row(for: tracks[0], at: 0).save?.state == .saving)
    }

    @Test("a track page's older read that lands last does not undo a newer one")
    func resolutionReadsInOrder() async throws {
        let track = Fixture.track("t1")
        let owned = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let created = Done()
        let feature = rig.feature(
            signals: SearchSignals(trackCreated: { _, _ in created.isSet = true }))
        let model = feature.makeTrackDetail(try target(track))
        await model.load()
        model.stopPolling()
        let gate = Gate()
        let counter = Counter()
        await rig.search.onSearch { _ in
            if await counter.next() == 1 {
                await gate.pass()
                return Fixture.page([track])
            }
            return Fixture.page([owned])
        }

        let pulling = Task { _ = await model.refresh() }
        try await rig.search.log.waitForCalls(
            2,
            matching: {
                if case .search = $0 { return true }
                return false
            })
        let saving = Task { await model.rows.save(track) }
        try await eventually { created.isSet }
        await gate.open()
        await pulling.finished()
        await saving.finished()
        model.stopPolling()

        #expect(model.resolution.phase == .ready(owned))
        #expect(model.rows.row(for: owned, at: 0).save?.state == .saving)
    }

    @Test("a read of recent searches started before a clear does not bring the history back")
    func recentReadsInOrder() async throws {
        let entry = HistoryEntry(query: "daft")
        await rig.search.onHistory { [entry] }
        let model = rig.searchModel()
        await model.refresh()
        let gate = Gate()
        let counter = Counter()
        await rig.search.onHistory {
            if await counter.next() == 1 {
                await gate.pass()
                return [entry]
            }
            return []
        }

        let reading = Task { await model.recent.load() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })
        let clearing = Task { await model.recent.clear() }
        try await eventually { model.recent.isClearing }
        await gate.open()
        await reading.finished()
        await clearing.finished()

        #expect(model.recent.entries == .loaded([]))
    }

    @Test("an unreleased list left before its new text was read reads it on return")
    func unreleasedReadsTheTextOnReturn() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await rig.detail.onUnreleased { query in
            .success(UnreleasedList(items: [leak(query.isEmpty ? "all" : "match")]))
        }
        let model = rig.feature.makeUnreleasedList(try target(artist))
        await model.load()

        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        model.stop()
        await model.load()
        await model.settled()
        model.stop()

        #expect(
            await rig.detail.log.calls.filter(isUnreleased)
                == [
                    .artistUnreleased(Fixture.source("r1"), "Artist r1", matching: ""),
                    .artistUnreleased(Fixture.source("r1"), "Artist r1", matching: "x"),
                ])
        #expect(model.view.rows.map(\.id) == ["match"])
    }

    @Test("a pending unreleased list left and returned to is followed again")
    func unreleasedPollsOnReturn() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await rig.detail.set(
            unreleased: .success(UnreleasedList(items: [leak("a")], isPending: true)))
        let model = rig.feature.makeUnreleasedList(try target(artist))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        model.stop()
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak("a"), leak("b")])))
        rig.clock.advance(by: 10)
        try await eventually { model.view.rows.count == 2 }
        model.stop()

        #expect(!model.view.isStillFinding)
    }
}
