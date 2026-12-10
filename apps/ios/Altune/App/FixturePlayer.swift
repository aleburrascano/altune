#if DEBUG
    import AltunePlayback
    import AltunePlaybackTesting
    import AltuneShared
    import Foundation

    /// A player on fake servers and a fake engine, for the screen captures and UI tests. With
    /// `ALTUNE_UI_PLAYER=playing` a three-track queue is playing, a minute into the first.
    enum FixturePlayer {
        static let variable = "ALTUNE_UI_PLAYER"
        static let playing = "playing"

        static let tracks: [QueueTrack] = [
            .library(
                id: "fx-1", title: "Midnight City", artist: "M83", durationSeconds: 243),
            .library(
                id: "fx-2", title: "Wait", artist: "M83", durationSeconds: 322),
            .library(
                id: "fx-3", title: "Outro", artist: "M83", durationSeconds: 247),
        ]

        static let lyrics = Lyrics(
            plain: "Waiting in a car\nWaiting for a ride in the dark",
            syncedLines: [
                SyncedLine(line: "Waiting in a car", milliseconds: 20_000),
                SyncedLine(line: "Waiting for a ride in the dark", milliseconds: 40_000),
                SyncedLine(line: "The night city grows", milliseconds: 58_000),
                SyncedLine(line: "Look at the horizon glow", milliseconds: 80_000),
                SyncedLine(line: "", milliseconds: 100_000),
                SyncedLine(line: "Waiting in a car", milliseconds: 120_000),
            ],
            writers: ["Anthony Gonzalez"], copyright: "Fixture lyrics")

        private static let positionMs = 62_000
        private static let durationMs = 243_000
        private static let settleNanoseconds: UInt64 = 300_000_000

        @MainActor
        static func make(environment: [String: String]) -> (PlayerController, LyricsModel) {
            let lyricsServer = FakeLyricsServer()
            let engine = FakePlayerEngine()
            let wall = SystemWallClock()
            let servers = PlaybackServers(
                urls: FakeAudioURLServer(expiresAt: .distantFuture),
                queueState: FakeQueueStateServer(),
                recovery: FakeAudioRecoveryServer(),
                lyrics: lyricsServer,
                playStarts: RecordingPlayStartSink())
            let feature = PlaybackFeature(
                servers: servers, wallClock: wall, clock: SystemMonotonicClock(),
                timers: SystemTimers(),
                probes: PlayProbes(launchedAtMs: 0, isSessionRenewing: { false }),
                newSeed: { 1 })
            let player = feature.makePlayer(engine: engine)
            Task { await lyricsServer.onLyrics { _ in .success(Self.lyrics) } }
            if environment[variable] == playing {
                player.playTracks(tracks, startIndex: 0)
                Task { @MainActor in
                    try? await Task.sleep(nanoseconds: settleNanoseconds)
                    engine.emit(.duration(durationMs))
                    engine.emit(.state(.ready))
                    engine.emit(.state(.playing))
                    engine.emit(.time(positionMs: positionMs))
                }
            }
            return (player, feature.makeLyricsModel())
        }
    }
#endif
