import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "The server's results become the app's own values once, in the adapter", .timeLimit(.minutes(1))
)
struct WireMappingTests {

    @Test("a found item carries what the server said about ownership, and nothing else")
    func ownership() async throws {
        let owned = WireBody.found(id: "1") {
            $0.album = "Discovery"
            $0.durationSeconds = 245
            $0.year = 2001
            $0.explicit = true
            $0.owned = .init(status: .ready, trackId: "u1")
        }
        let plain = WireBody.found(id: "2")
        let transport = StubTransport(
            wire: WireBody.find([WireBody.foundSection(kind: .track, items: [owned, plain])]))

        let page = try? await Rig.readFirstPage(transport)

        #expect(
            page?.results == [
                Hit(kind: .track, title: "One More Time") {
                    $0.subtitle = "Daft Punk"
                    $0.imageURL = URL(string: "https://img.altune.test/1.jpg")
                    $0.identityKey = "identity-1"
                    $0.favoriteKey = "fav-1"
                    $0.sources = [HitSource(provider: "youtube", externalID: "1")]
                    $0.year = 2001
                    $0.durationSeconds = 245
                    $0.explicit = true
                    $0.album = "Discovery"
                    $0.ownership = Ownership(trackID: "u1", status: .ready)
                },
                MappedHit.found(id: "2"),
            ])
    }

    @Test("a found item's artists are its subtitle, joined, and none is no subtitle")
    func artistsSubtitle() async throws {
        let duet = WireBody.found(id: "1") { $0.artists = ["Daft Punk", "Pharrell Williams"] }
        let alone = WireBody.found(kind: .artist, id: "2") { $0.artists = [] }
        let transport = StubTransport(
            wire: WireBody.find([WireBody.foundSection(kind: .track, items: [duet, alone])]))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.results.map(\.subtitle) == ["Daft Punk, Pharrell Williams", nil])
    }

    @Test("a result kind the app does not know reads as other")
    func unknownKind() async throws {
        let body = WireBody.encoded(
            WireBody.find([
                WireBody.foundSection(
                    kind: .track,
                    items: [
                        WireBody.found(kind: .artist, id: "1"),
                        WireBody.found(kind: .playlist, id: "2"),
                        WireBody.found(kind: .unknown, id: "3"),
                    ])
            ]))
        let transport = StubTransport(
            json: UnknownWireValue(field: "kind", known: "artist", unknown: "podcast").swapped(
                in: body))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.results.map(\.kind) == [.other, .playlist, .other])
    }

    @Test("a source from a provider the app does not know is dropped")
    func unknownProvider() async throws {
        let body = WireBody.encoded(
            WireBody.find(top: WireBody.found(id: "1") { $0.sources[0].provider = .deezer }))
        let transport = StubTransport(
            json: UnknownWireValue(field: "provider", known: "deezer", unknown: "napster2").swapped(
                in: body))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.topResult?.sources == [])
    }

    @Test("a source with no external id is dropped")
    func sourceWithoutID() async throws {
        var wire = WireBody.found(kind: .album, id: "")
        wire.sources.append(.init(externalId: "i9", provider: .itunes, url: "https://x.test/i9"))
        let transport = StubTransport(wire: WireBody.find(top: wire))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.topResult?.sources == [HitSource(provider: "itunes", externalID: "i9")])
    }

    @Test("an owned item with a status the app does not know reads as still being saved")
    func unknownAcquisitionStatus() async throws {
        let body = WireBody.encoded(
            WireBody.find(top: WireBody.found { $0.owned = .init(status: .ready, trackId: "u1") }))
        let transport = StubTransport(
            json: UnknownWireValue(field: "status", known: "ready", unknown: "archived").swapped(
                in: body))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.topResult?.ownership == Ownership(trackID: "u1", status: .pending))
    }
}
