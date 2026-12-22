import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Observation
import Testing

@MainActor
@Observable
private final class Done {
    var isSet = false
}

private func isUnreleased(_ call: FakeDetailServer.Call) -> Bool {
    if case .artistUnreleased = call { return true }
    return false
}

@MainActor
@Suite(
    "An action is busy while its write and read run, and a second press sends nothing",
    .timeLimit(.minutes(1)))
struct BusyActionTests {
    let rig = Rig()

    @Test("a Clear waiting behind a read is busy, and a second Clear sends nothing")
    func clearIsBusyWhileWaiting() async throws {
        await rig.search.onHistory { [HistoryEntry(query: "daft")] }
        let model = rig.searchModel()
        await model.refresh()
        let gate = Gate()
        await rig.search.onHistory {
            await gate.pass()
            return [HistoryEntry(query: "daft")]
        }

        let reading = Task { await model.recent.load() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })
        let first = Task { await model.recent.clear() }
        try await eventually { model.recent.waitingReads == 1 }
        let busy = model.recent.isClearing
        let second = Task { await model.recent.clear() }
        try await eventually { model.recent.waitingReads == 2 || model.recent.isClearing }
        await rig.search.onHistory { [] }
        await gate.open()
        await reading.finished()
        await first.finished()
        await second.finished()

        #expect(busy)
        #expect(await rig.search.log.count(matching: { $0 == .clearHistory }) == 1)
    }

    @Test("Check again while a background read runs shows loading and reads for the person")
    func checkAgainWaitsForTheBackgroundRead() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await rig.detail.set(
            unreleased: .success(
                UnreleasedList(
                    items: [UnreleasedHit(identityKey: IdentityKey("a"), title: "Leak a")],
                    isPending: true)))
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let background = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(2, matching: isUnreleased)
        let done = Done()
        let checking = Task {
            await model.checkAgain()
            done.isSet = true
        }
        try await eventually { model.view.isLoading || done.isSet }
        let loading = model.view.isLoading
        await rig.detail.holdUnreleased(matching: "no hold", behind: Gate())
        await gate.open()
        await background.finished()
        await checking.finished()
        model.stop()

        #expect(loading)
        #expect(await rig.detail.log.count(matching: isUnreleased) == 3)
    }
}
