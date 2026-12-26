import AltuneSearch
import Foundation
import Testing

@MainActor
@Suite("A detail page finds its hit again and loads what goes with it", .timeLimit(.minutes(1)))
struct DetailModelTests: SearchModelSuite {
    let rig = Rig()

    @Test("a detail page finds its hit again with one search of that kind, and picks it by source")
    func resolvesBySource() async throws {
        let wanted = Fixture.track("t2")
        await answer(with: [Fixture.track("t1"), wanted, Fixture.track("t3")])
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))

        await model.load()

        #expect(model.resolution.phase == .ready(wanted))
        let searches = await rig.search.log.calls.filter(\.isSearch)
        let asked = SearchRequest(query: "Song t2 Daft Punk", limit: 20) { $0.kinds = [.track] }
        #expect(searches == [.search(asked)])
    }

    @Test("a hit whose name matches but whose source does not is not the page's hit")
    func resolvesNeverByName() async throws {
        let wanted = Fixture.track("t2")
        let lookalike = Hit(kind: .track, title: wanted.title) {
            $0.subtitle = "Daft Punk"
            $0.sources = [Fixture.source("other")]
        }
        await answer(with: [lookalike])
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))

        await model.load()

        #expect(model.resolution.phase == .missing)
    }

    @Test("a hit of another kind with the same source is not the page's hit")
    func resolvesByKind() async throws {
        let wanted = Fixture.track("t2")
        let album = Hit(kind: .album, title: "Same") { $0.sources = [Fixture.source("t2")] }
        await answer(with: [album])
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))

        await model.load()

        #expect(model.resolution.phase == .missing)
    }

    @Test("a page opened without enough to find it again says so and sends nothing")
    func unresolvable() async {
        let blank = DetailTarget(kind: .track, source: Fixture.source("t1"), query: nil)
        let model = rig.feature.makeTrackDetail(blank)

        await model.load()

        #expect(model.resolution.phase == .missing)
        #expect(await rig.search.log.calls.isEmpty)
    }

    @Test("a page the server cannot answer says why, and a retry finds the hit and loads the page")
    func resolutionFails() async throws {
        let wanted = Fixture.track("t1")
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))
        await model.load()
        try #require(
            model.resolution.phase == .failed("Couldn't load. The server had a problem. Try again.")
        )

        await answer(with: [wanted])
        await model.retryLoad()

        #expect(model.resolution.phase == .ready(wanted))
        model.stopPolling()
    }

    @Test("a lookup that times out says so")
    func resolutionTimesOut() async throws {
        await rig.search.onSearch { _ in .failure(.timedOut) }
        let model = rig.feature.makeTrackDetail(try Rig.target(Fixture.track("t1")))

        await model.load()

        #expect(
            model.resolution.phase
                == .failed("Couldn't load. The server took too long to answer. Try again."))
    }

    @Test("a song page asks for nothing but its hit: no related songs, year or guests")
    func songPageFindsOnly() async throws {
        let wanted = Fixture.track("t1")
        await answer(with: [wanted])
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))

        await model.load()
        model.stopPolling()

        #expect(model.resolution.phase == .ready(wanted))
        #expect(await rig.search.log.count(matching: { $0.isSearch }) == 1)
        #expect(await rig.detail.log.calls.allSatisfy(\.isLibrary))
    }

    @Test("an album page reads the album route alone: no search, one page, then its library")
    func albumPageAsksNoExtras() async throws {
        let wanted = Fixture.album("a1")
        await rig.detail.set(albumPage: .success(AlbumPage(album: wanted, tracks: [])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(wanted))

        await model.load()
        model.stopPolling()

        #expect(model.resolution.phase == .ready(wanted))
        #expect(await rig.search.log.calls.isEmpty)
        #expect(
            await rig.detail.log.calls == [
                .albumPage(Fixture.source("a1")), .library(.album(identityKey: "identity-a1")),
            ])
    }

    @Test("an album page with no tracks says its list is empty")
    func albumPageEmpty() async throws {
        let wanted = Fixture.album("a1")
        await rig.detail.set(albumPage: .success(AlbumPage(album: wanted, tracks: [])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(wanted))

        await model.load()
        model.stopPolling()

        #expect(model.tracksView == .empty)
    }

    @Test("an album the server does not have is a missing page that asks for no library")
    func albumPageMissing() async throws {
        await rig.detail.set(albumPage: .success(nil))
        let model = rig.feature.makeAlbumDetail(try Rig.target(Fixture.album("a1")))

        await model.load()
        model.stopPolling()

        #expect(model.resolution.phase == .missing)
        #expect(await rig.detail.log.calls == [.albumPage(Fixture.source("a1"))])
    }

    @Test("an album page the server fails says why, and a retry reads the page")
    func albumPageFails() async throws {
        let wanted = Fixture.album("a1")
        await rig.detail.set(albumPage: .failure(.refused(.server)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(wanted))
        await model.load()
        try #require(
            model.resolution.phase == .failed("Couldn't load. The server had a problem. Try again.")
        )
        let tracks = [Fixture.track("t1")]
        await rig.detail.set(albumPage: .success(AlbumPage(album: wanted, tracks: tracks)))

        await model.retryLoad()
        model.stopPolling()

        #expect(model.resolution.phase == .ready(wanted))
        #expect(model.tracksView == .items(tracks))
        #expect(await rig.search.log.calls.isEmpty)
    }

    @Test("the track page follows a download until it is saved")
    func trackPageFollowsDownload() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        await answer(with: [pending])
        let model = rig.feature.makeTrackDetail(try Rig.target(pending))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await answer(with: [ready])

        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await ended { await model.waitForPollingToEnd() }

        #expect(model.resolution.phase == .ready(ready))
    }

    @Test("saving from the track page asks the server and then reads the hit again")
    func saveFromTrackPage() async throws {
        let hit = Fixture.track("t1")
        await answer(with: [hit])
        let model = rig.feature.makeTrackDetail(try Rig.target(hit))
        await model.load()
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await answer(with: [saved])

        await model.rows.save(hit)

        #expect(await rig.library.log.calls == [.add(.fixtureSong("t1"))])
        #expect(model.resolution.phase == .ready(saved))
        model.stopPolling()
    }

}

