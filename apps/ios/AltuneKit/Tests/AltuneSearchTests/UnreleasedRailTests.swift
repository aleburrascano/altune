import AltuneSearch
import AltuneShared
import Testing

@Suite(
    "An artist's unreleased rail shows checking, a failure, still checking, nothing or its songs",
    .timeLimit(.minutes(1)))
struct UnreleasedRailTests {
    private static let leak = UnreleasedHit(identityKey: "leak", title: "Leak")

    @Test(
        "each load of the unreleased list picks one rail",
        arguments: [
            (Load<UnreleasedList>.loading, UnreleasedRail.checking),
            (.failed(.timedOut), .unavailable),
            (.loaded(.unserved), .unavailable),
            (.loaded(UnreleasedList(items: [], outcome: .pending)), .stillChecking),
            (.loaded(UnreleasedList(items: [])), .hidden),
            (.loaded(UnreleasedList(items: [leak], outcome: .pending)), .shown),
            (.loaded(UnreleasedList(items: [leak])), .shown),
        ])
    func rail(load: Load<UnreleasedList>, rail: UnreleasedRail) {
        #expect(load.rail == rail)
    }
}
