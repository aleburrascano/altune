import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct LibraryModelTests {
    let rig = Rig()

    @Test("the Library opens on playlists, and only the shown tab has a list")
    func opensOnPlaylists() async {
        let model = rig.feature.makeLibraryModel()
        #expect(model.chip == .playlists)
        #expect(model.sort == .recent)
        #expect(model.playlists != nil)
        #expect(model.tracks == nil && model.albums == nil && model.artists == nil)
        await model.loadIfNeeded()
        #expect(await rig.playlists.log.calls == [.list(PlaylistListRequest(sort: .recent))])
    }

    @Test("a tab asks the server for its own default sort and the typed search")
    func tabRequests() async {
        await rig.library.onAlbums { _ in
            .success(GroupPage(items: [Fixture.album("1")], total: 1))
        }
        let model = rig.feature.makeLibraryModel()

        model.select(.albums)
        model.setQuery("  disc ")
        await model.loadIfNeeded()

        #expect(model.sort == .alphabetical)
        #expect(model.albums?.items == [Fixture.album("1")])
        #expect(
            await rig.library.log.calls == [
                .albums(PageRequest(query: "disc", sort: .alphabetical))
            ])
    }

    @Test("a sort the tab does not offer is ignored, and a new tab resets the sort")
    func sortRules() {
        let model = rig.feature.makeLibraryModel()
        model.setSort(.year)
        #expect(model.sort == .recent)
        model.select(.tracks)
        model.setSort(.year)
        #expect(model.sort == .year)
        model.select(.artists)
        #expect(model.sort == .alphabetical)
    }

    @Test("typing one letter does not make a new list; the search starts at two")
    func shortSearch() {
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        let first = model.tracks
        model.setQuery("a")
        #expect(model.tracks === first)
        model.setQuery("ab")
        #expect(model.tracks !== first)
        #expect(model.query == "ab")
    }

    @Test("the tracks tab pages by offset until the server says there is no more")
    func trackPaging() async throws {
        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(Fixture.page(Fixture.tracks(1...2), total: 3, hasMore: true))
                : .success(Fixture.page(Fixture.tracks(3...3), offset: 2, total: 3))
        }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let list = try #require(model.tracks?.list)
        #expect(list.hasMore)

        await list.loadMore()
        await list.loadMore()

        #expect(list.items.map(\.id) == ["t1", "t2", "t3"])
        #expect(!list.hasMore)
        let offsets = await rig.library.log.calls.compactMap { call -> Int? in
            if case .tracks(_, let request) = call { return request.offset }
            return nil
        }
        #expect(offsets == [0, 2])
    }

    @Test("a page that repeats a row does not show it twice")
    func duplicateRows() async throws {
        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(Fixture.page(Fixture.tracks(1...2), total: 4, hasMore: true))
                : .success(Fixture.page(Fixture.tracks(2...3), offset: 2, total: 4))
        }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let list = try #require(model.tracks?.list)

        await list.loadMore()

        #expect(list.items.map(\.id) == ["t1", "t2", "t3"])
    }

    @Test("a failed first page says so, and a failed next page keeps what is shown")
    func failures() async throws {
        await rig.library.onTracks { _, _ in .failure(.refused(.server)) }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let list = try #require(model.tracks?.list)
        #expect(list.state == .failed(.refused(.server)))

        await rig.library.onTracks { _, request in
            request.offset == 0
                ? .success(Fixture.page(Fixture.tracks(1...2), total: 4, hasMore: true))
                : .failure(.offline)
        }
        await list.load()
        await list.loadMore()

        #expect(list.items.count == 2)
        #expect(list.moreFailure == .offline)
        #expect(list.hasMore)
    }

    @Test("an album or artist page asks for the group's tracks by its identity key")
    func scopes() async {
        await rig.library.onTracks { _, _ in .success(Fixture.page(Fixture.tracks(1...1))) }
        let album = rig.feature.makeTrackList(scope: .album(identityKey: "i1"))
        let artist = rig.feature.makeTrackList(scope: .artist(identityKey: "a1"))

        await album.load()
        await artist.load()
        album.stopPolling()
        artist.stopPolling()

        #expect(
            await rig.library.log.calls == [
                .tracks(.album(identityKey: "i1"), PageRequest()),
                .tracks(.artist(identityKey: "a1"), PageRequest()),
            ])
    }

    @Test("tracks still downloading are looked at again every five seconds until done")
    func polling() async throws {
        let counter = Counter()
        await rig.library.onTracks { _, _ in
            let call = await counter.next()
            return .success(
                Fixture.page([Fixture.track("t1", status: call == 1 ? .pending : .ready)]))
        }
        let list = rig.feature.makeTrackList(scope: .all)
        await list.load()
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(5)])

        rig.clock.advance(by: 5)
        await list.waitForPollingToEnd()

        #expect(list.list.items == [Fixture.track("t1", status: .ready)])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a look that fails keeps the rows, and leaving the screen stops the looking")
    func pollFailureAndStop() async throws {
        let counter = Counter()
        await rig.library.onTracks { _, _ in
            let call = await counter.next()
            return call == 1
                ? .success(Fixture.page([Fixture.track("t1", status: .pending)]))
                : .failure(.offline)
        }
        let list = rig.feature.makeTrackList(scope: .all)
        await list.load()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 5)
        try await rig.library.log.waitForCalls(2)
        try await rig.clock.waitForSleepers(1)
        list.stopPolling()
        await list.waitForPollingToEnd()

        #expect(list.list.items == [Fixture.track("t1", status: .pending)])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("nothing is looked at again when nothing is downloading")
    func noPoll() async {
        await rig.library.onTracks { _, _ in .success(Fixture.page([Fixture.track("t1")])) }
        let list = rig.feature.makeTrackList(scope: .all)
        await list.load()
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }
}

actor Counter {
    private var value = 0

    func next() -> Int {
        value += 1
        return value
    }
}