extension DetailModelTests {
    @Test("an album page shows the tracks of its page, in the page's order")
    func albumTracks() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t2"), Fixture.track("t1")]
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: tracks)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))

        await model.load()
        model.stopPolling()

        #expect(model.tracksView == .items(tracks))
        #expect(await rig.detail.log.count(matching: { $0.isAlbumPage }) == 1)
    }

    @Test("the library tracks of an album are asked for by the album's identity key, never by name")
    func albumLibraryByIdentityKey() async throws {
        let album = Fixture.album("a1")
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: [])))
        let owned = LibraryTrackPage(
            items: [
                LibraryTrack(id: "u1", title: "Song") {
                    $0.artist = "Daft Punk"
                    $0.durationSeconds = 245
                    $0.status = .ready
                }
            ],
            total: 1)
        await rig.detail.set(library: .success(owned))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))

        await model.load()

        #expect(model.library.tracks?.view.shownCount == "1 song in your library")
        #expect(model.library.tracks?.view.shownIDs == ["u1"])
        #expect(await rig.detail.log.calls.contains(.library(.album(identityKey: "identity-a1"))))
    }

    @Test("an album with no identity key shows no library section and asks nothing")
    func albumWithoutIdentity() async throws {
        let album = Hit(kind: .album, title: "Album") { $0.sources = [Fixture.source("a1")] }
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: [])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))

        await model.load()

        #expect(model.library.tracks == nil)
        let askedLibrary = await rig.detail.log.calls.contains { $0.isLibrary }
        #expect(!askedLibrary)
    }

    @Test("a library that cannot be read is an error of its own and the tracks still show")
    func albumLibraryFails() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1")]
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: tracks)))
        await rig.detail.set(library: .failure(.refused(.server)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))

        await model.load()

        #expect(
            model.library.tracks?.view
                == .failed("Couldn't load. The server had a problem. Try again."))
        #expect(model.tracksView == .items(tracks))
    }

    @Test("playing an album plays only the tracks that are in the library")
    func playAlbum() async throws {
        let album = Fixture.album("a1")
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))
        let tracks = [
            ready,
            Fixture.track("t2"),
            Fixture.track("t3", owned: Fixture.owned(.pending, id: "u3")),
        ]
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: tracks)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()

        model.playAll()

        let expected = PlayTrack(trackID: "u1", title: "Song t1") {
            $0.artist = "Daft Punk"
            $0.artworkURL = URL(string: "https://img.altune.test/t1.jpg")
            $0.durationSeconds = 245
        }
        #expect(rig.playback.requests == [.library(tracks: [expected])])
        #expect(model.rows.notice == "player coming")
    }

    @Test("an album with nothing saved plays nothing")
    func playEmptyAlbum() async throws {
        let album = Fixture.album("a1")
        await rig.detail.set(
            albumPage: .success(AlbumPage(album: album, tracks: [Fixture.track("t1")])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()

        model.playAll()

        #expect(model.tracksView == .items([Fixture.track("t1")]))
        #expect(!model.buttons.canPlay)
        #expect(rig.playback.requests.isEmpty)
    }

    @Test("album tracks that are downloading are looked at again every five seconds")
    func albumPolls() async throws {
        let album = Fixture.album("a1")
        let pending = [Fixture.track("t1", owned: Fixture.owned(.pending))]
        let ready = [Fixture.track("t1", owned: Fixture.owned(.ready))]
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: pending)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: ready)))

        rig.clock.advance(by: 5)
        try await rig.detail.log.waitForCalls(
            2,
            matching: { $0.isAlbumPage })
        await ended { await model.waitForPollingToEnd() }

        #expect(model.tracksView == .items(ready))
    }

    @Test("an artist page loads top tracks and albums from one call")
    func artistContent() async throws {
        let artist = Fixture.artist("r1")
        let top = [Fixture.track("t1")]
        let albums = [Fixture.album("a1")]
        await answer(with: [artist])
        await rig.detail.set(
            content: .success(
                ArtistContent(topTracks: HitList(items: top), albums: HitList(items: albums))))
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))

        await model.load()

        #expect(model.topTracks == .items(top))
        #expect(model.releaseSections == [ReleaseSection(group: .albums, view: .items(albums))])
    }

    @Test("an artist page whose content fails says so in both lists")
    func artistContentFails() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        await rig.detail.set(content: .failure(.timedOut))
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))

        await model.load()

        let text = "Couldn't load. The server took too long to answer. Try again."
        #expect(model.topTracks == .error(text))
        #expect(model.releaseSections == [ReleaseSection(group: .albums, view: .error(text))])
        #expect(model.resolution.phase == .ready(artist))
    }

    @Test(
        "an artist page lists the library tracks by the artist's identity key and the unreleased hits"
    )
    func artistLibraryAndUnreleased() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        let leak = UnreleasedHit(identityKey: "leak-1", title: "Leak")
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak])))
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))

        await model.load()

        #expect(model.unreleasedRail.map(\.id) == ["leak-1"])
        #expect(model.unreleasedTotal == 1)
        #expect(model.unreleasedRailState == .shown)
        let calls = await rig.detail.log.calls
        #expect(calls.contains(.library(.artist(identityKey: "identity-r1"))))
        #expect(calls.contains(.artistUnreleased(Fixture.source("r1"), "Artist r1", matching: "")))
    }

    @Test("unreleased hits that cannot be loaded do not take the artist page with them")
    func artistUnreleasedFails() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        await rig.detail.set(unreleased: .failure(.refused(.server)))
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))

        await model.load()

        #expect(model.unreleasedRailState == .unavailable)
        #expect(model.resolution.phase == .ready(artist))
    }

    @Test("an artist page reads its content again after a save")
    func artistRefreshes() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))
        await model.load()
        let saved = [Fixture.track("t1", owned: Fixture.owned(.pending))]
        await rig.detail.set(
            content: .success(
                ArtistContent(topTracks: HitList(items: saved), albums: HitList(items: []))))

        await model.refresh()

        #expect(model.topTracks == .items(saved))
    }
}
