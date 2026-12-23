import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private let unshownSave =
    "Saved. Couldn't show it yet. The server had a problem. Pull down to refresh."

@Sendable private func isAlbumTracks(_ call: FakeDetailServer.Call) -> Bool {
    if case .albumTracks = call { return true }
    return false
}

@Sendable private func isLibrary(_ call: FakeDetailServer.Call) -> Bool {
    if case .library = call { return true }
    return false
}

@MainActor
@Suite("A saved hit on its own page waits for the page to read it again", .timeLimit(.minutes(1)))
struct DetailRowReadTests {
    let rig = Rig()

    @Test("a saved hit whose read failed stops saving once a later lookup on its page shows it")
    func lookupReadsTheSavedHit() async throws {
        let hit = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        await rig.detail.set(related: .success(HitList(items: [])))
        let model = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await ended { await model.load() }
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await ended { await model.rows.save(hit) }
        let savingBefore = model.rows.isSaving(hit)
        await rig.search.onSearch { _ in Fixture.page([saved]) }

        await ended { await model.refresh() }
        model.stopPolling()

        #expect(savingBefore)
        #expect(model.resolution.phase == .ready(saved))
        #expect(!model.rows.isSaving(hit))
    }

    @Test("two saves on an album page that wait for one read both say when that read fails")
    func sharedReadFailureShowsOnEachRow() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1"), Fixture.track("t2"), Fixture.track("t3")]
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await ended { await model.load() }
        model.stopPolling()
        let held = Gate()
        await rig.detail.holdAlbumTracks(behind: held)

        let first = Task { await model.rows.save(tracks[0]) }
        try await rig.detail.log.waitForCalls(2, matching: isAlbumTracks)
        await rig.detail.set(albumTracks: .failure(.refused(.server)))
        let second = Task { await model.rows.save(tracks[1]) }
        let third = Task { await model.rows.save(tracks[2]) }
        try await rig.detail.log.waitForCalls(4, matching: isLibrary)
        await held.open()
        await ended(first)
        await ended(second)
        await ended(third)
        model.stopPolling()

        #expect(model.rows.row(for: tracks[1], at: 1).error == unshownSave)
        #expect(model.rows.row(for: tracks[2], at: 2).error == unshownSave)
        #expect(await rig.detail.log.count(matching: isAlbumTracks) == 3)
    }
}
