import AltuneShared

public struct PlaybackServers: Sendable {
    public let urls: any AudioURLServer
    public let queueState: any QueueStateServer
    public let recovery: any AudioRecoveryServer
    public let lyrics: any LyricsServer
    public let playStarts: any PlayStartSink

    public init(
        urls: any AudioURLServer,
        queueState: any QueueStateServer,
        recovery: any AudioRecoveryServer,
        lyrics: any LyricsServer,
        playStarts: any PlayStartSink
    ) {
        self.urls = urls
        self.queueState = queueState
        self.recovery = recovery
        self.lyrics = lyrics
        self.playStarts = playStarts
    }
}

/// The one place the screens get the player and the lyrics model from.
public struct PlaybackFeature: Sendable {
    let servers: PlaybackServers
    let wallClock: any WallClock
    let clock: any MonotonicClock
    let timers: any Timers
    let probes: PlayProbes
    let newSeed: @Sendable () -> UInt32
    let localAudio: (any LocalAudioSource)?

    public init(
        servers: PlaybackServers,
        wallClock: any WallClock,
        clock: any MonotonicClock,
        timers: any Timers,
        probes: PlayProbes,
        newSeed: @escaping @Sendable () -> UInt32,
        localAudio: (any LocalAudioSource)? = nil
    ) {
        self.localAudio = localAudio
        self.servers = servers
        self.wallClock = wallClock
        self.clock = clock
        self.timers = timers
        self.probes = probes
        self.newSeed = newSeed
    }

    @MainActor
    public func makePlayer(engine: any PlayerEngine) -> PlayerController {
        PlayerController(feature: self, engine: engine)
    }

    @MainActor
    public func makeLyricsModel() -> LyricsModel {
        LyricsModel(server: servers.lyrics, clock: wallClock)
    }
}
