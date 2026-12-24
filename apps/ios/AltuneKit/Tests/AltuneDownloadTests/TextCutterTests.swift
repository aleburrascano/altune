import AltuneDownload
import Testing

@Suite("Bytes are cut into text", .timeLimit(.minutes(1)))
struct TextCutterTests {
    private func pieces(of bytes: some Sequence<UInt8>) -> [String] {
        var cutter = TextCutter()
        let pieces = bytes.compactMap { cutter.read($0) }
        return pieces + [cutter.finish()].compactMap(\.self)
    }

    @Test("a byte that is not text is shown as such, and the rest of its line is kept")
    func notText() {
        let line = Array("id: 1".utf8) + [0xFF] + Array("\nid: 2\n".utf8)

        #expect(pieces(of: line) == ["id: 1\u{FFFD}\n", "id: 2\n"])
    }

    @Test("a line that does not end is handed over in pieces, and no character is cut")
    func endlessLine() {
        let text = "a" + String(repeating: "é", count: 100_000)

        let pieces = pieces(of: text.utf8)

        #expect(pieces.joined() == text)
        #expect(pieces.allSatisfy { $0.utf8.count <= TextCutter.longestPieceBytes })
        #expect(pieces.count == 4)
    }
}
