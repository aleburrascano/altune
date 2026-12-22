import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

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
}
