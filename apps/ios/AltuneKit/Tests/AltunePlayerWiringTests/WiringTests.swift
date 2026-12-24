import AltuneAuthTesting
import AltunePlayback
import AltunePlaybackTesting
import AltunePlayerWiring
import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation
import Testing

@MainActor
private struct Rig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let engine = FakePlayerEngine()
    let time = ManualTime()
    let sink = RecordingPlayStartSink()

    func player() -> PlayerController {
        let wall = ManualWallClock(start: Self.start)
        let servers = PlaybackServers(
            urls: FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600)),
            queueState: FakeQueueStateServer(), recovery: FakeAudioRecoveryServer(),
            lyrics: FakeLyricsServer(), playStarts: sink)
        return PlaybackFeature(
            servers: servers, wallClock: wall, clock: time, timers: time,
            probes: PlayProbes(launchedAtMs: 0, isSessionRenewing: { false }),
            newSeed: { 1 }
        ).makePlayer(engine: engine)
    }

    func settle() async {
        for _ in 0..<200 { await Task.yield() }
    }
}

private func playTrack(
    _ id: String, signature: ResultSignature? = nil, searchID: SearchID? = nil
) -> PlayTrack {
    PlayTrack(trackID: TrackID(id), title: "Song \(id)") {
        $0.artist = "Artist"
        $0.durationSeconds = 200
        $0.resultSignature = signature
        $0.searchID = searchID
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct WiringTests {
    @Test("a search result that is in the library plays as a queue entry that keeps its signature")
    func searchPlaysLibraryTrack() async {
        let rig = Rig()
        let player = rig.player()
        let outcome = SearchPlayback(player: player).play(
            .library(tracks: [playTrack("a", signature: "sig-a"), playTrack("b")]))
        await rig.settle()

        #expect(outcome == PlayOutcome(started: true, notice: nil))
        #expect(player.snapshot.queue.map(\.key) == ["a", "b"])
        #expect(player.snapshot.current?.resultSignature == "sig-a")
        #expect(rig.engine.loads.first?.url.absoluteString == "https://audio.altune.test/a.m4a")
    }

    @Test("a preview plays from its own url with no track id")
    func searchPlaysPreview() throws {
        let rig = Rig()
        let player = rig.player()
        let url = try #require(URL(string: "https://previews.altune.test/p.mp3"))
        _ = SearchPlayback(player: player).play(.preview(url: url, title: "Clip"))

        #expect(player.snapshot.current?.trackID == nil)
        #expect(player.snapshot.current?.previewURL == url)
    }

    @Test("an empty list starts nothing")
    func emptyList() {
        let player = Rig().player()
        let outcome = SearchPlayback(player: player).play(.library(tracks: []))
        #expect(!outcome.started)
        #expect(player.snapshot.current == nil)
    }

    @Test("a play start reaches the recorder as a play_start event with the numbers whole")
    func playStartEvent() async {
        let heard = EventBox()
        let sink = TelemetryPlayStartSink(recorder: TelemetryRecorder { heard.add($0) })
        await sink.record([
            "start_ms": .number(420), "local": .flag(false), "route": .text("unknown"),
        ])
        #expect(heard.events.map(\.type) == [.playStart])
        let want: Payload = [
            "start_ms": .int(420), "local": .bool(false), "route": .string("unknown"),
        ]
        #expect(heard.events.first?.payload == want)
    }

    @Test("listening past the threshold sends a play event with the track and its signature")
    func listenPlay() async {
        let rig = Rig()
        let player = rig.player()
        let heard = EventBox()
        PlayerTelemetry.bindListenSignals(
            player: player, recorder: TelemetryRecorder { heard.add($0) })

        _ = SearchPlayback(player: player).play(.library(tracks: [playTrack("a", signature: "s")]))
        await rig.settle()
        rig.engine.emit(.duration(200_000))
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 1_000))
        rig.engine.emit(.time(positionMs: 31_000))

        #expect(heard.events.map(\.type) == [.play])
        let payload = heard.events.first?.payload
        #expect(payload?["track_id"] == .string("a"))
        #expect(payload?["source_kind"] == .string("library"))
        #expect(payload?["result_signature"] == .string("s"))
    }

    @Test("a play started from a search names that search in its listen event")
    func listenPlayCarriesSearchID() async {
        let rig = Rig()
        let player = rig.player()
        let heard = EventBox()
        PlayerTelemetry.bindListenSignals(
            player: player, recorder: TelemetryRecorder { heard.add($0) })

        _ = SearchPlayback(player: player).play(
            .library(tracks: [playTrack("a", searchID: "search-9")]))
        await rig.settle()
        rig.engine.emit(.duration(200_000))
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 1_000))
        rig.engine.emit(.time(positionMs: 31_000))

        #expect(heard.events.map(\.type) == [.play])
        #expect(heard.events.first?.searchID == "search-9")
    }

    @Test("moving to the next track early sends a skip for the one left, with its dwell")
    func listenSkip() async {
        let rig = Rig()
        let player = rig.player()
        let heard = EventBox()
        PlayerTelemetry.bindListenSignals(
            player: player, recorder: TelemetryRecorder { heard.add($0) })

        _ = SearchPlayback(player: player).play(
            .library(tracks: [playTrack("a"), playTrack("b")]))
        await rig.settle()
        rig.engine.emit(.duration(200_000))
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 1_000))
        rig.engine.emit(.time(positionMs: 10_000))
        player.skipNext()
        await rig.settle()

        #expect(heard.events.map(\.type) == [.skip])
        #expect(heard.events.first?.payload?["track_id"] == .string("a"))
        #expect(heard.events.first?.payload?["dwell_ms"] == .number(10_000))
    }

    @Test("a playback failure is reported once, and again only for a new one")
    func failures() async {
        let rig = Rig()
        let player = rig.player()
        let reported = ReportBox()
        PlayerTelemetry.bindFailures(player: player) { reported.add($0) }

        _ = SearchPlayback(player: player).play(.library(tracks: [playTrack("a")]))
        await rig.settle()
        rig.engine.emit(.failed(.decode))
        rig.engine.emit(.time(positionMs: 5))

        #expect(reported.facts.map(\.message) == ["This song can't be played."])
    }
}

