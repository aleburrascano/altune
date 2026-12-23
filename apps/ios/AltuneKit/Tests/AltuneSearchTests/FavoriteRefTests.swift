import AltuneSearch
import AltuneSearchTesting
import Testing

@Suite(
    "A favourite falls in its kind's section and opens its detail screen or a search",
    .timeLimit(.minutes(1)))
struct FavoriteRefTests {
    private static func entry(
        _ title: String,
        _ section: FavoriteSection?,
        subtitle: String? = nil,
        source: HitSource? = nil
    ) -> FavoriteEntry {
        FakeFavoritesServer.entry(
            FavoriteRef(kind: .other, title: title) {
                $0.subtitle = subtitle
                $0.source = source
                $0.section = section
            })
    }

    private static let source = HitSource(provider: "deezer", externalID: "42")

    @Test("a favourite with no section takes its kind's section, and other kinds have none")
    func section() {
        let track = FavoriteRef(kind: .track, title: "Song")
        let other = FavoriteRef(kind: .other, title: "Thing")
        let named = FavoriteRef(kind: .track, title: "Song") { $0.section = .playlist }

        #expect(track.section == .track)
        #expect(other.section == nil)
        #expect(named.section == .playlist)
    }

    @Test("a favourite with a source opens its detail screen")
    func opensDetail() {
        let opening = Self.entry("Discovery", .album, subtitle: "Daft Punk", source: Self.source)
            .opening

        #expect(
            opening
                == .detail(
                    DetailTarget(kind: .album, source: Self.source, query: "Discovery Daft Punk")))
    }

    @Test("each kind with a detail screen opens it")
    func opensEachDetailKind() {
        let kinds = [
            (FavoriteSection.artist, DetailKind.artist), (.album, .album), (.track, .track),
        ]
        for (section, detail) in kinds {
            let opening = Self.entry("Name", section, source: Self.source).opening
            guard case .detail(let target) = opening else {
                Issue.record("\(section) did not open a detail")
                continue
            }
            #expect(target.kind == detail)
        }
    }

    @Test("a favourite saved with no source opens a search for its title and subtitle")
    func opensSearchWithoutSource() {
        let opening = Self.entry("Discovery", .album, subtitle: "Daft Punk").opening

        #expect(opening == .search("Discovery Daft Punk"))
    }

    @Test("a favourite with no subtitle searches for its title alone")
    func searchesTitleAlone() {
        #expect(Self.entry("Daft Punk", .artist).opening == .search("Daft Punk"))
    }

    @Test("a playlist opens a search even when it has a source")
    func playlistOpensSearch() {
        let opening = Self.entry("Mix", .playlist, subtitle: "Me", source: Self.source).opening

        #expect(opening == .search("Mix Me"))
    }

    @Test("a fallback search leaves Discover at its root, and a detail leaves it as it is")
    func searchResetsDiscoverPath() {
        let open = ["track", "album"]
        let target = DetailTarget(kind: .album, source: Self.source, query: "Discovery")

        #expect(FavoriteOpening.search("Mix").discoverPath(from: open).isEmpty)
        #expect(FavoriteOpening.detail(target).discoverPath(from: open) == open)
    }

    @Test("a favourite with a source but a name too short to find again opens a search")
    func shortNameOpensSearch() {
        let opening = Self.entry("A", .album, source: Self.source).opening

        #expect(opening == .search("A"))
    }
}
