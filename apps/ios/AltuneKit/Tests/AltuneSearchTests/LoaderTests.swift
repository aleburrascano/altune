import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private actor Reads {
    let calls = CallLog<Int>()
    private let gates: [Gate?]
    private let answers: [Result<[UnreleasedHit], RequestFailure>]
    private let stopsWhenCancelled: Bool
    private var made = 0

    init(
        gates: [Gate?],
        answers: [Result<[UnreleasedHit], RequestFailure>],
        stopsWhenCancelled: Bool = false
    ) {
        self.gates = gates
        self.answers = answers
        self.stopsWhenCancelled = stopsWhenCancelled
    }

    func next() async -> Result<[UnreleasedHit], RequestFailure> {
        let index = made
        made += 1
        await calls.record(index)
        if index < gates.count, let gate = gates[index] { await gate.pass() }
        if stopsWhenCancelled, Task.isCancelled { return .failure(.cancelled) }
        return answers[min(index, answers.count - 1)]
    }
}

private func leak(_ title: String) -> UnreleasedHit {
    UnreleasedHit(identityKey: IdentityKey(title), title: title)
}

@MainActor
@Suite("A loader read again while a read runs ends on the newest answer", .timeLimit(.minutes(1)))
struct LoaderTests {
    let rig = Rig()

    private func search(_ reads: Reads) async -> SearchModel {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in await reads.next() }
        return rig.searchModel()
    }

    private func shown(_ results: ResultsModel) -> [String]? {
        results.unreleasedView(isPreview: false).shownTitles
    }

    @Test(
        "a read asked for while the first caller's read runs is made, even when that caller is cancelled"
    )
    func firstCallerCancelled() async throws {
        let first = Gate()
        let reads = Reads(
            gates: [nil, first],
            answers: [.success([leak("shown")]), .success([leak("old")]), .success([leak("new")])],
            stopsWhenCancelled: true)
        let model = await search(reads)
        await model.submit("daft")
        let results = try #require(model.results)

        let loading = Task { await results.unreleased.load() }
        try await reads.calls.waitForCalls(2)
        let again = started { await results.unreleased.load() }
        loading.cancel()
        await loading.finished()
        await again.finished()

        #expect(shown(results) == ["new"])
        #expect(await reads.calls.calls == [0, 1, 2])
    }

    @Test("a load cancelled while it waits for its turn leaves the shown list as it was")
    func cancelledLoadKeepsTheValue() async throws {
        let held = Gate()
        let reads = Reads(gates: [nil, held], answers: [.success([leak("old")])])
        let model = await search(reads)
        await model.submit("daft")
        let results = try #require(model.results)

        let pulling = Task { await model.refresh() }
        try await reads.calls.waitForCalls(2)
        let loading = Task { await results.unreleased.load() }
        try await eventually {
            results.unreleasedView(isPreview: false) == .loading("Looking for unreleased songs…")
        }
        loading.cancel()
        await ended(loading)

        #expect(shown(results) == ["old"])
        await held.open()
        await ended(pulling)
    }

    @Test("a second read while a look again runs waits, so an older answer never lands last")
    func overlappingReadsEndOnTheNewest() async throws {
        let first = Gate()
        let second = Gate()
        let reads = Reads(
            gates: [nil, first, second],
            answers: [.success([leak("loaded")]), .success([leak("old")]), .success([leak("new")])])
        let model = await search(reads)
        await model.submit("daft")
        let results = try #require(model.results)

        let older = Task { await model.refresh() }
        try await reads.calls.waitForCalls(2)
        let newer = started { await results.unreleased.load() }
        await second.open()
        await first.open()
        await older.finished()
        await newer.finished()

        #expect(shown(results) == ["new"])
        #expect(results.refreshFailure == nil)
    }

    @Test(
        "a read again while the first load runs waits for it, even when that load answers or fails last",
        arguments: [
            Result<[UnreleasedHit], RequestFailure>.success([leak("old")]), .failure(.timedOut),
        ])
    func readAgainDuringTheFirstLoad(first answer: Result<[UnreleasedHit], RequestFailure>)
        async throws
    {
        let first = Gate()
        let reads = Reads(gates: [first], answers: [answer, .success([leak("new")])])
        let model = await search(reads)

        let submitting = Task { await model.submit("daft") }
        try await reads.calls.waitForCalls(1)
        let results = try #require(model.results)
        let again = started { await results.unreleased.load() }
        await first.open()
        await submitting.finished()
        await again.finished()

        #expect(shown(results) == ["new"])
    }

    @Test("a page whose list is shown does not read it again when it loads again")
    func loadIfNeededKeepsTheValue() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        await rig.detail.set(related: .success(HitList(items: [Fixture.track("t2")])))
        let model = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: track)))
        await ended { await model.load() }
        model.stopPolling()
        await rig.detail.set(related: .success(HitList(items: [Fixture.track("t3")])))

        await ended { await model.load() }
        model.stopPolling()

        let related = await rig.detail.log.count(matching: {
            if case .related = $0 { return true }
            return false
        })
        #expect(related == 1)
        #expect(model.relatedView == .items([Fixture.track("t2")]))
    }
}
