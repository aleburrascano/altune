import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Listed favourites keep their key, kind, source and web picture", .timeLimit(.minutes(1)))
struct FavoriteWireTests {

    @Test("favourites are listed, and an entry with no key is left out")
    func favouritesList() async throws {
        let body = WireBody.encoded(
            WireBody.favorites([
                WireBody.favorite(key: "fav-1", title: "Song") { $0.subtitle = "Daft Punk" },
                WireBody.favorite(key: "fav-2", title: "Show") { $0.kind = .artist },
                WireBody.favorite(key: "", title: "No key") { $0.kind = .album },
            ]))
        let transport = StubTransport(
            json: UnknownWireValue(field: "kind", known: "artist", unknown: "podcast").swapped(
                in: body))

        let list = try await Rig.liveServers(transport).collection.favorites.list()

        #expect(
            list
                == FavoriteList(
                    entries: [
                        FavoriteEntry(
                            key: "fav-1",
                            ref: FavoriteRef(kind: .track, title: "Song") {
                                $0.subtitle = "Daft Punk"
                                $0.section = .track
                            }),
                        FavoriteEntry(
                            key: "fav-2",
                            ref: FavoriteRef(kind: .other, title: "Show")),
                    ], total: 3))
    }

    @Test("a listed favourite keeps its source, and one with an unknown provider has none")
    func favouritesListSources() async throws {
        let body = WireBody.encoded(
            WireBody.favorites([
                WireBody.favorite(key: "k1", title: "A") {
                    $0.kind = .album
                    $0.provider = .deezer
                    $0.externalId = "42"
                },
                WireBody.favorite(key: "k2", title: "P") { $0.kind = .playlist },
                WireBody.favorite(key: "k3", title: "T") {
                    $0.kind = .track
                    $0.provider = .itunes
                    $0.externalId = "7"
                },
            ]))
        let transport = StubTransport(
            json: UnknownWireValue(field: "provider", known: "itunes", unknown: "zzz").swapped(
                in: body))

        let list = try await Rig.liveServers(transport).collection.favorites.list()

        #expect(
            list
                == FavoriteList(
                    entries: [
                        FavoriteEntry(
                            key: "k1",
                            ref: FavoriteRef(kind: .album, title: "A") {
                                $0.source = HitSource(provider: "deezer", externalID: "42")
                            }),
                        FavoriteEntry(
                            key: "k2",
                            ref: FavoriteRef(kind: .playlist, title: "P") {
                                $0.section = .playlist
                            }),
                        FavoriteEntry(
                            key: "k3",
                            ref: FavoriteRef(kind: .track, title: "T")),
                    ], total: 3))
    }

    @Test("a listed favourite with an empty external id has no source, like an unknown provider")
    func emptyExternalIDHasNoSource() async throws {
        let transport = StubTransport(
            wire: WireBody.favorites([
                WireBody.favorite(key: "k1", title: "A") {
                    $0.kind = .album
                    $0.provider = .deezer
                    $0.externalId = ""
                },
                WireBody.favorite(key: "k2", title: "B") {
                    $0.kind = .album
                    $0.provider = .deezer
                    $0.externalId = "42"
                },
            ]))

        let list = try await Rig.liveServers(transport).collection.favorites.list()

        #expect(
            list
                == FavoriteList(
                    entries: [
                        FavoriteEntry(
                            key: "k1",
                            ref: FavoriteRef(kind: .album, title: "A")),
                        FavoriteEntry(
                            key: "k2",
                            ref: FavoriteRef(kind: .album, title: "B") {
                                $0.source = HitSource(provider: "deezer", externalID: "42")
                            }),
                    ], total: 2))
    }

    @Test(
        "a picture link is kept only when it is an http or https link with a host",
        arguments: Seeded.links(seed: 4481, count: 60)
    )
    func onlyWebLinksAreKept(link: Link) async throws {
        let transport = StubTransport(
            wire: WireBody.favorites([
                WireBody.favorite(key: "k", title: "A") {
                    $0.kind = .album
                    $0.imageUrl = link.text
                }
            ]))

        let list = try await Rig.liveServers(transport).collection.favorites.list()

        let picture = link.isWebLink ? URL(string: link.text) : nil
        #expect(
            list
                == FavoriteList(
                    entries: [
                        FavoriteEntry(
                            key: "k",
                            ref: FavoriteRef(kind: .album, title: "A") { $0.imageURL = picture })
                    ], total: 1))
    }

    @Test("a listed favourite with an empty subtitle has none")
    func emptySubtitleIsNone() async throws {
        let transport = StubTransport(
            wire: WireBody.favorites([
                WireBody.favorite(key: "fav-1", title: "Song") { $0.subtitle = "" },
                WireBody.favorite(key: "fav-2", title: "Other") { $0.subtitle = "Daft Punk" },
            ]))

        let list = try await Rig.liveServers(transport).collection.favorites.list()

        #expect(
            list
                == FavoriteList(
                    entries: [
                        FavoriteEntry(
                            key: "fav-1",
                            ref: FavoriteRef(kind: .track, title: "Song")),
                        FavoriteEntry(
                            key: "fav-2",
                            ref: FavoriteRef(kind: .track, title: "Other") {
                                $0.subtitle = "Daft Punk"
                            }),
                    ], total: 2))
    }
}
