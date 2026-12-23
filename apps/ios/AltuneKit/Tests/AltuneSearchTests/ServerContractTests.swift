import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import Foundation
import Testing

enum ServerKind: String, CaseIterable, Sendable, CustomTestStringConvertible {
    case fake
    case openAPI

    var testDescription: String { rawValue }
}

struct ServerWorld {
    let servers: SearchServers
    let fillFavorites: @Sendable () async -> Void
    let refuse: @Sendable (Bool) async -> Void
    let answerRetries: @Sendable (RetryOutcome) async -> Void
    let stockLibrary: @Sendable ([String]) async -> Void

    static func make(_ kind: ServerKind) -> ServerWorld {
        switch kind {
        case .fake:
            return fake()
        case .openAPI:
            return openAPI()
        }
    }

    private static func fake() -> ServerWorld {
        let rig = Rig()
        return ServerWorld(
            servers: rig.servers,
            fillFavorites: { await rig.favorites.fillUp() },
            refuse: { refused in
                let failure: RequestFailure? = refused ? .refused(.server) : nil
                await rig.favorites.failChanges(with: failure)
                await rig.library.fail(with: failure)
                await rig.detail.set(
                    albumTracks: failure.map { .failure($0) } ?? .success(HitList(items: [])))
                await rig.search.onSearch { _ in .failure(failure ?? .refused(.server)) }
            },
            answerRetries: { await rig.library.answerRetries(with: $0) },
            stockLibrary: { ids in
                let tracks = ids.map {
                    LibraryTrack(id: TrackID($0), title: "Song") {
                        $0.artist = "Daft Punk"
                        $0.status = .ready
                    }
                }
                await rig.detail.set(
                    library: .success(LibraryTrackPage(items: tracks, total: ids.count)))
            }
        )
    }

    private static func openAPI() -> ServerWorld {
        let server = WireServer()
        let transport = StubTransport { server.reply($0) }
        return ServerWorld(
            servers: Rig.liveServers(transport),
            fillFavorites: { server.fillFavorites() },
            refuse: { server.refuse(with: $0 ? 503 : nil) },
            answerRetries: { outcome in
                switch outcome {
                case .started:
                    server.answerRetries(with: 202)
                case .notFailed:
                    server.answerRetries(with: 409)
                case .gone:
                    server.answerRetries(with: 404)
                }
            },
            stockLibrary: { server.stockLibrary($0) }
        )
    }
}

@Suite("The fakes answer as the OpenAPI adapters do", .timeLimit(.minutes(1)))
struct ServerContractTests {
    private static let source = HitSource(provider: "deezer", externalID: "9")

    private static func ref(
        _ kind: HitKind = .track,
        _ title: String = "Song",
        _ fill: (inout FavoriteRef) -> Void = { _ in }
    ) -> FavoriteRef {
        FavoriteRef(kind: kind, title: title) {
            $0.subtitle = "Ada"
            $0.source = source
            fill(&$0)
        }
    }

    @Test(
        "a favourite added twice is listed once, with what was sent", arguments: ServerKind.allCases
    )
    func favouriteAddedOnce(kind: ServerKind) async throws {
        let favorites = ServerWorld.make(kind).servers.collection.favorites

        _ = try await favorites.add(Self.ref())
        let outcome = try await favorites.add(Self.ref())
        let list = try await favorites.list()

        #expect(outcome == .added)
        #expect(list.total == 1)
        let entry = try #require(list.entries.first)
        #expect(entry.kind == .track)
        #expect(entry.title == "Song")
        #expect(entry.subtitle == "Ada")
        #expect(entry.source == Self.source)
    }

    @Test(
        "the library is read a page at a time, by offset and limit, with the whole total",
        arguments: ServerKind.allCases
    )
    func libraryPages(kind: ServerKind) async throws {
        let world = ServerWorld.make(kind)
        await world.stockLibrary(["u1", "u2", "u3", "u4", "u5"])

        let middle = try await world.servers.catalog.detail.libraryTracks(
            .album(identityKey: "k"), LibraryPageRequest(offset: 2, limit: 2))
        let last = try await world.servers.catalog.detail.libraryTracks(
            .album(identityKey: "k"), LibraryPageRequest(offset: 4, limit: 2))

        #expect(middle.items.map(\.id) == ["u3", "u4"])
        #expect(last.items.map(\.id) == ["u5"])
        #expect(middle.total == 5)
        #expect(last.total == 5)
    }

    @Test("the newest favourite is listed first", arguments: ServerKind.allCases)
    func newestFirst(kind: ServerKind) async throws {
        let favorites = ServerWorld.make(kind).servers.collection.favorites

        _ = try await favorites.add(Self.ref(.track, "First"))
        _ = try await favorites.add(Self.ref(.track, "Second"))

        #expect(try await favorites.list().entries.map(\.title) == ["Second", "First"])
    }

