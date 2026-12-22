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
            (.loaded(UnreleasedList(items: [], isPending: true)), .stillChecking),
            (.loaded(UnreleasedList(items: [], isPending: false)), .hidden),
            (.loaded(UnreleasedList(items: [leak], isPending: true)), .shown),
            (.loaded(UnreleasedList(items: [leak], isPending: false)), .shown),
        ])
    func rail(load: Load<UnreleasedList>, rail: UnreleasedRail) {
        #expect(load.rail == rail)
    }
}
