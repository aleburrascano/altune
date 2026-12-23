import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

private final class Answers: @unchecked Sendable {
    private let lock = NSLock()
    private var answers: [Result<UnreleasedList, RequestFailure>]

    init(_ answers: [Result<UnreleasedList, RequestFailure>]) {
        self.answers = answers
    }

    func next() -> Result<UnreleasedList, RequestFailure> {
        lock.withLock { answers.count > 1 ? answers.removeFirst() : answers[0] }
    }
}

private func leak(_ id: String) -> UnreleasedHit {
    UnreleasedHit(identityKey: IdentityKey(id), title: "Leak \(id)")
}

@MainActor
@Suite(
    "An artist's unreleased list shows the answer to the newest read", .timeLimit(.minutes(1)))
struct UnreleasedReadOrderTests {
    let rig = Rig()

    private func unreleasedCalls() async -> Int {
        await rig.detail.log.count(matching: {
            if case .artistUnreleased = $0 { return true }
            return false
        })
    }

    private func model(first: UnreleasedList) async throws -> UnreleasedListModel {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await rig.detail.set(unreleased: .success(first))
        return model
    }

    @Test(
        "an older read of the same text that answers or fails last does not replace the newest",
        arguments: [
            Result<UnreleasedList, RequestFailure>.success(
                UnreleasedList(items: [leak("a")], isPending: false)),
            .failure(.timedOut),
        ])
    func newestReadWins(older: Result<UnreleasedList, RequestFailure>) async throws {
        let model = try await model(first: UnreleasedList(items: [], isPending: false))
        let newest = UnreleasedList(items: [leak("a"), leak("b")], isPending: false)
        let answers = Answers([older, .success(UnreleasedList(items: [])), .success(newest)])
        await rig.detail.onUnreleasedAsked { _ in answers.next() }
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let loading = Task { await model.load() }
        try await rig.detail.log.waitForCalls(1, matching: isUnreleased)
        await rig.detail.holdUnreleased(matching: "no hold", behind: Gate())
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(2, matching: isUnreleased)
        model.edit("")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()
        await gate.open()
        await loading.finished()
        await ended { await model.readsEnded() }
        model.stop()

        #expect(await unreleasedCalls() == 3)
        #expect(model.view.rows.map(\.id) == ["a", "b"])
        #expect(model.view.rows.map(\.error) == [nil, nil])
        #expect(model.view.failure == nil)
    }

    @Test(
        "the last pending poll waits for a save's read again, so the saved song shows even if it fails"
    )
    func pollWaitsForTheSavesRead() async throws {
        let plain = UnreleasedHit(
            identityKey: "leak", title: "Leak", artistName: "Artist r1",
            audioLinks: [Fixture.source("leak")])
        let owned = UnreleasedHit(
            identityKey: "leak", title: "Leak", artistName: "Artist r1",
            audioLinks: [Fixture.source("leak")], ownership: Fixture.owned(.pending))
        let model = try await model(first: UnreleasedList(items: [plain], isPending: true))
        await model.load()
        for poll in 1...17 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            try await rig.detail.log.waitForCalls(1 + poll, matching: isUnreleased)
        }
        try await rig.clock.waitForSleepers(1)
        let answers = Answers([
            .success(UnreleasedList(items: [owned], isPending: false)), .failure(.timedOut),
        ])
        await rig.detail.onUnreleasedAsked { _ in answers.next() }
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let row = try #require(model.view.rows.first)
        let saving = Task { await model.actions.save(row.saveHit) }
        try await rig.detail.log.waitForCalls(19, matching: isUnreleased)
        await rig.detail.holdUnreleased(matching: "no hold", behind: Gate())
        rig.clock.advance(by: 10)
        try await eventually { model.view.isBudgetSpent }
        await gate.open()
        await saving.finished()
        await ended { await model.readsEnded() }
        model.stop()

        #expect(model.view.rows.map(\.id) == ["leak"])
        #expect(model.view.rows.map(\.card) == [.saving])
        #expect(model.view.rows.map(\.error) == [nil])
        #expect(model.view.failure == nil)
    }

    @Test("a read that works after one that failed leaves no failure for a save's read again")
    func workingReadClearsTheFailure() async throws {
        let model = try await model(first: UnreleasedList(items: [leak("a")], isPending: false))
        await rig.detail.set(unreleased: .failure(.offline))
        await ended { await model.load() }
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak("a")])))
        await ended { await model.retry() }
        let target = try #require(model.view.rows.first?.saveHit)

        await ended { await model.actions.save(target) }

        #expect(model.view.rows.map(\.error) == [nil])
        model.stop()
    }
}

@Sendable private func isUnreleased(_ call: FakeDetailServer.Call) -> Bool {
    if case .artistUnreleased = call { return true }
    return false
}
