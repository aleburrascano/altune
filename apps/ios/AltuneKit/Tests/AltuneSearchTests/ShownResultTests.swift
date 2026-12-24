import AltuneSearch
import Testing

@Suite(
    "A shown result carries the hit's signature, first source and confidence",
    .timeLimit(.minutes(1)))
struct ShownResultTests {
    @Test("a shown result takes the signature, the first source and whether it is the top one")
    func fromHit() {
        let hit = Hit(kind: .track, title: "Song t1") {
            $0.sources = [Fixture.source("t1"), Fixture.source("t2")]
            $0.resultSignature = "sig-1"
        }
        let shown = ShownResult(hit: hit, isTop: true)

        #expect(shown.resultSignature == "sig-1")
        #expect(shown.provider == "deezer")
        #expect(shown.externalID == ExternalID("t1"))
        #expect(shown.isTop)
    }
}
