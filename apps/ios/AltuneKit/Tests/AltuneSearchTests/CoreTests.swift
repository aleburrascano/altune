import AltuneSearch
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct CoreTests {
    @Test(
        "a hit's save state follows the status the server sent",
        arguments: [
            (nil as OwnedStatus?, SaveState.add, "Save", true),
            (.pending, .saving, "Saving…", false),
            (.ready, .ready, "Saved", false),
            (.failed, .failed, "Retry", true),
            (.unknown, .unknown, "In library", false),
        ]
    )
    func saveState(status: OwnedStatus?, state: SaveState, text: String, actionable: Bool) {
        let hit = Fixture.track("t1", owned: status.map { Fixture.owned($0) })

        #expect(hit.saveState == state)
        #expect(state.text == text)
        #expect(state.isActionable == actionable)
    }

    @Test("only a ready track with an owned id can be played from the library")
    func playable() {
        #expect(Fixture.track("t1", owned: Fixture.owned(.ready)).playableTrack?.trackID == "u1")
        #expect(Fixture.track("t1", owned: Fixture.owned(.pending)).playableTrack == nil)
        #expect(Fixture.track("t1").playableTrack == nil)
    }

    @Test("a track can be played when owned or when it has a preview")
    func canPlay() {
        #expect(Fixture.track("t1", owned: Fixture.owned(.ready)).canPlay)
        #expect(Fixture.track("t1", preview: true).canPlay)
        #expect(!Fixture.track("t1").canPlay)
        #expect(!Fixture.album("a1").canPlay)
        let preview = URL(string: "https://p.test/a.mp3")
        #expect(!Hit(kind: .album, title: "a", previewURL: preview).canPlay)
    }

    @Test(
        "an album or artist shows the server's owned count, with the track count when known",
        arguments: [
            (
                Fixture.album("a1", ownedCount: 3, trackCount: 12),
                "3 of 12 in your library" as String?
            ),
            (Fixture.album("a1", ownedCount: 3), "3 in your library"),
            (Fixture.album("a1", ownedCount: 0, trackCount: 12), nil),
            (Fixture.album("a1"), nil),
            (Fixture.artist("r1", ownedCount: 1), "1 in your library"),
            (Fixture.track("t1"), nil),
        ]
    )
    func libraryCount(hit: Hit, text: String?) {
        #expect(hit.libraryCountText == text)
    }

    @Test("a hit with no owned count gets no library note, whatever its name")
    func ownershipNeverFromNames() {
        let same = Hit(kind: .album, title: "Discovery", subtitle: "Daft Punk")

        #expect(same.libraryCountText == nil)
        #expect(same.ownership == nil)
    }

    @Test(
        "a hit's line names its kind, artist and year",
        arguments: [
            (Fixture.track("t1"), "Song · Daft Punk"),
            (Fixture.album("a1"), "Album · Daft Punk · 2001"),
            (Fixture.artist("r1"), "Artist"),
            (Hit(kind: .other, title: "x", subtitle: "y"), "Result · y"),
            (
                Hit(kind: .track, title: "x", subtitle: "A", featuredArtists: ["B", "C"]),
                "Song · A feat. B, C"
            ),
            (Hit(kind: .track, title: "x"), "Song"),
        ]
    )
    func line(hit: Hit, text: String) {
        #expect(hit.line == text)
    }

    @Test(
        "durations read minutes and seconds",
        arguments: [
            (0, "0:00"), (5, "0:05"), (60, "1:00"), (245, "4:05"), (3599, "59:59"), (-3, "0:00"),
        ]
    )
    func duration(seconds: Int, text: String) {
        #expect(Format.duration(seconds: seconds) == text)
    }

    @Test(
        "a count of results takes a plural except for one",
        arguments: [(0, "0 results"), (1, "1 result"), (2, "2 results")]
    )
    func counts(count: Int, text: String) {
        #expect(SearchView.results.announcement(count: count, isPartial: false) == text)
    }

    @Test("a detail target is the first source with an id and a recovery query of title and artist")
    func detailTarget() {
        let hit = Hit(
            kind: .album, title: "Discovery", subtitle: "Daft Punk",
            sources: [
                HitSource(provider: "deezer", externalID: ""),
                HitSource(provider: "itunes", externalID: "42"),
            ])

        let target = DetailTarget(hit: hit)

        #expect(
            target
                == DetailTarget(
                    kind: .album, source: HitSource(provider: "itunes", externalID: "42"),
                    query: "Discovery Daft Punk"))
    }

    @Test("a hit with no usable source or of no known kind is a plain row")
    func noDetail() {
        #expect(DetailTarget(hit: Hit(kind: .track, title: "x")) == nil)
        #expect(
            DetailTarget(
                hit: Hit(
                    kind: .track, title: "x", sources: [HitSource(provider: "a", externalID: "")]))
                == nil)
        #expect(
            DetailTarget(hit: Hit(kind: .other, title: "x", sources: [Fixture.source("1")])) == nil)
    }

    @Test("the recovery query of a detail page is cut to what the server accepts")
    func recoveryQueryCapped() throws {
        let long = (1...60).map { "w\($0)" }.joined(separator: " ")
        let hit = Hit(kind: .track, title: long, subtitle: "Artist", sources: [Fixture.source("1")])

        let target = try #require(DetailTarget(hit: hit))

        #expect(target.query.split(separator: " ").count == SearchQuery.maximumWords)
        #expect(target.query.unicodeScalars.count <= SearchQuery.maximumCodePoints)
    }

    @Test("a new track from a hit keeps every field the server gave and caps the sources")
    func newTrack() {
        let sources = (1...20).map { HitSource(provider: "deezer", externalID: "id\($0)") }
        let hit = Hit(
            kind: .track, title: "One More Time", subtitle: "Daft Punk",
            sources: [HitSource(provider: "itunes", externalID: "")] + sources,
            year: 2000, durationSeconds: 320, explicit: false, album: "Discovery", isrc: "FR1",
            genre: "House", mbid: "mb", trackNumber: 1, featuredArtists: ["Romanthony"])

        let track = NewTrack(hit: hit)

        #expect(track.title == "One More Time")
        #expect(track.artist == "Daft Punk")
        #expect(track.album == "Discovery")
        #expect(track.durationSeconds == 320)
        #expect(track.featuredArtists == ["Romanthony"])
        #expect(track.sources == Array(sources.prefix(16)))
    }

    @Test("a hit without an artist is saved with an empty artist, never nil")
    func newTrackWithoutArtist() {
        #expect(NewTrack(hit: Hit(kind: .track, title: "x")).artist == "")
    }

    @Test("the next page continues from the last one")
    func nextPage() {
        let first = Fixture.page(
            [Fixture.track("t1"), Fixture.track("t2")], hasMore: true, searchID: "s")
        let second = Fixture.page([Fixture.track("t3")], offset: 2, hasMore: true, searchID: "s")

        #expect(NextPage.after([first])?.offset == 2)
        #expect(NextPage.after([first, second])?.offset == 3)
        #expect(NextPage.after([first])?.searchID == "s")
    }

    @Test("there is no next page after the last, after an empty one, or past the server's limit")
    func noNextPage() {
        let last = Fixture.page([Fixture.track("t1")], hasMore: false)
        let empty = Fixture.page([], hasMore: true)
        let far = Fixture.page(
            [Fixture.track("t1")], offset: NextPage.maximumOffset, hasMore: true)

        #expect(NextPage.after([]) == nil)
        #expect(NextPage.after([last]) == nil)
        #expect(NextPage.after([empty]) == nil)
        #expect(NextPage.after([far]) == nil)
    }

    @Test("pages stop at 25")
    func pageCap() {
        let pages = (0..<NextPage.maximumPages).map {
            Fixture.page([Fixture.track("t\($0)")], offset: $0, hasMore: true)
        }

        #expect(NextPage.after(pages) == nil)
        #expect(NextPage.after(Array(pages.dropLast())) != nil)
    }

    @Test("a section offers see all when it has more or more than five")
    func seeAll() {
        let five = HitSection(
            kind: .track, hasMore: false, items: (1...5).map { Fixture.track("\($0)") })
        let six = HitSection(
            kind: .track, hasMore: false, items: (1...6).map { Fixture.track("\($0)") })
        let more = HitSection(kind: .album, hasMore: true, items: [Fixture.album("a1")])
        let other = HitSection(kind: .other, hasMore: true, items: [Hit(kind: .other, title: "x")])

        #expect(five.seeAllFilter == nil)
        #expect(six.seeAllFilter == .track)
        #expect(more.seeAllFilter == .album)
        #expect(other.seeAllFilter == nil)
    }

    @Test("the view of a search follows its pages")
    func searchView() {
        let results = Fixture.page([Fixture.track("t1")])
        let none = Fixture.page([])

        #expect(SearchView(query: "d", pages: .loading) == .idle)
        #expect(SearchView(query: "da", pages: .loading) == .loading)
        #expect(SearchView(query: "da", pages: .failed(.offline)) == .error(.offline))
        #expect(SearchView(query: "da", pages: .loaded([none])) == .empty)
        #expect(SearchView(query: "da", pages: .loaded([none, results])) == .results)
    }

    @Test("a correction needs both the corrected and the original query")
    func correction() {
        #expect(Correction(page: nil) == nil)
        #expect(Correction(page: SearchPage(query: "a", correctedQuery: "x")) == nil)
        #expect(
            Correction(page: SearchPage(query: "a", correctedQuery: "", originalQuery: "y")) == nil)
        let corrected = SearchPage(query: "a", correctedQuery: "x", originalQuery: "y")
        let correction = Correction(page: corrected)
        #expect(correction?.corrected == "x")
        #expect(correction?.original == "y")
    }

    @Test("an unreleased row says what is known and links only to a web address")
    func unreleasedRow() {
        let row = UnreleasedRowValue(
            UnreleasedHit(
                identityKey: "k", title: "Leak", artistName: "Daft Punk", releaseDate: "2027-01-01",
                quality: "Lossless",
                versions: [
                    UnreleasedVersion(title: "Leak"),
                    UnreleasedVersion(title: "Leak (snippet)", label: "Snippet", quality: "Low"),
                    UnreleasedVersion(title: "Leak (demo)"),
                ],
                openURL: URL(string: "https://example.test/leak"),
                openHost: "example.test", offStreaming: true))

        #expect(row.details == "Daft Punk · 2027-01-01 · Lossless · Not on streaming services")
        #expect(row.openLabel == "Open Leak on example.test")
        #expect(row.versionsText == "3 versions")
        #expect(row.versionsLabel == "Show 3 versions of Leak")
        #expect(row.versions.map(\.text) == ["Leak", "Snippet", "Leak (demo)"])
        #expect(row.versions.map(\.quality) == [nil, "Low", nil])
        #expect(Set(row.versions.map(\.id)).count == 3)
    }

    @Test("an unreleased track with one version offers no versions list")
    func unreleasedRowWithOneVersion() {
        let row = UnreleasedRowValue(
            UnreleasedHit(
                identityKey: "k", title: "Leak", versions: [UnreleasedVersion(title: "A")])
        )

        #expect(row.versions.isEmpty)
        #expect(row.versionsText == nil)
        #expect(row.versionsLabel == nil)
        #expect(row.details == "Release date not known")
    }

    @Test("a library row says its status")
    func libraryRow() {
        let row = LibraryRowValue(
            LibraryTrack(
                id: "u1", title: "Song", artist: "Daft Punk", album: "Discovery",
                durationSeconds: 65, status: .failed))

        #expect(row.line == "Daft Punk · Discovery")
        #expect(row.status == "1:05 · Download failed")
    }
}

