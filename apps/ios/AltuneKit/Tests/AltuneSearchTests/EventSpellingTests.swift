import AltuneSearch
import Testing

@Suite("The events name each kind and confidence as the event schema does", .timeLimit(.minutes(1)))
struct EventSpellingTests {
    @Test(
        "each kind is named as the event schema names it",
        arguments: [
            (HitKind.track, "track"), (.album, "album"), (.artist, "artist"),
            (.playlist, "playlist"), (.other, "other"),
        ])
    func kind(kind: HitKind, name: String) {
        #expect(EventSpelling.kind(kind) == name)
    }

    @Test(
        "each confidence is named as the event schema names it",
        arguments: [(Confidence.low, "low"), (.medium, "medium"), (.high, "high")])
    func confidence(confidence: Confidence, name: String) {
        #expect(EventSpelling.confidence(confidence) == name)
    }
}
