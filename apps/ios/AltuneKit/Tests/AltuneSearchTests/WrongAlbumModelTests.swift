import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(
    "A person reports a wrong album once, and can send it again when it fails",
    .timeLimit(.minutes(1)))
struct WrongAlbumModelTests {
    let rig = Rig()

    private func page() async throws -> (TrackDetailModel, Hit) {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let model = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await model.load()
        return (model, hit)
    }

    private func reports() async -> [WrongAlbumReport] {
        await rig.detail.log.calls.compactMap {
            if case .wrongAlbum(let report) = $0 { return report }
            return nil
        }
    }

    @Test("the report is offered only for a track with an album, and says what it will do")
    func offered() async throws {
        let (model, hit) = try await page()
        let single = Hit(kind: .track, title: "Single") { $0.sources = [Fixture.source("s1")] }

        #expect(hit.offersWrongAlbumReport)
        #expect(!single.offersWrongAlbumReport)
        #expect(model.wrongAlbum.state.actionText == "Wrong album?")
        #expect(model.wrongAlbum.state.canReport)
    }

    @Test("the report is one event with the page's id, sent once, and not while it is sending")
    func sendsOnce() async throws {
        let (model, hit) = try await page()
        let gate = Gate()
        await rig.detail.holdWrongAlbum(behind: gate)

        let sending = Task { await model.wrongAlbum.report(hit) }
        try await rig.detail.log.waitForCalls(1, matching: { $0.isWrongAlbum })
        try #require(model.wrongAlbum.state.isSending)
        try #require(!model.wrongAlbum.state.canReport)
        await ended { await model.wrongAlbum.report(hit) }
        await gate.open()
        await sending.finished()
        await model.wrongAlbum.report(hit)

        #expect(model.wrongAlbum.state.actionText == "Thanks, noted")
        #expect(!model.wrongAlbum.state.canReport)
        #expect(model.wrongAlbum.failure == nil)
        #expect(
            await reports() == [
                WrongAlbumReport(eventID: Rig.eventID, occurredAt: Rig.start, hit: hit)
            ])
    }

    @Test("a report that fails says why, can be sent again, and keeps its id")
    func retries() async throws {
        let (model, hit) = try await page()
        await rig.detail.set(wrongAlbum: .failure(.offline))

        await model.wrongAlbum.report(hit)

        try #require(model.wrongAlbum.state.canReport)
        try #require(model.wrongAlbum.state.actionText == "Wrong album?")
        try #require(
            model.wrongAlbum.failure == "Couldn't send that. You seem to be offline. Try again.")

        await rig.detail.set(wrongAlbum: .success(()))
        await model.wrongAlbum.report(hit)

        #expect(!model.wrongAlbum.state.canReport)
        #expect(model.wrongAlbum.state.actionText == "Thanks, noted")
        #expect(model.wrongAlbum.failure == nil)
        let report = WrongAlbumReport(eventID: Rig.eventID, occurredAt: Rig.start, hit: hit)
        #expect(await reports() == [report, report])
    }

    @Test("a report the person left shows no error")
    func cancelled() async throws {
        let (model, hit) = try await page()
        await rig.detail.set(wrongAlbum: .failure(.cancelled))

        await model.wrongAlbum.report(hit)

        #expect(model.wrongAlbum.state.canReport)
        #expect(model.wrongAlbum.state.actionText == "Wrong album?")
        #expect(model.wrongAlbum.failure == nil)
    }
}
