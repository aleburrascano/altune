import AltuneSearch
import AltuneShared
import Testing

@Suite("A read that left the line gives back the state it found", .timeLimit(.minutes(1)))
struct SkippedReadTests {
    @Test(
        "a state that left the line before its turn goes back to what it was, unless another read changed it"
    )
    func loadMoreAfterSkip() {
        #expect(ReadEnded.skipped.shown(MorePages.loading, before: .idle) == .idle)
        #expect(ReadEnded.skipped.shown(MorePages.loading, before: .failed("x")) == .failed("x"))
        #expect(ReadEnded.read.shown(MorePages.idle, before: .failed("x")) == .idle)
        #expect(ReadEnded.skipped.shown(MorePages.idle, before: .failed("x")) == .idle)
        #expect(ReadEnded.skipped.shown(ResolutionPhase.loading, before: .missing) == .missing)
        #expect(ReadEnded.skipped.shown(Load<Int>.loading, before: .loaded(1)) == .loaded(1))
        #expect(ReadEnded.skipped.shown(Load<Int>.loaded(2), before: .loaded(1)) == .loaded(2))
        #expect(ReadEnded.read.shown(Load<Int>.loading, before: .loaded(1)) == .loading)
    }
}
