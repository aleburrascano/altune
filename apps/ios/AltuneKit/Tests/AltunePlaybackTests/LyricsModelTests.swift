import AltuneAuthTesting
import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct LyricsModelTests {
    nonisolated private static let words = Lyrics(
        plain: "la",
        syncedLines: [SyncedLine(line: "la", milliseconds: 1_000)],
        writers: [], copyright: "")

    private func rig(
        _ clock: ManualWallClock = ManualWallClock(start: Rig.start)
    ) async -> (LyricsModel, FakeLyricsServer) {
        let server = FakeLyricsServer()
        await server.onLyrics { _ in .success(Self.words) }
        return (LyricsModel(server: server, clock: clock), server)
    }

    @Test("showing a track loads its lyrics by title and artist, and finds the line being sung")
    func loads() async throws {
        let (model, server) = await rig()
        #expect(model.state == nil)
        model.show(for: Rig.track("a"))
        #expect(model.view == .loading)
        await eventually { model.state?.value != nil }

        #expect(await server.log.calls == [LyricsRequest(title: "Song a", artist: "Artist")])
        #expect(model.activeLine(positionMs: 1_500) == 0)
        #expect(model.activeLine(positionMs: 500) == -1)
        #expect(model.activeLine(positionMs: nil) == -1)
    }

    @Test("the same track again is not asked for twice, and nothing playing clears the lyrics")
    func sameTrack() async throws {
        let (model, server) = await rig()
        model.show(for: Rig.track("a"))
        await eventually { model.state?.value != nil }
        model.show(for: Rig.track("a"))
        #expect(await server.log.calls.count == 1)

        model.show(for: nil)
        #expect(model.state == nil)
    }

    @Test("lyrics held for a day answer from memory, and are asked for again after it")
    func cache() async throws {
        let clock = ManualWallClock(start: Rig.start)
        let (model, server) = await rig(clock)
        model.show(for: Rig.track("a"))
        await eventually { model.state?.value != nil }
        model.show(for: Rig.track("b"))
        await eventually { model.state?.value != nil }
        #expect(await server.log.calls.count == 2)

        model.show(for: Rig.track("a"))
        #expect(model.state?.value == Self.words)
        #expect(await server.log.calls.count == 2)

        clock.advance(by: 24 * 60 * 60 + 1)
        model.show(for: Rig.track("b"))
        try await server.log.waitForCalls(3)
    }

    @Test("a failure says so, is not remembered, and retry asks again")
    func failure() async throws {
        let (model, server) = await rig()
        await server.onLyrics { _ in .failure(.offline) }
        model.show(for: Rig.track("a"))
        await eventually { model.view == .error }

        await server.onLyrics { _ in .success(Self.words) }
        model.retry()
        await eventually { model.state?.value != nil }
        #expect(await server.log.calls.count == 2)
    }

    @Test("an answer for a track the person has left is not shown")
    func staleAnswer() async throws {
        let (model, server) = await rig()
        let gate = Gate()
        await server.onLyrics { request in
            if request.title == "Song a" { await gate.pass() }
            return .success(Self.words)
        }
        model.show(for: Rig.track("a"))
        try await server.log.waitForCalls(1)
        model.show(for: nil)
        await gate.open()
        for _ in 0..<50 { await Task.yield() }
        #expect(model.state == nil)
    }
}
