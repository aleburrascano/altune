import AltuneSearch
import Testing

@Suite(
    "An unreleased list says whether it is pending and whether it was served",
    .timeLimit(.minutes(1)))
struct UnreleasedListTests {
    @Test(
        "only a pending list is pending, and only a failed one is not served",
        arguments: [
            (ProviderOutcome.answered, false, true), (.pending, true, true),
            (.failed, false, false),
        ])
    func outcome(outcome: ProviderOutcome, isPending: Bool, isServed: Bool) {
        let list = UnreleasedList(items: [], outcome: outcome)

        #expect(list.isPending == isPending)
        #expect(list.isServed == isServed)
    }
}
