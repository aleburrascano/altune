import Foundation

/// What the audio engine is doing, as the player cares about it.
public enum TransportState: Equatable, Sendable {
    /// Sound is coming out.
    case playing
    /// It wants to play but is waiting for data.
    case buffering
    case paused
    /// The track ran to its end.
    case ended
    /// The source loaded and can play; the first time per load.
    case ready
}

public enum EngineFailure: Equatable, Sendable {
    case network
    case decode
    case unsupported
    case unknown
}

/// Another app took the audio, or gave it back.
public enum InterruptionEvent: Equatable, Sendable {
    case began
    case ended(shouldResume: Bool)
}

public enum RouteChange: Equatable, Sendable {
    /// The output went away, such as headphones pulled out.
    case outputRemoved
    case other
}

/// Everything the engine tells the player, as plain values.
public enum EngineEvent: Equatable, Sendable {
    case state(TransportState)
    case time(positionMs: Int)
    case duration(Int)
    case failed(EngineFailure)
    case interruption(InterruptionEvent)
    case routeChange(RouteChange)
}

public struct EngineSource: Equatable, Sendable {
    public let url: URL
    public let startMs: Int
    public let autoplay: Bool

    public init(url: URL, startMs: Int, autoplay: Bool) {
        self.url = url
        self.startMs = startMs
        self.autoplay = autoplay
    }
}

/// The transport the player drives: one source at a time. It plays, it tells the player what
/// happened, and it decides nothing else. The AVPlayer adapter is the only real one, and
/// `PlayerEngineContract` (in `AltunePlaybackTesting`) is what it must pass.
///
/// All calls and every event are on the main actor. `load` replaces the source; with `autoplay`
/// it starts at once, and the engine reports `.playing` when sound starts. `release` drops the
/// source and reports nothing more until the next `load`.
@MainActor
public protocol PlayerEngine: AnyObject {
    /// The position now, for a retry that resumes where playback stopped.
    var positionMs: Int { get }
    var hasSource: Bool { get }

    func setListener(_ listener: @escaping @MainActor (EngineEvent) -> Void)
    func load(_ source: EngineSource)
    func play()
    func pause()
    func seek(toMs positionMs: Int)
    func setRate(_ rate: Double)
    func setVolume(_ volume: Double)
    func release()
}
