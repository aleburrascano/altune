import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Testing

private actor Reads {
    let calls = CallLog<Int>()
    private let gates: [Gate?]
    private let answers: [Result<String, RequestFailure>]
    private var made = 0

    init(gates: [Gate?], answers: [Result<String, RequestFailure>]) {
        self.gates = gates
        self.answers = answers
    }

    func next() async -> Result<String, RequestFailure> {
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
    private func loader(_ reads: Reads) -> Loader<String> {
        Loader<String>(
            signals: SearchSignals(), readClock: ReadClock(), work: .refreshArtistUnreleased,
            about: nil
        ) { (_: String?) async throws(RequestFailure) -> String in
            try await reads.next().get()
        }
    }

    private func cancellable(_ reads: Reads) -> Loader<String> {
        Loader<String>(
            signals: SearchSignals(), readClock: ReadClock(), work: .refreshArtistUnreleased,
            about: nil
        ) { (_: String?) async throws(RequestFailure) -> String in
            let answer = await reads.next()
            if Task.isCancelled { throw .cancelled }
            return try answer.get()
        }
    }

    @Test(
        "a read asked for while the first caller's read runs is made, even when that caller is cancelled"
    )
    func firstCallerCancelled() async throws {
        let first = Gate()
        let reads = Reads(gates: [first], answers: [.success("old"), .success("new")])
        let loader = cancellable(reads)

        let loading = Task { await loader.load() }
        try await reads.calls.waitForCalls(1)
        let again = Task { await loader.refresh() }
        try await eventually { loader.waitingReads == 1 }
        loading.cancel()
        await loading.finished()
        let failure = await again.finished()

        #expect(loader.state == .loaded("new"))
        #expect(failure == nil)
    }

    @Test("a load cancelled while it waits for its turn leaves the shown value as it was")
    func cancelledLoadKeepsTheValue() async throws {
        let held = Gate()
        let reads = Reads(gates: [nil, held], answers: [.success("old")])
        let loader = loader(reads)
        await loader.load()

        let pulling = Task { await loader.refresh() }
        try await reads.calls.waitForCalls(2)
        let loading = Task { await loader.load() }
        try await eventually { loader.waitingReads == 1 }
        loading.cancel()
        await ended(loading)

        #expect(loader.state.value == "old")
        await held.open()
        await ended(pulling)
    }

    @Test("a second read again while the first runs waits, so an older answer never lands last")
    func overlappingReadsEndOnTheNewest() async throws {
        let first = Gate()
        let second = Gate()
        let reads = Reads(
            gates: [nil, first, second],
            answers: [.success("loaded"), .success("old"), .success("new")])
        let loader = loader(reads)
        await loader.load()

        let older = Task { await loader.refresh() }
        try await reads.calls.waitForCalls(2)
        let newer = Task { await loader.refresh() }
        await second.open()
        await first.open()
        let failures = [await older.finished(), await newer.finished()]

        #expect(loader.value == "new")
        #expect(failures == [nil, nil])
    }

    @Test(
        "a read again while the first load runs waits for it, even when that load answers or fails last",
        arguments: [Result<String, RequestFailure>.success("old"), .failure(.timedOut)])
    func readAgainDuringTheFirstLoad(first answer: Result<String, RequestFailure>) async throws {
        let first = Gate()
        let reads = Reads(gates: [first], answers: [answer, .success("new")])
        let loader = loader(reads)

        let loading = Task { await loader.load() }
        try await reads.calls.waitForCalls(1)
        let again = Task { await loader.refresh() }
        await first.open()
        await loading.finished()
        let failure = await again.finished()

        #expect(loader.state == .loaded("new"))
        #expect(failure == nil)
    }

    @Test("a loader that has a value does not read again when it is asked to load if needed")
    func loadIfNeededKeepsTheValue() async throws {
        let reads = Reads(gates: [], answers: [.success("loaded"), .success("again")])
        let loader = loader(reads)
        await ended { await loader.loadIfNeeded() }

        await ended { await loader.loadIfNeeded() }

        #expect(await reads.calls.calls == [0])
        #expect(loader.state == .loaded("loaded"))
    }
}
