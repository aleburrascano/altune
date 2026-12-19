import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Testing

private actor Reads {
    let calls = CallLog<Int>()
    private let gates: [Gate?]
    private let answers: [String]
    private var made = 0

    init(gates: [Gate?], answers: [String]) {
        self.gates = gates
        self.answers = answers
    }

    func next() async -> String {
        let index = made
        made += 1
        await calls.record(index)
        if index < gates.count, let gate = gates[index] { await gate.pass() }
        return answers[min(index, answers.count - 1)]
    }
}

@MainActor
@Suite("A loader read again while a read runs ends on the newest answer", .timeLimit(.minutes(1)))
struct LoaderTests {
    @Test("a second read again while the first runs waits, so an older answer never lands last")
    func overlappingReadsEndOnTheNewest() async throws {
        let first = Gate()
        let second = Gate()
        let reads = Reads(gates: [nil, first, second], answers: ["loaded", "old", "new"])
        let loader = Loader<String>(
            signals: SearchSignals(), work: .refreshArtistUnreleased, about: nil
        ) {
            await reads.next()
        }
        await loader.load()

        let older = Task { await loader.refresh() }
        try await reads.calls.waitForCalls(2)
        let newer = Task { await loader.refresh() }
        await second.open()
        await first.open()
        let failures = [await older.value, await newer.value]

        #expect(loader.value == "new")
        #expect(failures == [nil, nil])
    }
}
