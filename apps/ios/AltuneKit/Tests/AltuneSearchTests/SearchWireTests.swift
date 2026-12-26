import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "A search page keeps the server's sections and order, and empty text is no text",
    .timeLimit(.minutes(1)))
struct SearchWireTests {

    @Test("the server's sections, top result and order are kept as sent")
    func sections() async throws {
        let tracks = [WireBody.found(id: "1"), WireBody.found(id: "2")]
        let albums = [WireBody.found(kind: .album, id: "3")]
        let transport = StubTransport(
            wire: WireBody.find(
                top: WireBody.found(kind: .artist, id: "4"),
                [
                    WireBody.foundSection(kind: .album, items: albums, hasMore: true),
                    WireBody.foundSection(kind: .track, items: tracks),
                ]))

        let page = try? await Rig.readFirstPage(transport)

        let album = MappedHit.found(.album, id: "3")
        let songs = [MappedHit.found(id: "1"), MappedHit.found(id: "2")]
        let artist = MappedHit.found(.artist, id: "4")
        #expect(
            page?.sections == [
                HitSection(kind: .album, hasMore: true, items: [album]),
                HitSection(kind: .track, hasMore: false, items: songs),
            ])
        #expect(page?.topResult == artist)
        #expect(page?.results == [artist, album] + songs)
    }

    @Test("a section of a kind the app does not know is kept as other")
    func unknownSectionKind() async throws {
        let item = WireBody.found(kind: .artist, id: "1")
        let body = WireBody.encoded(
            WireBody.find([WireBody.foundSection(kind: .artist, items: [item])]))
        let transport = StubTransport(
            json: UnknownWireValue(field: "kind", known: "artist", unknown: "podcast").swapped(
                in: body))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.sections.map(\.kind) == [.other])
    }

    @Test("empty text the server sends is no text: an image or an album")
    func emptyTextIsNone() async throws {
        let wire = WireBody.found(id: "1") {
            $0.imageUrl = ""
            $0.album = ""
        }
        let transport = StubTransport(wire: WireBody.find(top: wire))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.topResult?.imageURL == nil)
        #expect(page?.topResult?.album == nil)
    }

    @Test("an empty search id from the server is no search id")
    func emptySearchID() async throws {
        let transport = StubTransport(
            wire: WireBody.find(top: WireBody.found(id: "1"), searchID: ""))

        let page = try? await Rig.readFirstPage(transport)

        #expect(page?.topResult == MappedHit.found(id: "1"))
        #expect(page?.searchID == nil)
    }

    @Test("an unknown suggestion kind reads as a plain search")
    func suggestions() async throws {
        let body = WireBody.encoded(
            Schema.SuggestResponse(suggestions: [
                .init(kind: .artist, popularity: 9, text: "daft punk"),
                .init(kind: .album, popularity: 1, text: "daft club"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue(field: "kind", known: "album", unknown: "event").swapped(
                in: body))

        let found = try await Rig.liveServers(transport).catalog.search.suggest("daf")

        #expect(found.map(\.kind) == [.artist, .query])
    }
}
