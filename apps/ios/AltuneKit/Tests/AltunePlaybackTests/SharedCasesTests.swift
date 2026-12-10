import AltunePlayback
import AltuneTestCases
import Foundation
import Testing

private struct CaseFile<Case: Decodable>: Decodable {
    let cases: [Case]
}

private struct StateJSON: Codable, Equatable {
    let order: [String]
    let natural: [String]
    let current: Int
    let repeatMode: String
    let shuffled: Bool

    enum CodingKeys: String, CodingKey {
        case order, natural, current, shuffled
        case repeatMode = "repeat"
    }

    var state: QueueState {
        QueueState(
            order: order, natural: natural, current: current,
            repeatMode: RepeatMode(rawValue: repeatMode) ?? .off, shuffled: shuffled)
    }
}

private struct Args: Decodable {
    let keys: [String]?
    let start: Int?
    let seed: UInt32?
    let from: Int?
    let target: Int?
    let index: Int?
    let key: String?

    enum CodingKeys: String, CodingKey {
        case keys, start, seed, from, index, key
        case target = "to"
    }
}

private struct Expect: Decodable {
    let state: StateJSON
    let play: String?
    let hasPlay: Bool

    enum CodingKeys: String, CodingKey { case state, play }

    init(from decoder: any Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        state = try container.decode(StateJSON.self, forKey: .state)
        hasPlay = container.contains(.play)
        play = try container.decodeIfPresent(String.self, forKey: .play)
    }
}

private struct QueueCase: Decodable {
    let name: String
    let state: StateJSON
    let operation: String
    let args: Args
    let expect: Expect

    enum CodingKeys: String, CodingKey {
        case name, state, args, expect
        case operation = "op"
    }
}

private struct Outcome {
    let state: QueueState
    let step: QueueStep?
}

private struct UnknownOperation: Error {
    let operation: String
}

@Suite(.timeLimit(.minutes(1)))
struct SharedCasesTests {
    private typealias QueueFile = (path: String, file: CaseFile<QueueCase>)

    private static func queueFile(_ path: String) throws -> QueueFile {
        (path, try TestCases.decode(CaseFile<QueueCase>.self, at: path))
    }

    private static func queueFiles() throws -> [QueueFile] {
        [
            try queueFile("playback/insert.json"),
            try queueFile("playback/navigation.json"),
            try queueFile("playback/remove.json"),
            try queueFile("playback/reorder.json"),
            try queueFile("playback/shuffle.json"),
        ]
    }

    @Test("the playback directory holds the five queue files and the saved queue file")
    func files() throws {
        let queuePaths = try Self.queueFiles().map(\.path)
        #expect(
            try TestCases.jsonPaths(in: "playback")
                == (queuePaths + ["playback/saved-queue.json"]).sorted())
    }

    @Test("every shared queue case gives the same state, and the same track to play")
    func queueCases() throws {
        for (path, file) in try Self.queueFiles() {
            #expect(!file.cases.isEmpty, "\(path)")
            for test in file.cases {
                let outcome = try run(test)
                #expect(outcome.state == test.expect.state.state, "\(path): \(test.name)")
                if test.expect.hasPlay {
                    #expect(outcome.step?.play == test.expect.play, "\(path): \(test.name)")
                }
            }
        }
    }

    private func run(_ test: QueueCase) throws -> Outcome {
        let state = test.state.state
        let args = test.args
        switch test.operation {
        case "skipNext":
            return stepped(PlayQueue.skipNext(state))
        case "advance":
            return stepped(PlayQueue.advance(state))
        case "skipPrevious":
            return stepped(PlayQueue.skipPrevious(state))
        case "jump":
            return stepped(PlayQueue.jump(state, to: args.index ?? 0))
        default:
            return changed(try edit(test.operation, state, args))
        }
    }

    private func edit(_ operation: String, _ state: QueueState, _ args: Args) throws -> QueueState {
        switch operation {
        case "load":
            return PlayQueue.load(state, keys: args.keys ?? [], start: args.start ?? 0)
        case "shuffle":
            return PlayQueue.shuffle(state, seed: args.seed ?? 0)
        case "unshuffle":
            return PlayQueue.unshuffle(state)
        case "move":
            return PlayQueue.moveEntry(state, from: args.from ?? 0, to: args.target ?? 0)
        case "remove":
            return PlayQueue.removeEntry(state, at: args.index ?? 0)
        case "playNext":
            return PlayQueue.playNext(state, key: args.key ?? "")
        case "enqueue":
            return PlayQueue.enqueue(state, key: args.key ?? "")
        default:
            throw UnknownOperation(operation: operation)
        }
    }

    private func changed(_ state: QueueState) -> Outcome {
        Outcome(state: state, step: nil)
    }

    private func stepped(_ step: QueueStep) -> Outcome {
        Outcome(state: step.state, step: step)
    }
}
