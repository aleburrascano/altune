import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite("A track or album page adds MusicBrainz's year and Deezer's guests", .timeLimit(.minutes(1)))
struct EnrichmentCoreTests {
    @Test("the year is MusicBrainz's when it has one, else the result's")
    func year() {
        let hit = Hit(kind: .track, title: "x", year: 2001)

        #expect(Enrichment(releaseYear: 1999, lookedUpGuests: []).year(of: hit) == 1999)
        #expect(Enrichment.none.year(of: hit) == 2001)
        #expect(Enrichment.none.year(of: Hit(kind: .track, title: "x")) == nil)
    }

    @Test("the guests are the result's own, else Deezer's")
    func guests() {
        let own = Hit(kind: .track, title: "x", featuredArtists: ["Own"])
        let bare = Hit(kind: .track, title: "x")
        let deezer = Enrichment(releaseYear: nil, lookedUpGuests: ["Pharrell", "Nile"])

        #expect(deezer.guests(of: own) == ["Own"])
        #expect(deezer.guests(of: bare) == ["Pharrell", "Nile"])
        #expect(Enrichment.none.guests(of: bare).isEmpty)
    }

    @Test("a track page's facts and line use what the enrichment added")
    func facts() {
        let hit = Hit(
            kind: .track, title: "Get Lucky", subtitle: "Daft Punk", year: 2013,
            durationSeconds: 369, album: "RAM", genre: "Disco")
        let enrichment = Enrichment(releaseYear: 2014, lookedUpGuests: ["Pharrell"])

        let facts = hit.facts(enrichment: enrichment).map { "\($0.label): \($0.value)" }

        #expect(
            facts == [
                "Album: RAM", "Year: 2014", "Length: 6:09", "Genre: Disco", "Featuring: Pharrell",
            ])
        #expect(hit.line(enrichment: enrichment) == "Song · Daft Punk feat. Pharrell")
        #expect(hit.facts(enrichment: .none).map(\.label) == ["Album", "Year", "Length", "Genre"])
    }

    @Test(
        "an album's line shows MusicBrainz's year over the result's, and the result's when it has none"
    )
    func albumLineYear() {
        let album = Hit(kind: .album, title: "Discovery", subtitle: "Daft Punk", year: 2001)
        let corrected = Enrichment(releaseYear: 2002, lookedUpGuests: [])
        let silent = Enrichment(releaseYear: nil, lookedUpGuests: [])
        let yearless = Hit(kind: .album, title: "Discovery", subtitle: "Daft Punk")

        #expect(album.line(enrichment: corrected) == "Album · Daft Punk · 2002")
        #expect(album.line(enrichment: silent) == "Album · Daft Punk · 2001")
        #expect(yearless.line(enrichment: corrected) == "Album · Daft Punk · 2002")
        #expect(yearless.line(enrichment: silent) == "Album · Daft Punk")
    }

    @Test("only a track or an album with a title can be looked up")
    func lookup() {
        #expect(EnrichmentLookup(hit: Hit(kind: .artist, title: "Daft Punk")) == nil)
        #expect(EnrichmentLookup(hit: Hit(kind: .other, title: "x")) == nil)
        #expect(EnrichmentLookup(hit: Hit(kind: .track, title: "  ")) == nil)
        let album = Hit(kind: .album, title: "RAM", subtitle: "Daft Punk", mbid: "mb-1")
        #expect(
            EnrichmentLookup(hit: album)
                == EnrichmentLookup(kind: .album, title: "RAM", subtitle: "Daft Punk", mbid: "mb-1")
        )
    }
}

@MainActor
@Suite(
    "A page asks for its extras once and shows without them when they fail", .timeLimit(.minutes(1))
)
struct EnrichmentModelTests {
    let rig = Rig()

    private func trackPage(_ hit: Hit) async throws -> TrackDetailModel {
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        return rig.feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
    }

