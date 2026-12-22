import AltuneSearch
import Testing

@Suite("A source is named in failure reports as its provider and id", .timeLimit(.minutes(1)))
struct HitSourceTests {
    @Test("a source's reference is its provider, a colon and its external id")
    func reference() {
        let source = HitSource(provider: "deezer", externalID: ExternalID("3135556"))

        #expect(source.reference == "deezer:3135556")
    }
}
