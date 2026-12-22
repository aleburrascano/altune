import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@Sendable private func isFavoriteAdd(_ call: FakeFavoritesServer.Call) -> Bool {
    if case .add = call { return true }
    return false
}

@Sendable private func isFavoriteRemove(_ call: FakeFavoritesServer.Call) -> Bool {
    if case .remove = call { return true }
    return false
}

@Sendable private func isWrongAlbum(_ call: FakeDetailServer.Call) -> Bool {
    if case .wrongAlbum = call { return true }
    return false
}

private let entry = FakeFavoritesServer.entry(
    FavoriteRef(
        kind: .other, title: "A", subtitle: nil, imageURL: nil, source: nil, section: .track))

@MainActor
@Suite(
    "An action takes its old error away as it starts, and a write that works takes it away",
    .timeLimit(.minutes(1)))
struct ErrorClearTests {
    let rig = Rig()

    @Test("a favourite tap after a refused one takes the old error away while it is sent")
    func favouriteClearsAsItStarts() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.favorites.failChanges(with: .refused(.server))
        await ended { await rows.toggleFavorite(hit) }
        let failed = rows.error(for: hit)
        await rig.favorites.failChanges(with: nil)
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let toggling = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(2, matching: isFavoriteAdd)
        let during = rows.error(for: hit)
        await gate.open()
        await toggling.finished()

        #expect(failed != nil)
        #expect(during == nil)
    }

    @Test("a save after a refused one takes the old error away while it is sent")
    func saveClearsAsItStarts() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.library.fail(with: .refused(.server))
        await ended { await rows.save(hit) }
        let failed = rows.error(for: hit)
        await rig.library.fail(with: nil)
        let gate = Gate()
        await rig.library.hold(behind: gate)

        let saving = Task { await rows.save(hit) }
        try await rig.library.log.waitForCalls(2)
        let during = rows.error(for: hit)
        await gate.open()
        await saving.finished()

        #expect(failed != nil)
        #expect(during == nil)
    }

    @Test(
        "a heart removal that works takes away a refused removal's failure, though its read fails")
    func heartRemovalClearsTheRemoveFailure() async throws {
        let hit = Fixture.track("t1")
        let feature = rig.feature
        let rows = feature.makeSearchModel().rows
        await ended { await rows.toggleFavorite(hit) }
        let model = feature.makeFavoritesModel()
        await ended { await model.load() }
        let entry = try #require(model.state.value?.groups.flatMap(\.entries).first)
        await rig.favorites.failChanges(with: .refused(.server))
        await ended { await model.remove(entry) }
        let failed = model.removeFailure
        await rig.favorites.failChanges(with: nil)
        await rig.favorites.failList(with: .offline)
        await ended { await rows.toggleFavorite(hit) }
        await rig.favorites.failList(with: nil)
        await rig.favorites.holding([entry])

        await ended { await model.load() }

        #expect(failed != nil)
        #expect(model.state.value?.groups.flatMap(\.entries).map(\.key) == [entry.key])
        #expect(model.removeFailure == nil)
    }

    @Test("a wrong-album report sent again after a failed one takes the old error away while sent")
    func wrongAlbumClearsAsItStarts() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let page = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await ended { await page.load() }
        let shown = try #require(page.resolution.hit)
        await rig.detail.set(wrongAlbum: .failure(.offline))
        await ended { await page.wrongAlbum.report(shown) }
        let failed = page.wrongAlbum.failure
        await rig.detail.set(wrongAlbum: .success(()))
        let gate = Gate()
        await rig.detail.holdWrongAlbum(behind: gate)

        let sending = Task { await page.wrongAlbum.report(shown) }
        try await rig.detail.log.waitForCalls(2, matching: isWrongAlbum)
        let during = page.wrongAlbum.failure
        await gate.open()
        await sending.finished()

        #expect(failed != nil)
        #expect(during == nil)
    }

    @Test(
        "a favourites removal tried again after a refused one takes the old failure away while sent"
    )
    func removalClearsAsItStarts() async throws {
        await rig.favorites.holding([entry])
        let model = rig.feature.makeFavoritesModel()
        await ended { await model.load() }
        let listed = try #require(model.state.value?.groups.flatMap(\.entries).first)
        await rig.favorites.failChanges(with: .refused(.server))
        await ended { await model.remove(listed) }
        let failed = model.removeFailure
        await rig.favorites.failChanges(with: nil)
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let removing = Task { await model.remove(listed) }
        try await rig.favorites.log.waitForCalls(2, matching: isFavoriteRemove)
        let during = model.removeFailure
        await gate.open()
        await removing.finished()

        #expect(failed != nil)
        #expect(during == nil)
    }

    @Test("a favourites load that works takes away the failure of a pull before it")
    func favouritesLoadClearsThePullFailure() async {
        await rig.favorites.holding([entry])
        let model = rig.feature.makeFavoritesModel()
        await ended { await model.load() }
        await rig.favorites.failList(with: .offline)
        await ended { await model.refresh() }
        let failed = model.refreshFailure
        await rig.favorites.failList(with: nil)

        await ended { await model.load() }

        #expect(failed != nil)
        #expect(model.refreshFailure == nil)
    }
}
