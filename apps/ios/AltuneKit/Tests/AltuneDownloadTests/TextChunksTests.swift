import AltuneDownload
import AltuneShared
import Foundation
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

private struct Bytes: AsyncSequence, Sendable {
    struct AsyncIterator: AsyncIteratorProtocol {
        var rest: ArraySlice<UInt8>
        let failure: (any Error)?

        mutating func next() async throws -> UInt8? {
            if let byte = rest.popFirst() { return byte }
            if let failure { throw failure }
            return nil
        }
    }

    let all: [UInt8]
    var failure: (any Error)?

    func makeAsyncIterator() -> AsyncIterator {
        AsyncIterator(rest: all[...], failure: failure)
    }
}

@Suite("The bytes of the stream are handed over as text", .timeLimit(.minutes(1)))
struct TextChunksTests {
    private func chunks(of bytes: some Sequence<UInt8>) async throws -> [String] {
        var chunks: [String] = []
        for try await chunk in Bytes(all: Array(bytes)).textChunks() { chunks.append(chunk) }
        return chunks
    }

    @Test("each line comes as soon as it ends, and the last one without an end comes too")
    func lines() async throws {
        #expect(
            try await chunks(of: "data: é\n\ndata: 😀".utf8) == ["data: é\n", "\n", "data: 😀"])
    }

    @Test("a byte that is not text is shown as such, and the rest of its line is kept")
    func notText() async throws {
        let line = Array("id: 1".utf8) + [0xFF] + Array("\nid: 2\n".utf8)

        #expect(try await chunks(of: line) == ["id: 1\u{FFFD}\n", "id: 2\n"])
    }

    @Test("a line that does not end is handed over in pieces, and no character is cut")
    func endlessLine() async throws {
        let text = "a" + String(repeating: "é", count: 100_000)

        let pieces = try await chunks(of: text.utf8)

        #expect(pieces.joined() == text)
        #expect(pieces.allSatisfy { $0.utf8.count <= TextCutter.longestPieceBytes })
        #expect(pieces.count == 4)
    }

    @Test("a connection that breaks ends the text with the app's own error")
    func breaks() async {
        let broken = Bytes(
            all: Array("a\n".utf8), failure: URLError(.networkConnectionLost)
        ).textChunks()

        await #expect(throws: RequestFailure.offline) {
            for try await _ in broken {}
        }
    }
}
