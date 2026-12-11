import Foundation

public enum TransportState: Equatable, Sendable {
    case playing
    case buffering
    case paused
    case ended
    case ready
}

public enum EngineFailure: Equatable, Sendable {
    case network
    case decode
    case unsupported
    case unknown
}

public enum InterruptionEvent: Equatable, Sendable {
    case began
    case ended(shouldResume: Bool)
}

public enum RouteChange: Equatable, Sendable {
    case outputRemoved
    case other
}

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

@MainActor
public protocol PlayerEngine: AnyObject {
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
