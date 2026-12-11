import AltuneAuthTesting
import AltuneOffline
import AltuneOfflineTesting
import AltunePlayback
import AltunePlaybackTesting
import Foundation
import Testing

/// The player on the offline service as its `LocalAudioSource`, with fakes for the rest.
@MainActor
private struct PlayerRig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let offline = Rig()
    let engine = FakePlayerEngine()
    let urls = FakeAudioURLServer(expiresAt: PlayerRig.start.addingTimeInterval(3_600))
    let recovery = FakeAudioRecoveryServer()
    let time = ManualTime()
    let wall = ManualWallClock(start: PlayerRig.start)

    func player(localAudio: (any LocalAudioSource)?) -> PlayerController {
        let servers = PlaybackServers(
            urls: urls, queueState: FakeQueueStateServer(), recovery: recovery,
            lyrics: FakeLyricsServer(), playStarts: RecordingPlayStartSink())
        let feature = PlaybackFeature(
            servers: servers, wallClock: wall, clock: time, timers: time,
            probes: PlayProbes(launchedAtMs: 0, isSessionRenewing: { false }),
            newSeed: { 1 }, localAudio: localAudio)
        return feature.makePlayer(engine: engine)
    }

    func pinned(_ id: String) async throws {
        _ = await offline.signedIn()
        offline.service.pin(id)
        try await offline.settle()
    }

    func play(_ player: PlayerController, _ id: String) async {
        player.playTracks([.library(id: id, title: id, artist: nil)], startIndex: 0)
        await untilLoaded(engine.loads.count + 1)
    }

    func untilLoaded(_ count: Int) async {
        for _ in 0..<5_000 where engine.loads.count < count {
            await Task.yield()
        }
        #expect(engine.loads.count >= count, "the engine never got the track")
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct PlayerIntegrationTests {
    @Test("a pinned track plays from its file without asking the server for a url")
    func playsFromDisk() async throws {
        let rig = PlayerRig()
        try await rig.pinned("t1")
        let player = rig.player(localAudio: rig.offline.service)
        await rig.play(player, "t1")

        let file = try #require(rig.offline.service.localURL(for: "t1"))
        #expect(rig.engine.loads.map(\.url) == [file])
        #expect(await rig.urls.log.calls.isEmpty)
    }

    @Test("a track that is not pinned streams as before")
    func streamsWhenNotPinned() async throws {
        let rig = PlayerRig()
        try await rig.pinned("t1")
        let player = rig.player(localAudio: rig.offline.service)
        await rig.play(player, "t2")
        #expect(
            rig.engine.loads.map(\.url) == [
                FakeAudioURLServer.url(for: "t2", expiresAt: PlayerRig.start).url
            ])
        #expect(await rig.urls.log.calls == [["t2"]])
    }

    @Test("a pin does not play for someone who is signed out")
    func signedOutStreams() async throws {
        let rig = PlayerRig()
        try await rig.pinned("t1")
        await rig.offline.service.signOut()
        let player = rig.player(localAudio: rig.offline.service)
        await rig.play(player, "t1")
        #expect(rig.engine.loads.first?.url.scheme == "https")
    }

    @Test("a file the engine cannot play is dropped and the track streams from the same spot")
    func badFileFallsBack() async throws {
        let rig = PlayerRig()
        try await rig.pinned("t1")
        let player = rig.player(localAudio: rig.offline.service)
        await rig.play(player, "t1")
        rig.engine.emit(.state(.playing))
        rig.engine.positionMs = 12_000

        rig.engine.emit(.failed(.unknown))
        await rig.untilLoaded(2)
        #expect(rig.engine.loads[1].url.scheme == "https")
        #expect(rig.engine.loads[1].startMs == 12_000)
        #expect(rig.offline.entry("t1")?.status == .failed)
        #expect(rig.offline.audioFiles.isEmpty)
        // The server's audio is fine: it is not asked to repair anything.
        #expect(await rig.recovery.log.calls.isEmpty)
    }

    @Test("a player with no local source streams, as before")
    func noLocalSource() async throws {
        let rig = PlayerRig()
        try await rig.pinned("t1")
        let player = rig.player(localAudio: nil)
        await rig.play(player, "t1")
        #expect(rig.engine.loads.first?.url.scheme == "https")
    }
}
