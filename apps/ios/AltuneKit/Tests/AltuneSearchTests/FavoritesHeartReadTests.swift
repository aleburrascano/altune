import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@Sendable private func isAdd(_ call: FakeFavoritesServer.Call) -> Bool {
    if case .add = call { return true }
    return false
}

private func entry(_ title: String) -> FavoriteEntry {
    FakeFavoritesServer.entry(
        FavoriteRef(
            kind: .other, title: title, subtitle: nil, imageURL: nil, source: nil, section: .track))
}

@MainActor
@Suite("The favourites page shows the newest list the hearts read", .timeLimit(.minutes(1)))
struct FavoritesHeartReadTests {
    let rig = Rig()

    @Test("a hearts read after the page loaded shows its list on the page without a reload")
    func heartsReadFeedsThePage() async {
        await rig.favorites.holding([entry("A")])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await ended { await model.load() }
        let before = model.state.value?.groups.flatMap(\.entries).map(\.title)
        await rig.favorites.holding([entry("B"), entry("A")])

        await ended { await rows.loadFavorites() }

        #expect(before == ["A"])
        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title).sorted() == ["A", "B"])
    }

    @Test("a removed favourite added again is not listed while the new add is sent")
    func removedAddIsNotListedAgain() async throws {
        await rig.favorites.holding([])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        let hit = Fixture.track("t1")
        await ended { await model.load() }
        await rig.favorites.failList(with: .offline)
        await ended { await rows.toggleFavorite(hit) }
        let added = model.state.value?.groups.flatMap(\.entries).map(\.title)
        await ended { await rows.toggleFavorite(hit) }
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let adding = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(2, matching: isAdd)
        let during = model.state.value?.groups.flatMap(\.entries).map(\.title)
        await gate.open()
        await adding.finished()

        #expect(added == ["Song t1"])
        #expect(during == [])
    }

    @Test("an add a read listed is not listed again once the server dropped it and it is re-sent")
    func answeredAddIsNotListedAgain() async throws {
        await rig.favorites.holding([])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        let hit = Fixture.track("t1")
        await ended { await model.load() }
        await ended { await rows.toggleFavorite(hit) }
        let listed = model.state.value?.groups.flatMap(\.entries).map(\.title)
        await rig.favorites.holding([])
        await ended { await rows.loadFavorites() }
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let adding = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(2, matching: isAdd)
        let during = model.state.value
        await gate.open()
        await adding.finished()

        #expect(listed == ["Song t1"])
        #expect(during?.groups.flatMap(\.entries).map(\.title) == [])
        #expect(during?.countText == "0 favourites")
    }
}
