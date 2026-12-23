import AltunePlayerWiring
import AltuneSearch
import AltuneSearchTesting
import AltuneTelemetry
import Testing

@Suite(.timeLimit(.minutes(1)))
struct ResultClicksTests {
    private func hit(
        _ id: String, signature: ResultSignature? = nil, confidence: Confidence? = nil
    ) -> Hit {
        Hit(kind: .track, title: "Title \(id)") {
            $0.subtitle = "Sub \(id)"
            $0.sources = [HitSource(provider: "spotify", externalID: ExternalID(id))]
            $0.resultSignature = signature
            $0.confidence = confidence
        }
    }

    @Test("the click says where the tapped result stood in the whole list, and which search")
    func rankInList() {
        let list = [hit("a"), hit("b"), hit("c", confidence: .high)]
        let event = ResultClicks.event(tapped: list[2], among: list, searchID: "s-1")

        #expect(event.type == .resultClicked)
        #expect(event.searchID == "s-1")
        #expect(event.payload?["position"] == .int(2))
        #expect(event.payload?["external_id"] == .string("c"))
        #expect(event.payload?["title"] == nil)
        #expect(event.payload?["subtitle"] == nil)
        #expect(event.payload?["kind"] == .string("track"))
        #expect(event.payload?["provider"] == .string("spotify"))
        #expect(event.payload?["confidence"] == .string("high"))
    }

    @Test("a result found only by its signature is still placed in the list")
    func rankBySignature() {
        let tapped = Hit(kind: .album, title: "T") { $0.resultSignature = "sig" }
        let list = [
            hit("a"),
            Hit(kind: .album, title: "T2") { $0.resultSignature = "sig" },
        ]
        let event = ResultClicks.event(tapped: tapped, among: list, searchID: nil)

        #expect(event.payload?["position"] == .int(1))
        #expect(event.payload?["result_signature"] == .string("sig"))
        #expect(event.searchID == nil)
    }
}
