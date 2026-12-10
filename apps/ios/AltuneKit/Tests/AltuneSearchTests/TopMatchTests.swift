import AltuneSearch
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct TopMatchTests {
    let rig = Rig()

    @Test("the first hit of one search for an artist or a track is the page to open")
    func opensTheFirstHit() async throws {
        let first = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([first, Fixture.track("t2")]) }
        let model = rig.feature.makeTopMatch()

        let target = await model.find("Daft Punk")

        #expect(target == DetailTarget(hit: first))
        #expect(model.failure == nil)
        #expect(!model.isSearching)
        let searches = await rig.search.log.calls.filter(\.isSearch)
        #expect(
            searches == [
                .search(SearchRequest(query: "Daft Punk", limit: 1, kinds: [.artist, .track]))
            ])
    }

    @Test("no hit says so and opens nothing")
    func nothingFound() async {
        await rig.search.onSearch { _ in Fixture.page([]) }
        let model = rig.feature.makeTopMatch()

        let target = await model.find("Nobody")

        #expect(target == nil)
        #expect(model.failure == "Nothing came up for Nobody.")
    }

    @Test("a failed search says why and can be tried again")
    func searchFails() async {
        await rig.search.onSearch { _ in .failure(.offline) }
        let model = rig.feature.makeTopMatch()
        let failed = await model.find("Ann")
        #expect(failed == nil)
        #expect(model.failure != nil)

        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let retried = await model.find("Ann")

        #expect(retried == DetailTarget(hit: hit))
        #expect(model.failure == nil)
    }
}