    @Test(
        "a removal takes only the favourite of the same kind, title and artist",
        arguments: ServerKind.allCases
    )
    func removalByKey(kind: ServerKind) async throws {
        let favorites = ServerWorld.make(kind).servers.collection.favorites
        _ = try await favorites.add(Self.ref(.track, "Song") { $0.subtitle = "Ada" })
        _ = try await favorites.add(Self.ref(.track, "Song") { $0.subtitle = "Bo" })
        _ = try await favorites.add(Self.ref(.album, "Song") { $0.subtitle = "Ada" })

        try await favorites.remove(
            Self.ref(.track, "song") {
                $0.subtitle = "ADA"
                $0.imageURL = URL(string: "https://i.test/1")
            })

        let left = try await favorites.list().entries
        #expect(left.map(\.kind) == [.album, .track])
        #expect(left.map(\.subtitle) == ["Ada", "Bo"])
    }

    @Test(
        "full favourites refuse a new one and still take one they hold",
        arguments: ServerKind.allCases
    )
    func fullFavourites(kind: ServerKind) async throws {
        let world = ServerWorld.make(kind)
        _ = try await world.servers.collection.favorites.add(Self.ref(.track, "Held"))
        await world.fillFavorites()

        let new = try await world.servers.collection.favorites.add(Self.ref(.track, "New"))
        let held = try await world.servers.collection.favorites.add(Self.ref(.track, "Held"))

        #expect(new == .full)
        #expect(held == .added)
        #expect(try await world.servers.collection.favorites.list().total == 1)
    }

    @Test("a favourite with no title is rejected", arguments: ServerKind.allCases)
    func favouriteWithoutTitle(kind: ServerKind) async {
        let favorites = ServerWorld.make(kind).servers.collection.favorites

        let result = await #expect(throws: RequestFailure.self) {
            try await favorites.add(Self.ref(.track, "  "))
        }

        #expect(result == .refused(.rejected))
    }

    @Test(
        "a refused change throws the server's failure and changes nothing",
        arguments: ServerKind.allCases
    )
    func refusedChange(kind: ServerKind) async throws {
        let world = ServerWorld.make(kind)
        await world.refuse(true)

        let result = await #expect(throws: RequestFailure.self) {
            try await world.servers.collection.favorites.add(Self.ref())
        }
        await world.refuse(false)

        #expect(result == .refused(.server))
        #expect(try await world.servers.collection.favorites.list().entries.isEmpty)
    }

    @Test("a saved track starts downloading", arguments: ServerKind.allCases)
    func savedTrackDownloads(kind: ServerKind) async throws {
        let library = ServerWorld.make(kind).servers.collection.library

        let saved = try await library.addTrack(NewTrack(hit: Hit(kind: .track, title: "Song")))

        #expect(saved.status == .pending)
        #expect(!saved.id.value.isEmpty)
    }

    @Test(
        "a retry says whether it started, the track was not failed, or it is gone",
        arguments: ServerKind.allCases, [RetryOutcome.started, .notFailed, .gone]
    )
    func retryOutcomes(kind: ServerKind, outcome: RetryOutcome) async throws {
        let world = ServerWorld.make(kind)
        await world.answerRetries(outcome)

        #expect(try await world.servers.collection.library.retryDownload(trackID: "u1") == outcome)
    }

    @Test(
        "a refused search, save or album throws the server's failure",
        arguments: ServerKind.allCases
    )
    func refusals(kind: ServerKind) async {
        let world = ServerWorld.make(kind)
        await world.refuse(true)

        let search = await #expect(throws: RequestFailure.self) {
            try await world.servers.catalog.search.search(SearchRequest(query: "daft", limit: 20))
        }
        let save = await #expect(throws: RequestFailure.self) {
            try await world.servers.collection.library.addTrack(
                NewTrack(hit: Hit(kind: .track, title: "x")))
        }
        let album = await #expect(throws: RequestFailure.self) {
            try await world.servers.catalog.detail.albumTracks(
                of: Self.source, hint: AlbumHint(title: "A", artist: nil))
        }

        #expect([search, save, album] == Array(repeating: .refused(.server), count: 3))
    }

    @Test(
        "a source with nothing to give answers empty, finished lists",
        arguments: ServerKind.allCases
    )
    func emptyAnswers(kind: ServerKind) async throws {
        let servers = ServerWorld.make(kind).servers
        let empty = HitList(items: [])

        let album = try await servers.catalog.detail.albumTracks(
            of: Self.source, hint: AlbumHint(title: "A", artist: nil))
        let related = try await servers.catalog.detail.relatedTracks(of: Self.source)
        let content = try await servers.catalog.detail.artistContent(of: Self.source)
        let unreleased = try await servers.catalog.detail.artistUnreleased(
            of: Self.source, artistName: "Ada", matching: "")
        let library = try await servers.catalog.detail.libraryTracks(
            .album(identityKey: "k"), .rereading(nil))
        let lookup = EnrichmentLookup(kind: .album, title: "A")

        #expect(album == empty)
        #expect(related == empty)
        #expect(content == ArtistContent(topTracks: empty, albums: empty))
        #expect(unreleased == UnreleasedList(items: []))
        #expect(library == LibraryTrackPage(items: [], total: 0))
        #expect(try await servers.catalog.detail.releaseYear(of: lookup) == nil)
        #expect(try await servers.catalog.detail.guestArtists(of: lookup).isEmpty)
        #expect(try await servers.catalog.search.history().isEmpty)
        #expect(try await servers.catalog.search.suggest("da").isEmpty)
        #expect(try await servers.catalog.search.unreleased(matching: "da").isEmpty)
    }
}
