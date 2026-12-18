import AltuneSearch
import AltuneSearchTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct RowFailureTests {
    let rig = Rig()

    @Test("a save that works again clears its own failure and leaves another row's")
    func eachRowKeepsItsOwnFailure() async {
        let rows = rig.rowActions()
        await rig.favorites.failChanges(with: .refused(.server))
        await rows.toggleFavorite(Fixture.track("t2"))
        let favouriteFailure = rows.failure
        await rig.library.failAdding(titles: ["Song t1"])
        await rows.save(Fixture.track("t1"))
        #expect(rows.failure != favouriteFailure)

        await rig.library.failAdding(titles: [])
        await rows.save(Fixture.track("t1"))

        #expect(favouriteFailure != nil)
        #expect(rows.failure == favouriteFailure)
    }
}