    @Test("a track page asks MusicBrainz for the year and Deezer for the guests, once")
    func asksOnce() async throws {
        let hit = Fixture.track("t1")
        await rig.detail.set(releaseYear: .success(2004))
        await rig.detail.set(guestArtists: .success(["Pharrell"]))
        let model = try await trackPage(hit)

        await model.load()
        await rig.detail.set(releaseYear: .success(1999))
        await rig.detail.set(guestArtists: .success(["Someone else"]))
        await model.load()

        #expect(
            model.enrichment.enrichment
                == Enrichment(releaseYear: 2004, lookedUpGuests: ["Pharrell"])
        )
        let lookup = EnrichmentLookup(
            kind: .track, title: "Song t1", subtitle: "Daft Punk", mbid: nil)
        let calls = await rig.detail.log.calls
        #expect(calls.contains(.releaseYear(lookup)))
        #expect(calls.contains(.guestArtists(lookup)))
    }

    @Test("an enrichment that fails is ignored and the page still loads")
    func failsQuietly() async throws {
        let hit = Fixture.track("t1")
        let related = [Fixture.track("t7")]
        await rig.detail.set(releaseYear: .failure(.refused(.server)))
        await rig.detail.set(guestArtists: .failure(.timedOut))
        await rig.detail.set(related: .success(HitList(items: related)))
        let model = try await trackPage(hit)

        await model.load()

        #expect(model.enrichment.enrichment == .none)
        #expect(model.resolution.phase == .ready(hit))
        #expect(model.relatedView == .items(related))
    }

    @Test("an album page asks as an album, and an artist page does not ask")
    func albumAndArtist() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        let albumModel = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))

        await albumModel.load()

        let calls = await rig.detail.log.calls
        #expect(
            calls.contains(
                .releaseYear(
                    EnrichmentLookup(
                        kind: .album, title: "Album a1", subtitle: "Daft Punk", mbid: nil))))

        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let artistModel = rig.feature.makeArtistDetail(try #require(DetailTarget(hit: artist)))
        await artistModel.load()
        let asked = await rig.detail.log.calls.filter(\.isEnrichment)
        #expect(asked.count == 2)
    }
}

@MainActor
@Suite(
    "A person reports a wrong album once, and can send it again when it fails",
    .timeLimit(.minutes(1)))
struct WrongAlbumModelTests {
    let rig = Rig()

    private func page() async throws -> (TrackDetailModel, Hit) {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let model = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await model.load()
        return (model, hit)
    }

    private func reports() async -> [WrongAlbumReport] {
        await rig.detail.log.calls.compactMap {
            if case .wrongAlbum(let report) = $0 { return report }
            return nil
        }
    }

    @Test("the report is offered only for a track with an album, and says what it will do")
    func offered() async throws {
        let (model, hit) = try await page()
        let single = Hit(kind: .track, title: "Single", sources: [Fixture.source("s1")])

        #expect(model.wrongAlbum.isOffered(for: hit))
        #expect(!model.wrongAlbum.isOffered(for: single))
        #expect(model.wrongAlbum.actionText == "Wrong album?")
        #expect(model.wrongAlbum.canReport)
    }

    @Test("the report is one event with the page's id, sent once, and not while it is sending")
    func sendsOnce() async throws {
        let (model, hit) = try await page()
        let gate = Gate()
        await rig.detail.holdWrongAlbum(behind: gate)

        let sending = Task { await model.wrongAlbum.report(hit) }
        try await rig.detail.log.waitForCalls(1, matching: { $0.isWrongAlbum })
        #expect(model.wrongAlbum.isSending)
        #expect(!model.wrongAlbum.canReport)
        await ended { await model.wrongAlbum.report(hit) }
        await gate.open()
        await sending.finished()
        await model.wrongAlbum.report(hit)

        #expect(model.wrongAlbum.actionText == "Thanks, noted")
        #expect(!model.wrongAlbum.canReport)
        #expect(model.wrongAlbum.failure == nil)
        let sent = await reports()
        #expect(sent.count == 1)
        #expect(sent.first?.eventID == Rig.eventID)
        #expect(sent.first?.occurredAt == Rig.start)
        #expect(sent.first?.provider == Fixture.provider)
        #expect(sent.first?.externalID == "t1")
        #expect(sent.first?.kind == .track)
    }

    @Test("a report that fails says why, can be sent again, and keeps its id")
    func retries() async throws {
        let (model, hit) = try await page()
        await rig.detail.set(wrongAlbum: .failure(.offline))

        await model.wrongAlbum.report(hit)

        #expect(model.wrongAlbum.canReport)
        #expect(model.wrongAlbum.actionText == "Wrong album?")
        #expect(
            model.wrongAlbum.failure == "Couldn't send that. You seem to be offline. Try again.")

        await rig.detail.set(wrongAlbum: .success(()))
        await model.wrongAlbum.report(hit)

        #expect(!model.wrongAlbum.canReport)
        #expect(model.wrongAlbum.actionText == "Thanks, noted")
        #expect(model.wrongAlbum.failure == nil)
        #expect(await reports().map(\.eventID) == [Rig.eventID, Rig.eventID])
    }

    @Test("a report the person left shows no error")
    func cancelled() async throws {
        let (model, hit) = try await page()
        await rig.detail.set(wrongAlbum: .failure(.cancelled))

        await model.wrongAlbum.report(hit)

        #expect(model.wrongAlbum.canReport)
        #expect(model.wrongAlbum.actionText == "Wrong album?")
        #expect(model.wrongAlbum.failure == nil)
    }
}

extension FakeDetailServer.Call {
    fileprivate var isWrongAlbum: Bool {
        if case .wrongAlbum = self { return true }
        return false
    }

    fileprivate var isEnrichment: Bool {
        switch self {
        case .releaseYear, .guestArtists:
            return true
        default:
            return false
        }
    }
}
