import Testing

@Suite(.timeLimit(.minutes(1)))
struct FavoritesActionEventsTests {
    @Test("[favorites.item.open] the control records its catalog id")
    func favoritesItemOpen() {
        ActionEventAssert.recorded("favorites.item.open")
    }

    @Test("[favorites.item.remove] the control records its catalog id")
    func favoritesItemRemove() {
        ActionEventAssert.recorded("favorites.item.remove")
    }
}
