import AltuneTelemetry
import Foundation
import Testing

/// The listen state machine, read from the files the web tests run.
@Suite(.timeLimit(.minutes(1)))
struct ListenSignalsTests {
    private struct Seen: Equatable {
        let step: Int
        let type: String
        let track: String
        let dwellMs: Int?
    }

    private func phase(_ text: String?) throws -> ListenPhase {
        switch text {
        case "idle": return .idle
        case "loading": return .loading
        case "playing": return .playing
        case "paused": return .paused
        case "ended": return .ended
        case "failed": return .failed
        default: throw CaseFailure(description: "unknown phase \(text ?? "nil")")
        }
    }

    private func snapshot(_ step: JSONValue) throws -> ListenSnapshot {
        ListenSnapshot(
            track: step["track"].text.map { ListenTrack(key: $0) },
            phase: try phase(step["phase"].text), positionMs: step["positionMs"].whole,
            durationMs: step["durationMs"].whole)
    }

    private func seen(_ steps: [JSONValue]) throws -> [Seen] {
        var state = ListenState.idle
        var found: [Seen] = []
        for (index, step) in steps.enumerated() {
            let next = ListenSignals.next(state, try snapshot(step))
            state = next.state
            for signal in next.signals {
                found.append(
                    Seen(
                        step: index, type: signal.type.rawValue, track: signal.track.key,
                        dwellMs: signal.dwellMs))
            }
        }
        return found
    }

    private func playing(_ positionMs: Int, _ durationMs: Int) -> JSONValue {
        .object([
            "track": .string("a"), "phase": .string("playing"), "positionMs": .int(positionMs),
            "durationMs": .int(durationMs),
        ])
    }

    @Test("a track counts after 30 seconds, or half of a short one")
    func threshold() throws {
        let rows = try SharedCases.cases("listen-signals.json", "threshold")
        #expect(!rows.isEmpty)
        for row in rows {
            let duration = row["durationMs"].whole
            let threshold = row["expectMs"].whole
            let before = try seen([playing(0, duration), playing(threshold - 1, duration)])
            let reached = try seen([playing(0, duration), playing(threshold, duration)])
            #expect(before.isEmpty, Comment(rawValue: row.name))
            #expect(reached.map(\.type) == ["play"], Comment(rawValue: row.name))
        }
    }

    @Test("play, skip and completed come from what the player reports")
    func sequences() throws {
        let rows = try SharedCases.cases("listen-signals.json", "sequences")
        #expect(!rows.isEmpty)
        for row in rows {
            let expected = row["expect"].items.map {
                Seen(
                    step: $0["at"].whole, type: $0["type"].text ?? "",
                    track: $0["track"].text ?? "",
                    dwellMs: $0["dwellMs"].number.map { Int($0) })
            }
            #expect(try seen(row["steps"].items) == expected, Comment(rawValue: row.name))
        }
    }

    @Test("a track with no player length falls back to the length the queue knows")
    func queueLengthFallback() {
        let track = ListenTrack(key: "a", durationSeconds: 40)
        var state = ListenState.idle
        var types: [ListenSignalType] = []
        for position in [0, 19_999, 20_000] {
            let step = ListenSignals.next(
                state,
                ListenSnapshot(track: track, phase: .playing, positionMs: position, durationMs: 0))
            state = step.state
            types += step.signals.map(\.type)
        }
        #expect(types == [.play])
    }
}
