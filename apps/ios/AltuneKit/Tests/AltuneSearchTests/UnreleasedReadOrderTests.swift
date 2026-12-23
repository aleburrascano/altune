import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(
    "An artist's unreleased list shows the answer to the newest read", .timeLimit(.minutes(1)))
struct UnreleasedReadOrderTests {
    let rig = Rig()

    private func unreleasedCalls() async -> Int {
        await rig.detail.log.count(matching: { $0.isArtistUnreleased })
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
                UnreleasedList(items: [Fixture.leak("a")])),
            .failure(.timedOut),
        ])
    func newestReadWins(older: Result<UnreleasedList, RequestFailure>) async throws {
        let model = try await model(first: UnreleasedList(items: []))
        let newest = UnreleasedList(items: [Fixture.leak("a"), Fixture.leak("b")])
        let answers = Answers([older, .success(UnreleasedList(items: [])), .success(newest)])
        await rig.detail.onUnreleasedAsked { _ in answers.next() }
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let loading = Task { await model.load() }
        try await rig.detail.log.waitForCalls(1, matching: { $0.isArtistUnreleased })
        await rig.detail.holdUnreleased(matching: "no hold", behind: Gate())
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(2, matching: { $0.isArtistUnreleased })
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
        let plain = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Artist r1"
            $0.audioLinks = [Fixture.source("leak")]
        }
        let owned = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Artist r1"
            $0.audioLinks = [Fixture.source("leak")]
            $0.ownership = Fixture.owned(.pending)
        }
        let model = try await model(first: UnreleasedList(items: [plain], outcome: .pending))
        await model.load()
        for poll in 1...17 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            try await rig.detail.log.waitForCalls(1 + poll, matching: { $0.isArtistUnreleased })
        }
        try await rig.clock.waitForSleepers(1)
        let answers = Answers<Result<UnreleasedList, RequestFailure>>([
            .success(UnreleasedList(items: [owned])), .failure(.timedOut),
        ])
        await rig.detail.onUnreleasedAsked { _ in answers.next() }
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let row = try #require(model.view.rows.first)
        let saving = Task { await model.rows.save(row.saveHit) }
        try await rig.detail.log.waitForCalls(19, matching: { $0.isArtistUnreleased })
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
        let model = try await model(first: UnreleasedList(items: [Fixture.leak("a")]))
        await rig.detail.set(unreleased: .failure(.offline))
        await ended { await model.load() }
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [Fixture.leak("a")])))
        await ended { await model.retry() }
        let target = try #require(model.view.rows.first?.saveHit)

        await ended { await model.rows.save(target) }

        #expect(model.view.rows.map(\.error) == [nil])
        model.stop()
    }
}