@Suite(.timeLimit(.minutes(1)))
struct SessionEffectsTests {
    @Test("signing in tells telemetry who it is and brings the saved queue back")
    func signIn() {
        #expect(
            SessionEffects.effects(from: .unknown, to: .signedIn(userID: "u1")) == [
                .setOwner("u1"), .startPlayer,
            ])
        #expect(
            SessionEffects.effects(from: .signedOut, to: .signedIn(userID: "u1")) == [
                .setOwner("u1"), .startPlayer,
            ])
    }

    @Test("signing out clears telemetry, then it has no owner, and the queue is forgotten")
    func signOut() {
        #expect(
            SessionEffects.effects(from: .signedIn(userID: "u1"), to: .signedOut) == [
                .signOutTelemetry, .setOwner(nil), .resetPlayer,
            ])
    }

    @Test("another person signing in leaves the first one's data behind")
    func switchUser() {
        #expect(
            SessionEffects.effects(from: .signedIn(userID: "u1"), to: .signedIn(userID: "u2")) == [
                .signOutTelemetry, .setOwner(nil), .resetPlayer, .setOwner("u2"), .startPlayer,
            ])
    }

    @Test("nothing happens when nothing changed, or while the session is being read")
    func quiet() {
        #expect(
            SessionEffects.effects(from: .signedIn(userID: "u1"), to: .signedIn(userID: "u1"))
                .isEmpty)
        #expect(SessionEffects.effects(from: .signedOut, to: .signedOut).isEmpty)
        #expect(SessionEffects.effects(from: .signedOut, to: .unknown).isEmpty)
        #expect(SessionEffects.effects(from: .signedIn(userID: "u1"), to: .unknown).isEmpty)
    }
}

private final class EventBox: @unchecked Sendable {
    private let lock = NSLock()
    private var held: [ClientEvent] = []

    var events: [ClientEvent] { lock.withLock { held } }

    func add(_ event: ClientEvent) {
        lock.withLock { held.append(event) }
    }
}

private final class ReportBox: @unchecked Sendable {
    private let lock = NSLock()
    private var held: [ErrorFacts] = []

    var facts: [ErrorFacts] { lock.withLock { held } }

    func add(_ facts: ErrorFacts) {
        lock.withLock { held.append(facts) }
    }
}
