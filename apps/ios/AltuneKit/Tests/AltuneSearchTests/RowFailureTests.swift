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

    @Test(
        "a retry the server does not need says why",
        arguments: [
            (
                RetryOutcome.notFailed,
                "This song is no longer marked as failed, so there is nothing to retry."
            ),
            (.gone, "This song is no longer in your library."),
        ]
    )
    func retryNotNeeded(outcome: RetryOutcome, words: String) async {
        let rows = rig.rowActions()
        await rig.library.answerRetries(with: outcome)

        await rows.save(Fixture.track("t1", owned: Fixture.owned(.failed)))

        #expect(rows.failure == words)
    }

    @Test("a favourite that does not fit goes back and says the favourites are full")
    func favouritesFull() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rows.loadFavorites()
        await rig.favorites.fillUp()

        await rows.toggleFavorite(hit)

        #expect(!rows.isFavorite(hit))
        #expect(rows.failure == "Your favourites are full. Remove one to add another.")
    }
}