@Suite(.timeLimit(.minutes(1)))
struct KindTitleTests {
    @Test("kinds read as songs, albums and artists")
    func kindTitles() {
        #expect(HitKind.track.singularTitle == "Song")
        #expect(HitKind.track.pluralTitle == "Songs")
        #expect(HitKind.track.seeAllLabel == "See all songs")
        #expect(HitKind.other.seeAllLabel == nil)
        #expect(HitKind.album.noneFoundText == "No albums found.")
        #expect(HitKind.other.noneFoundText == nil)
    }
}

extension CoreTests {
    @Test(
        "a new track keeps 16 sources whole and drops the 17th",
        arguments: [(sent: 15, kept: 15), (sent: 16, kept: 16), (sent: 17, kept: 16)]
    )
    func newTrackSourceEdge(sent: Int, kept: Int) {
        let sources = (1...sent).map { HitSource(provider: "deezer", externalID: "id\($0)") }

        let track = NewTrack(hit: Hit(kind: .track, title: "x", sources: sources))

        #expect(track.sources == Array(sources.prefix(kept)))
    }

    @Test(
        "each save state explains where the track stands",
        arguments: [
            (SaveState.add, "Not in your library yet. Save it to download it."),
            (.saving, "Downloading to your library…"),
            (.ready, "In your library."),
            (.unknown, "In your library."),
            (.failed, "The download failed. Press Retry to try again."),
        ]
    )
    func saveStateExplanation(state: SaveState, text: String) {
        #expect(state.explanation == text)
    }

