import AltuneSearch
import AltuneSearchTesting
import AltuneStrings
import Testing

@Suite(
    "An add answer keeps its entry once added, and says when favourites are full",
    .timeLimit(.minutes(1)))
struct FavoriteAddOutcomeTests {
    @Test(
        "an added favourite is kept and says nothing, a full one is dropped and says favourites are full"
    )
    func outcomes() {
        let hit = Fixture.track("t1")
        let entry = FakeFavoritesServer.entry(
            FavoriteRef(kind: .other, title: "A") { $0.section = .track })
        let none = FavoriteAdds()

        #expect(none.after(.added, adding: entry) != none)
        #expect(none.after(.full, adding: entry) == none)
        #expect(hit.favoriteMessage(added: .success(.added)) == nil)
        #expect(hit.favoriteMessage(added: .success(.full)) == Strings.Search.Favorite.Full.failed)
    }
}
