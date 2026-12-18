import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("An add from search is told once, with the search behind it", .timeLimit(.minutes(1)))
struct SearchResultAddedTests {
    private let rig = Rig()
    private let seen = Seen()

    private var feature: SearchFeature {
        SearchFeature(
            servers: SearchServers(
                search: rig.search, detail: rig.detail, favorites: rig.favorites,
                library: rig.library),
            playback: rig.playback, clock: rig.clock, signals: seen.signals,
            makeEventID: { Rig.eventID })
    }

    @Test("[discover.result.add] an add from a search result tells the port once")
    func addFromSearchSignalsResultAdded() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1")], query: request.query)
        }
        await model.submit("daft")

        await model.rows.save(Fixture.track("t1"))

        #expect(seen.added == ["\(Fixture.track("t1").title)@search-1"])
    }

    @Test("[discover.result.add] an add that does not come from search signals no result")
    func addOutsideSearchSignalsNothing() async {
        let outside = feature.makeTrackDetail(
            DetailTarget(
                kind: .track, source: HitSource(provider: "d", externalID: "t1"), query: "q")
        ).rows

        await outside.save(Fixture.track("t1"))

        #expect(seen.created.count == 1)
        #expect(seen.added.isEmpty)
    }

    @Test("[discover.result.add] a refused add from search signals no result")
    func refusedAddSignalsNothing() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1")], query: request.query)
        }
        await model.submit("daft")
        await rig.library.fail(with: .offline)

        await model.rows.save(Fixture.track("t1"))

        #expect(seen.failed == [.network])
        #expect(seen.added.isEmpty)
    }

    @Test("[discover.result.add] every add signals the search id the refresh before it issued")
    func addsAfterRefreshSignalTheNewSearchID() async {
        let model = feature.makeSearchModel()
        let issued = IssuedIDs()
        await rig.search.onSearch { request in
            Fixture.page(
                [Fixture.track("t1"), Fixture.track("t2")], query: request.query,
                searchID: issued.next())
        }
        await model.submit("daft")

        await model.rows.save(Fixture.track("t1"))
        #expect(seen.listed.map(\.searchID) == ["id-1", "id-2"])
        await model.rows.save(Fixture.track("t2"))
        #expect(seen.listed.map(\.searchID) == ["id-1", "id-2", "id-3"])

        let title = { Fixture.track($0).title }
        #expect(seen.added == ["\(title("t1"))@id-1", "\(title("t2"))@id-2"])
    }

    @Test("[discover.result.add] a detail opened after an add signals its own add")
    func detailAfterAddSignals() async throws {
        let model = feature.makeSearchModel()
        let issued = IssuedIDs()
        await rig.search.onSearch { request in
            Fixture.page(
                [Fixture.track("t1"), Fixture.track("t2")], query: request.query,
                searchID: issued.next())
        }
        await model.submit("daft")
        await model.rows.save(Fixture.track("t1"))
        #expect(seen.listed.map(\.searchID) == ["id-1", "id-2"])
        let hit = Fixture.track("t2")
        let target = DetailTarget(hit: hit, searchID: model.rows.originSearchID)

        await feature.makeTrackDetail(try #require(target)).rows.save(hit)

        #expect(seen.added.last == "\(hit.title)@id-2")
    }

    @Test("[discover.result.add] a result on a page loaded later is listed before it is added")
    func loadMoreIsListed() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            request.offset == 0
                ? Fixture.page([Fixture.track("t1"), Fixture.track("t2")], hasMore: true)
                : Fixture.page([Fixture.track("t3")], offset: 2)
        }
        await model.submit("daft")
        #expect(seen.listed.map(\.count) == [2])

        await model.results?.loadMore()

        #expect(seen.listed.map(\.count) == [2, 3])
        #expect(seen.listed.map(\.searchID) == ["search-1", "search-1"])
    }

    @Test("the results are listed when they load, and shown once however many rows appear")
    func listedOnLoadShownOnce() async {
        let model = feature.makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1"), Fixture.track("t2")], query: request.query)
        }
        await model.submit("daft")
        #expect(seen.listed.map(\.count) == [2])
        #expect(seen.shown.isEmpty)

        model.results?.rowAppeared()
        model.results?.rowAppeared()

        #expect(seen.listed.map(\.count) == [2])
        #expect(seen.shown.count == 1)
    }
}
