import AltuneSearch
import Testing

@Suite(.timeLimit(.minutes(1)))
struct NewTrackTests {
    @Test(
        "a new track keeps only the sources with an id, at most 16, in the hit's order",
        arguments: Seeded.sourceMixes(seed: 4481, count: 80)
    )
    func sourceProperties(mix: SourceMix) {
        let sources = mix.hasID.enumerated().map {
            HitSource(provider: "deezer", externalID: $0.element ? "id\($0.offset)" : "")
        }
        let withID = sources.filter { !$0.externalID.value.isEmpty }

        let kept = NewTrack(hit: Hit(kind: .track, title: "x", sources: sources)).sources

        #expect(kept.allSatisfy { !$0.externalID.value.isEmpty })
        #expect(kept.count == min(withID.count, NewTrack.maximumSources))
        #expect(kept == Array(withID.prefix(kept.count)))
    }
}
