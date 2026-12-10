import AltunePlayback
import Testing

/// `#expect` cannot call a mutating member, so the budget sits behind a reference.
private final class Budget {
    private var inner = RecoveryBudget()

    func claim(_ trackID: String, at nowMs: Int) -> Bool {
        inner.claim(trackID: trackID, nowMs: nowMs)
    }

    func reset() {
        inner.reset()
    }
}

@Suite(.timeLimit(.minutes(1)))
struct RecoveryBudgetTests {
    @Test("a track gets two quick attempts, then waits 30 seconds, then 60, then 120")
    func backoff() {
        let budget = Budget()
        #expect(budget.claim("a", at: 0))
        #expect(budget.claim("a", at: 1))
        #expect(!budget.claim("a", at: 29_000))
        #expect(budget.claim("a", at: 30_001))
        #expect(!budget.claim("a", at: 30_001 + 59_999))
        #expect(budget.claim("a", at: 30_001 + 60_000))
        #expect(!budget.claim("a", at: 30_001 + 60_000 + 119_999))
        #expect(budget.claim("a", at: 30_001 + 60_000 + 120_000))
    }

    @Test("tracks are counted apart")
    func perTrack() {
        let budget = Budget()
        for _ in 0..<2 { #expect(budget.claim("a", at: 0)) }
        #expect(!budget.claim("a", at: 1))
        #expect(budget.claim("b", at: 1))
    }

    @Test("a track left alone for ten minutes starts fresh")
    func forgets() {
        let budget = Budget()
        for _ in 0..<3 { _ = budget.claim("a", at: 0) }
        #expect(!budget.claim("a", at: 1_000))
        #expect(budget.claim("a", at: 600_000))
        #expect(budget.claim("a", at: 600_001))
    }

    @Test("a clock that went backwards forgets the run instead of blocking forever")
    func backwards() {
        let budget = Budget()
        for _ in 0..<2 { _ = budget.claim("a", at: 5_000) }
        #expect(budget.claim("a", at: 100))
    }

    @Test("at most 64 tracks are remembered, and none is refused once one is forgotten")
    func capped() {
        let budget = Budget()
        for index in 0..<64 { #expect(budget.claim("t\(index)", at: 0)) }
        #expect(!budget.claim("extra", at: 1))
        #expect(budget.claim("t0", at: 1))
        #expect(budget.claim("extra", at: 600_000))
    }

    @Test("reset forgets every attempt")
    func reset() {
        let budget = Budget()
        for _ in 0..<3 { _ = budget.claim("a", at: 0) }
        budget.reset()
        #expect(budget.claim("a", at: 1))
    }
}
