import AltuneSearch
import Foundation
import Testing

@Suite("An unreleased card offers save or open", .timeLimit(.minutes(1)))
struct UnreleasedCardRowTests {
    private let link = HitSource(provider: "youtube", externalID: "v1")

    @Test("a track with audio and an artist is offered to save, as the best version")
    func saveable() {
        let row = UnreleasedRowValue(
            UnreleasedHit(
                identityKey: "a", title: "Leak", artistName: "Daft Punk",
                bestVersionTitle: "Leak v2", audioLinks: [link]))

        #expect(row.card == .add)
        #expect(
            row.saveHit
                == Hit(
                    kind: .track, title: "Leak v2", subtitle: "Daft Punk", identityKey: "a",
                    sources: [link], album: "UNRELEASED", confidence: .medium))
    }

    @Test("a track with no audio goes to Genius when it can, and a nameless one is not offered")
    func fallbacks() {
        let genius = UnreleasedRowValue(
            UnreleasedHit(
                identityKey: "b", title: "Demo", artistName: "Daft Punk",
                geniusURL: URL(string: "https://genius.test/demo")))
        let unnamed = UnreleasedRowValue(
            UnreleasedHit(identityKey: "c", title: "Snip", audioLinks: [link]))

        #expect(genius.card == .genius)
        #expect(genius.geniusURL?.absoluteString == "https://genius.test/demo")
        #expect(unnamed.card == .disabled)
    }
}
