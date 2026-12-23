import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import Testing

@MainActor
@Suite("A removal failure ends when a heart tap changes its favourite", .timeLimit(.minutes(1)))
struct HeartRemovalFailureTests {
    private struct Refused {
        let model: FavoritesModel
        let rows: RowActions
        let hit: Hit
    }

    let rig = Rig()

    private func refusedRemoval() async -> Refused {
        let ref = FavoriteRef(kind: .track, title: "Song")
        let entry = FakeFavoritesServer.entry(ref)
        await rig.favorites.holding([entry])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await model.load()
        await rig.favorites.failChanges(with: .refused(.server))
        await model.remove(entry)
        #expect(model.removeFailure != nil)
        await rig.favorites.failChanges(with: nil)
        return Refused(
            model: model, rows: rows,
            hit: Hit(kind: .track, title: "Song") {
                $0.favoriteKey = entry.key
                $0.sources = []
            })
    }

    @Test("a heart tap that removes and one that re-adds leave no removal failure")
    func removedAndAddedByHeart() async {
        let refused = await refusedRemoval()
        let (model, rows, hit) = (refused.model, refused.rows, refused.hit)

        await rows.toggleFavorite(hit)
        await rows.toggleFavorite(hit)

        #expect(model.state.value?.countText == "1 favourite")
        #expect(model.removeFailure == nil)
    }

    @Test("a heart removal whose read fails, then a heart add, leave no removal failure")
    func removedByHeartWhileOffline() async {
        let refused = await refusedRemoval()
        let (model, rows, hit) = (refused.model, refused.rows, refused.hit)
        await rig.favorites.failList(with: .offline)

        await rows.toggleFavorite(hit)
        await rig.favorites.failList(with: nil)
        await rows.toggleFavorite(hit)

        #expect(model.state.value?.countText == "1 favourite")
        #expect(model.removeFailure == nil)
    }
}
