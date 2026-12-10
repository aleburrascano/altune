import AltunePlayback
import Foundation

/// A `PlayerEngine` that plays nothing. It records what it was asked, answers `positionMs` and
/// `hasSource` the way a real engine must (`PlayerEngineContract`), and says nothing by itself:
/// a test makes it speak with `emit`.
@MainActor
public final class FakePlayerEngine: PlayerEngine {
    public enum Call: Equatable, Sendable {
        case load(EngineSource)
        case play
        case pause
        case seek(Int)
        case setRate(Double)
        case setVolume(Double)
        case release
    }

    public private(set) var calls: [Call] = []
    public private(set) var hasSource = false
    public private(set) var rate = 1.0
    public private(set) var volume = 1.0
    public var positionMs = 0

    private var listener: (@MainActor (EngineEvent) -> Void)?

    public init() {}

    /// Every source loaded so far.
    public var loads: [EngineSource] {
        calls.compactMap {
            if case .load(let source) = $0 { return source }
            return nil
        }
    }

    public func count(of call: Call) -> Int {
        calls.filter { $0 == call }.count
    }

    /// What the engine tells the player.
    public func emit(_ event: EngineEvent) {
        listener?(event)
    }

    public func setListener(_ listener: @escaping @MainActor (EngineEvent) -> Void) {
        self.listener = listener
    }

    public func load(_ source: EngineSource) {
        calls.append(.load(source))
        hasSource = true
        positionMs = source.startMs
    }

    public func play() {
        calls.append(.play)
    }

    public func pause() {
        calls.append(.pause)
    }

    public func seek(toMs positionMs: Int) {
        calls.append(.seek(positionMs))
        self.positionMs = positionMs
    }

    public func setRate(_ rate: Double) {
        calls.append(.setRate(rate))
        self.rate = rate
    }

    public func setVolume(_ volume: Double) {
        calls.append(.setVolume(volume))
        self.volume = volume
    }

    public func release() {
        calls.append(.release)
        hasSource = false
    }
}
