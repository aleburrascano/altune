import AltuneSearch
import Testing

@Suite(
    "A shown result carries the hit's signature, first source and confidence",
    .timeLimit(.minutes(1)))
struct ShownResultTests {
    @Test("a shown result takes the signature, the first source and whether it is the top one")
    func fromHit() {
        let hit = Fixture.track("t1")
        let shown = ShownResult(hit: hit, isTop: true)

        #expect(shown.resultSignature == hit.resultSignature)
        #expect(shown.provider == Fixture.provider)
        #expect(shown.externalID == ExternalID("t1"))
        #expect(shown.isTop)
    }
}
