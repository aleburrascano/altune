import AltuneSearch
import Foundation
import Testing

@Suite("An unreleased card offers save or open", .timeLimit(.minutes(1)))
struct UnreleasedCardRowTests {
    private let link = HitSource(provider: "youtube", externalID: "v1")

    @Test("a track with audio and an artist is offered to save, as the best version")
    func saveable() {
        let row = UnreleasedRowValue(
            UnreleasedHit(identityKey: "a", title: "Leak") {
                $0.artistName = "Daft Punk"
                $0.bestVersionTitle = "Leak v2"
                $0.audioLinks = [link]
            })

        #expect(row.card == .add)
        #expect(
            row.saveHit
                == Hit(kind: .track, title: "Leak v2") {
                    $0.subtitle = "Daft Punk"
                    $0.identityKey = "a"
                    $0.sources = [link]
                    $0.album = "UNRELEASED"
                    $0.confidence = .medium
                })
    }

    @Test("a track with no audio links to its Genius page")
    func genius() {
        let genius = UnreleasedRowValue(
            UnreleasedHit(identityKey: "b", title: "Demo") {
                $0.artistName = "Daft Punk"
                $0.geniusURL = URL(string: "https://genius.test/demo")
            })

        #expect(genius.geniusURL?.absoluteString == "https://genius.test/demo")
    }
}
