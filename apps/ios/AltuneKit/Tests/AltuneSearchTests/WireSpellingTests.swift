import AltuneAPI
import Testing

@testable import AltuneSearch

@Suite("The adapters spell each kind and confidence as the API does")
struct WireSpellingTests {
    @Test(
        "each kind the API names becomes its favourite section, and an unknown one none",
        arguments: [
            (Schema.ResultKindName.artist, FavoriteSection?.some(.artist)),
            (.album, .album), (.track, .track), (.playlist, .playlist), (.unknown, nil),
        ])
    func section(wire: Schema.ResultKindName, section: FavoriteSection?) {
        #expect(WireMapping.section(wire) == section)
    }

    @Test(
        "each kind is sent with the API's name for it, and other as unknown",
        arguments: [
            (HitKind.track, Schema.ResultKindName.track), (.album, .album), (.artist, .artist),
            (.playlist, .playlist), (.other, .unknown),
        ])
    func kindName(kind: HitKind, wire: Schema.ResultKindName) {
        #expect(WireMapping.name(kind) == wire)
    }

    @Test("each favourite section is sent with the API's name for it")
    func sectionName() {
        for section in FavoriteSection.allCases {
            #expect(WireMapping.section(WireMapping.name(section)) == section)
        }
    }

    @Test(
        "each confidence the API names becomes the same confidence, spelled the same in events",
        arguments: Schema.ConfidenceName.allCases)
    func confidence(wire: Schema.ConfidenceName) {
        #expect(EventSpelling.confidence(WireMapping.confidence(wire)) == wire.rawValue)
    }

    @Test(
        "each kind is spelled in events as the event schema names it",
        arguments: [
            (HitKind.track, "track"), (.album, "album"), (.artist, "artist"),
            (.playlist, "playlist"), (.other, "other"),
        ])
    func eventKind(kind: HitKind, name: String) {
        #expect(EventSpelling.kind(kind) == name)
    }
}
