import AltuneSearch
import Testing

@MainActor
@Suite(
    "An album's or artist's library section reads its tracks a page at a time",
    .timeLimit(.minutes(1)))
struct LibraryPagingTests {
    let rig = Rig()

    @Test("an album's library shows 100 tracks, then the next 100 on asking, until the total")
    func albumLibraryNextPage() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        let tracks = (1...150).map {
            LibraryTrack(
                id: "u\($0)", title: "Song \($0)", artist: "Daft Punk", album: nil,
                durationSeconds: nil, status: .ready)
        }
        await rig.detail.set(library: .success(LibraryTrackPage(items: tracks, total: 150)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        let library = try #require(model.library)
        let first = library.value?.items.count
        let hadMore = library.hasMore

        await library.loadMore()

        #expect(first == 100)
        #expect(hadMore)
        #expect(library.value?.items == tracks)
        #expect(!library.hasMore)
    }

    @Test(
        "a look again rereads as many rows as are shown, at least 100 and at most 2000",
        arguments: [
            (shown: nil, limit: 100), (shown: 40, limit: 100), (shown: 150, limit: 150),
            (shown: 2000, limit: 2000),
        ] as [(shown: Int?, limit: Int)]
    )
    func rereadSize(shown: Int?, limit: Int) {
        let page = shown.map { LibraryTrackPage(items: Self.tracks($0), total: 5000) }

        #expect(LibraryPageRequest.rereading(page) == LibraryPageRequest(offset: 0, limit: limit))
    }

    @Test("a library section stops offering more at 2000 rows, whatever the total")
    func shownRowsAreBounded() {
        let below = LibraryTrackPage(items: Self.tracks(1999), total: 5000)
        let atBound = LibraryTrackPage(items: Self.tracks(2000), total: 5000)

        #expect(below.nextPage == LibraryPageRequest(offset: 1999, limit: 100))
        #expect(atBound.nextPage == nil)
    }

    private static func tracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(
                id: "u\($0)", title: "Song", artist: "Daft Punk", album: nil, durationSeconds: nil,
                status: .ready)
        }
    }
}
