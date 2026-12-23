import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

@MainActor
@Suite("A favourite being removed is marked in the view", .timeLimit(.minutes(1)))
struct FavoriteRemovingTests {
    let rig = Rig()

    @Test("a favourite being removed is marked as removing, and the others are not")
    func removingMarksItsEntry() async throws {
        let kept = FakeFavoritesServer.entry(FavoriteRef(kind: .track, title: "Keep"))
        let gone = FakeFavoritesServer.entry(FavoriteRef(kind: .track, title: "Gone"))
        await rig.favorites.holding([kept, gone])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let removing = Task { await model.remove(gone) }
        try await rig.favorites.log.waitForCalls(2)
        let whileRemoving = model.state.value
        await gate.open()
        await removing.finished()

        #expect(whileRemoving?.isRemoving(gone) == true)
        #expect(whileRemoving?.isRemoving(kept) == false)
        #expect(model.state.value?.isRemoving(gone) == false)
    }
}
