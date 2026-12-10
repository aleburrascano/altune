import AltunePlayback
import AltuneTestCases
import Foundation
import Testing

private struct State: Decodable {
    let order: [String]
    let natural: [String]
    let current: Int
    let repeatMode: String
    let shuffled: Bool

    enum CodingKeys: String, CodingKey {
        case order, natural, current, shuffled
        case repeatMode = "repeat"
    }

    var queue: QueueState {
        QueueState(
            order: order, natural: natural, current: current,
            repeatMode: RepeatMode(rawValue: repeatMode) ?? .off, shuffled: shuffled)
    }
}

private struct Saved: Decodable {
    let trackIds: [String]
    let naturalOrder: [String]
    let currentIndex: Int
    let positionMs: Int
    let shuffled: Bool
    let repeatMode: String

    enum CodingKeys: String, CodingKey {
        case trackIds, naturalOrder, currentIndex, positionMs, shuffled
        case repeatMode = "repeat"
    }

    var mode: RepeatMode {
        RepeatMode(rawValue: repeatMode) ?? .off
    }
}

private struct ToSaveCase: Decodable {
    let name: String
    let state: State
    let entries: [String: String?]
    let positionMs: Int
    let expect: Saved?
}

private struct RestoredExpect: Decodable {
    let state: State
    let positionMs: Int
}

private struct RestoredCase: Decodable {
    let name: String
    let saved: Saved
    let available: [String]
    let expect: RestoredExpect?
}

private struct SavedQueueFile: Decodable {
    let toSave: [ToSaveCase]
    let restored: [RestoredCase]
}

@Suite(.timeLimit(.minutes(1)))
struct SavedQueueCasesTests {
    private func file() throws -> SavedQueueFile {
        try TestCases.decode(SavedQueueFile.self, at: "playback/saved-queue.json")
    }

    @Test("every shared toSave case saves the same queue")
    func toSave() throws {
        let cases = try file().toSave
        #expect(!cases.isEmpty)
        for test in cases {
            let entries: [String: QueueTrack] = test.entries.reduce(into: [:]) { result, pair in
                switch pair.value {
                case .some(let id):
                    result[pair.key] = .library(id: id, title: id, artist: nil)
                case .none:
                    result[pair.key] = QueueTrack(
                        key: pair.key, trackID: nil, title: pair.key, artist: "Preview")
                }
            }
            let saved = SavedQueueRules.toSave(
                test.state.queue, entries: entries, positionMs: test.positionMs)
            #expect(saved == test.expect.map(Self.queueToSave), "\(test.name)")
        }
    }

    @Test("every shared restored case rebuilds the same queue")
    func restored() throws {
        let cases = try file().restored
        #expect(!cases.isEmpty)
        for test in cases {
            let saved = SavedQueue(
                trackIDs: test.saved.trackIds, naturalOrder: test.saved.naturalOrder,
                currentIndex: test.saved.currentIndex, positionMs: test.saved.positionMs,
                shuffled: test.saved.shuffled, repeatMode: test.saved.mode)
            let restored = SavedQueueRules.restored(saved, available: Set(test.available))
            #expect(restored?.state == test.expect?.state.queue, "\(test.name)")
            #expect(restored?.positionMs == test.expect?.positionMs, "\(test.name)")
        }
    }

    @Test("a queue of exactly the most the server holds is saved, and one more is not")
    func limit() {
        func queue(_ count: Int) -> QueueToSave? {
            let keys = (0..<count).map { "t\($0)" }
            let entries = Dictionary(
                uniqueKeysWithValues: keys.map {
                    ($0, QueueTrack.library(id: $0, title: $0, artist: nil))
                })
            return SavedQueueRules.toSave(
                QueueState(order: keys, natural: keys, current: 0), entries: entries, positionMs: 0)
        }
        #expect(queue(10_000)?.trackIDs.count == 10_000)
        #expect(queue(10_001) == nil)
    }

    private static func queueToSave(_ saved: Saved) -> QueueToSave {
        QueueToSave(
            trackIDs: saved.trackIds, naturalOrder: saved.naturalOrder,
            currentIndex: saved.currentIndex, positionMs: saved.positionMs,
            shuffled: saved.shuffled, repeatMode: saved.mode)
    }
}
