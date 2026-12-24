import AltuneSearch
import AltuneSearchTesting
import Testing

@MainActor
@Suite("A row's failure shows on that row", .timeLimit(.minutes(1)))
struct RowFailureTests {
    let rig = Rig()

    @Test("a save that works again clears its own failure and leaves another row's")
    func eachRowKeepsItsOwnFailure() async throws {
        let rows = rig.rowActions()
        let saved = Fixture.track("t1")
        let favourited = Fixture.track("t2")
        await rig.favorites.failChanges(with: .refused(.server))
        await rows.toggleFavorite(favourited)
        await rig.library.failAdding(titles: ["Song t1"])
        await rows.save(saved)
        try #require(
            rows.row(for: saved, at: 0).error
                == "Couldn't save. The server had a problem. Try again.")

        await rig.library.failAdding(titles: [])
        await rows.save(saved)

        #expect(rows.row(for: saved, at: 0).error == nil)
        #expect(
            rows.row(for: favourited, at: 1).error
                == "Couldn't favourite Song t2. The server had a problem. Try again.")
    }

    @Test("two failed saves each show their own error on their own row, not on the page")
    func failuresShowOnTheirRows() async {
        let rows = rig.rowActions()
        let first = Fixture.track("t1")
        let second = Fixture.track("t2")
        let fine = Fixture.track("t3")
        await rig.library.failAdding(titles: [first.title, second.title])

        await rows.save(first)
        await rows.save(second)

        #expect(
            rows.row(for: first, at: 0).error
                == "Couldn't save. The server had a problem. Try again.")
        #expect(
            rows.row(for: second, at: 1).error
                == "Couldn't save. The server had a problem. Try again.")
        #expect(rows.row(for: fine, at: 2).error == nil)
        #expect(rows.listFailure == nil)
    }

    @Test("an unreleased song whose save fails shows the error on its own row")
    func unreleasedFailureOnItsRow() async {
        let rows = rig.rowActions()
        let leak = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Daft Punk"
            $0.audioLinks = [Fixture.source("leak")]
        }
        await rig.library.failAdding(titles: [rows.unreleasedRow(leak).saveHit.title])

        await rows.save(rows.unreleasedRow(leak).saveHit)

        #expect(
            rows.unreleasedRow(leak).error == "Couldn't save. The server had a problem. Try again.")
    }

    @Test("a favourites list that cannot be read is the page's error, not a row's")
    func listFailureOnThePage() async {
        let rows = rig.rowActions()
        await rig.favorites.failList(with: .timedOut)

        await rows.loadFavorites()

        #expect(
            rows.listFailure
                == "Couldn't load your favourites. The server took too long to answer. Try again.")
        #expect(rows.row(for: Fixture.track("t1"), at: 0).error == nil)
    }

    @Test("a song that left the library says so, and offers a save in place of the retry")
    func retryOfAGoneSong() async throws {
        let gone = "This song is no longer in your library. Save it again to get it."
        let model = rig.searchModel()
        await rig.search.onSearch { _ in
            Fixture.page([Fixture.track("t1", owned: Fixture.owned(.failed))])
        }
        await model.submit("daft")
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.downloads.answerRetries(with: .refused(why: gone))

        await model.rows.save(Fixture.track("t1", owned: Fixture.owned(.failed)))
        let shown = try #require(model.results?.firstPage?.results.first)
        model.disappear()

        #expect(model.rows.row(for: shown, at: 0).error == gone)
        #expect(model.rows.row(for: shown, at: 0).save?.state == .add)
    }

    @Test("a favourite that does not fit goes back and says the favourites are full")
    func favouritesFull() async {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rows.loadFavorites()
        await rig.favorites.fillUp()

        await rows.toggleFavorite(hit)

        #expect(!rows.row(for: hit, at: 0).favorite.isOn)
        #expect(
            rows.row(for: hit, at: 0).error
                == "Your favourites are full. Remove one to add another.")
    }
}
