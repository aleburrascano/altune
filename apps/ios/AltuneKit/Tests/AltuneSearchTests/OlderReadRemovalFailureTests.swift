import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private func isFavoriteAdd(_ call: FakeFavoritesServer.Call) -> Bool {
    if case .add = call { return true }
    return false
}

@MainActor
@Suite("A removal failure stays until a read that answers for its entry", .timeLimit(.minutes(1)))
struct OlderReadRemovalFailureTests {
    let rig = Rig()

    private static let first = FakeFavoritesServer.entry(
        FavoriteRef(
            kind: .other, title: "A", subtitle: nil, imageURL: nil, source: nil, section: .track))

    @Test("a read asked before a refused removal keeps its failure while the entry is listed")
    func olderReadKeepsFailure() async throws {
        await rig.favorites.holding([Self.first])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await ended { await model.load() }
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)
        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        let adding = Task { await rows.toggleFavorite(Fixture.track("t2")) }
        try await rig.favorites.log.waitForCalls(1, matching: isFavoriteAdd)
        try await eventually { model.waitingReads == 1 }
        adding.cancel()
        await ended(adding)
        let added = try #require(
            model.state.value?.groups.flatMap(\.entries).first { $0.title == "Song t2" })
        await rig.favorites.failChanges(with: .refused(.server))
        await model.remove(added)
        let shown = try #require(model.removeFailure)
        await rig.favorites.failChanges(with: nil)

        await gate.open()
        await ended(pulling)

        #expect(
            model.state.value?.groups.flatMap(\.entries).map(\.title).contains("Song t2") == true)
        #expect(model.removeFailure == shown)
    }

    @Test("a refused removal stays after a heart add of another favourite")
    func otherAddKeepsFailure() async {
        await rig.favorites.holding([Self.first])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await model.load()
        await rig.favorites.failChanges(with: .refused(.server))
        await model.remove(Self.first)
        let shown = model.removeFailure
        await rig.favorites.failChanges(with: nil)

        await rows.toggleFavorite(Fixture.track("t2"))

        #expect(shown != nil)
        #expect(model.removeFailure == shown)
    }
}