    @Test("a row's list id comes from its kind, first source and place, or its title with none")
    func listID() {
        let sourced = Fixture.track("t1")
        let bare = Hit(kind: .album, title: "Discovery")

        #expect(sourced.listID(at: 3) == "track-deezer-t1-3")
        #expect(sourced.listID(at: 4) != sourced.listID(at: 3))
        #expect(bare.listID(at: 0) == "album-none-Discovery-0-0")
    }

    @Test(
        "a duration reads as minutes and two-digit seconds for any length",
        arguments: Seeded.numbers(seed: 60, count: 60, in: -100...20000)
    )
    func durationProperties(seconds: Int) throws {
        let parts = Format.duration(seconds: seconds).split(separator: ":")

        try #require(parts.count == 2)
        let minutes = try #require(Int(parts[0]))
        let rest = try #require(Int(parts[1]))
        #expect(parts[1].count == 2)
        #expect(rest < 60)
        #expect(minutes * 60 + rest == max(0, seconds))
    }

    @Test(
        "a next page may start at offset 200 but not past it",
        arguments: [
            (lastOffset: 199, next: 200 as Int?),
            (lastOffset: 200, next: nil),
        ]
    )
    func nextPageOffsetEdge(lastOffset: Int, next: Int?) {
        let page = Fixture.page([Fixture.track("t1")], offset: lastOffset, hasMore: true)

        #expect(NextPage.after([page])?.offset == next)
    }

    @Test(
        "following next pages never skips or repeats a result and stops by the caps",
        arguments: Seeded.numbers(seed: 25, count: 40, in: 0...600)
    )
    func nextPageProperties(total: Int) {
        var pages: [SearchPage] = []
        var request = NextPage.firstRequest(query: "daft")
        while true {
            let count = min(request.limit, max(0, total - request.offset))
            let results = (0..<count).map { Fixture.track("t\(request.offset + $0)") }
            pages.append(
                Fixture.page(
                    results, offset: request.offset, hasMore: request.offset + count < total))
            guard let next = NextPage.after(pages) else { break }
            request = next.request(query: "daft")
        }

        let offsets = pages.map(\.offset)
        #expect(offsets == offsets.indices.map { $0 * NextPage.pageSize })
        #expect(pages.count <= NextPage.maximumPages)
        #expect((offsets.last ?? 0) <= NextPage.maximumOffset)
        #expect(pages.allResults.count == min(total, NextPage.maximumOffset + NextPage.pageSize))
    }
}
