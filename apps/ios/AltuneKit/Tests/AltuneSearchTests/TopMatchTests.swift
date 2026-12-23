import AltuneSearch
import AltuneSearchTesting
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

private let songT1Page = DetailTarget(
    kind: .track, source: Fixture.source("t1"), query: "Song t1 Daft Punk", searchID: "search-1")

@MainActor
@Suite("A name opens the page of its top match", .timeLimit(.minutes(1)))
struct TopMatchTests {
    let rig = Rig()

    @Test("the first hit of one search for an artist or a track is the page to open")
    func opensTheFirstHit() async throws {
        let first = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([first, Fixture.track("t2")]) }
        let model = rig.feature.makeTopMatch()

        model.explore("Daft Punk")
        try await eventually { model.match != nil }

        #expect(model.match == songT1Page)
        #expect(model.missing == nil)
        #expect(model.failure == nil)
        #expect(!model.isSearching)
        let searches = await rig.search.log.calls.filter(\.isSearch)
        #expect(
            searches == [
                .search(SearchRequest(query: "Daft Punk", limit: 1, kinds: [.artist, .track]))
            ])
    }

    @Test("no hit says so as the web does, which is not a failure, and opens nothing")
    func nothingFound() async throws {
        await rig.search.onSearch { _ in Fixture.page([]) }
        let model = rig.feature.makeTopMatch()

        model.explore("Nobody")
        try await eventually { model.missing != nil }

        #expect(model.match == nil)
        #expect(model.missing == "Nothing found for Nobody.")
        #expect(model.failure == nil)
    }

    @Test("leaving the page while the search runs opens nothing")
    func cancelledSearchOpensNothing() async throws {
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([Fixture.track("t1")])
        }
        let model = rig.feature.makeTopMatch()

        model.explore("Daft Punk")
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        model.cancel()
        await gate.open()
        try await eventually { !model.isSearching }

        #expect(model.match == nil)
        #expect(!model.isSearching)
        #expect(model.missing == nil)
        #expect(model.failure == nil)
    }

    @Test("exploring again after leaving, while the left search still runs, sends no second search")
    func exploreAgainWhileTheLeftSearchRuns() async throws {
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.passEvenIfCancelled()
            return Fixture.page([Fixture.track("t1")])
        }
        let model = rig.feature.makeTopMatch()

        model.explore("Daft Punk")
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        model.cancel()
        model.explore("Daft Punk")
        _ = await rig.search.log.calls
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track(request.query == "Air" ? "t3" : "t2")])
        }
        await gate.open()
        try await eventually { !model.isSearching }
        model.explore("Air")
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        try await eventually { model.match != nil }

        #expect(await rig.search.log.count(matching: { $0.isSearch }) == 2)
        #expect(
            model.match
                == DetailTarget(
                    kind: .track, source: Fixture.source("t3"), query: "Song t3 Daft Punk",
                    searchID: "search-1"))
    }

    @Test("a search that is not cancelled opens the match")
    func exploreOpensTheMatch() async throws {
        let first = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([first]) }
        let model = rig.feature.makeTopMatch()

        model.explore("Daft Punk")
        try await eventually { model.match != nil }

        #expect(model.match == songT1Page)
    }

    @Test("a failed search says why and can be tried again")
    func searchFails() async throws {
        await rig.search.onSearch { _ in .failure(.offline) }
        let model = rig.feature.makeTopMatch()
        model.explore("Ann")
        try await eventually { model.failure != nil }
        let offline = Strings.Search.TopMatch.failed(
            name: "Ann", reason: Strings.Error.Kind.Offline.body)
        #expect(model.failure == offline)
        #expect(model.match == nil)

        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        model.explore("Ann")
        try await eventually { model.match != nil }

        #expect(model.match == songT1Page)
        #expect(model.failure == nil)
    }
}

extension TopMatchTests {
    @Test("the name is sent as a committed query, trimmed and single spaced like every lookup")
    func sendsACommittedQuery() async throws {
        await rig.search.onSearch { _ in Fixture.page([]) }
        let model = rig.feature.makeTopMatch()

        model.explore("  Daft   Punk ")
        try await eventually { model.missing != nil }

        let queries = await rig.search.log.calls.compactMap { call -> String? in
            if case .search(let request) = call { return request.query }
            return nil
        }
        #expect(queries == ["Daft Punk"])
    }

    @Test("a name too short to search finds nothing and sends nothing")
    func shortNameSendsNothing() async throws {
        let model = rig.feature.makeTopMatch()

        model.explore(" A ")
        try await eventually { model.missing != nil }

        #expect(model.missing == "Nothing found for A.")
        #expect(await !rig.search.log.calls.contains(where: \.isSearch))
    }
}
