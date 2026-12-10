import AltunePlayback
import Foundation

public struct PlayerEngineContractViolation: Error, CustomStringConvertible {
    public let description: String
}

/// What every `PlayerEngine` must do the moment it is asked, with no media played. It runs
/// against `FakePlayerEngine` here, and against the AVPlayer adapter on the simulator, so the
/// fake cannot drift from the real engine.
@MainActor
public enum PlayerEngineContract {
    private static let source = EngineSource(
        url: URL(string: "https://audio.altune.test/a.m4a") ?? URL(fileURLWithPath: "/"),
        startMs: 5_000, autoplay: false)

    public static func verify(makeEngine: @MainActor () -> any PlayerEngine) throws {
        try expectNoSourceAtStart(makeEngine())
        try expectLoadStartsAtItsPosition(makeEngine())
        try expectSeekMovesThePosition(makeEngine())
        try expectLoadReplacesTheSource(makeEngine())
        try expectReleaseDropsTheSourceAndSaysNothing(makeEngine())
    }

    private static func expectNoSourceAtStart(_ engine: any PlayerEngine) throws {
        try require(!engine.hasSource, "a new engine has no source")
    }

    private static func expectLoadStartsAtItsPosition(_ engine: any PlayerEngine) throws {
        engine.load(source)
        try require(engine.hasSource, "a loaded engine has a source")
        try require(engine.positionMs == source.startMs, "a load starts at its startMs")
    }

    private static func expectSeekMovesThePosition(_ engine: any PlayerEngine) throws {
        engine.load(source)
        engine.seek(toMs: 1_200)
        try require(engine.positionMs == 1_200, "a seek moves the position at once")
    }

    private static func expectLoadReplacesTheSource(_ engine: any PlayerEngine) throws {
        engine.load(source)
        engine.load(
            EngineSource(url: source.url, startMs: 700, autoplay: false))
        try require(engine.hasSource, "a second load keeps one source")
        try require(engine.positionMs == 700, "a second load starts over at its own startMs")
    }

    private static func expectReleaseDropsTheSourceAndSaysNothing(
        _ engine: any PlayerEngine
    ) throws {
        var heard: [EngineEvent] = []
        engine.setListener { heard.append($0) }
        engine.load(source)
        heard.removeAll()
        engine.release()
        try require(!engine.hasSource, "a released engine has no source")
        try require(heard.isEmpty, "a release reports nothing")
    }

    private static func require(_ condition: Bool, _ message: String) throws {
        guard condition else { throw PlayerEngineContractViolation(description: message) }
    }
}
