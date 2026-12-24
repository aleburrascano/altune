import AltuneDownload
import AltuneTestCases
import Testing

private struct FrameCase: Decodable {
    struct Expect: Decodable {
        let blocks: [BlockShape]
        let remainder: String
        let lastEventId: String
    }

    let name: String
    let buffer: String
    let chunk: String
    let lastEventId: String
    let expect: Expect
}

private struct LengthCase: Decodable {
    let name: String
    let characters: Int
    let read: Bool
}

private struct BlockShape: Decodable {
    let kind: String
    let frame: FrameShape?
    let id: String?
    let event: String?
    let length: Int?

    var parsed: ParsedBlock {
        if let frame { return .frame(frame.parsed) }
        return .malformed(id: EventID(id ?? ""), event: event ?? "", utf16Count: length ?? -1)
    }
}

@Suite("The text of the stream is read into frames", .timeLimit(.minutes(1)))
struct FrameParserTests {
    private static let mixedText =
        ": hi\r\n\r\nid: 1\r\nevent: x\r\ndata: {\"a\":\r\ndata: 1}\r\n\r\n"
        + "id: 2\rdata: {\"title\":\"Café 😀\"}\r\r"
        + "\n\nid: 3\nevent: y\ndata: {broken\n\nid: 4\nevent: z\ndata: {}\n\nevent: cut"

    private func blocks(of chunks: String...) -> [ParsedBlock] {
        var parser = FrameParser()
        return chunks.flatMap { parser.read($0) }
    }

    @Test("every shared frame case parses the same")
    func sharedCases() throws {
        let file = try TestCases.decode(CaseFile<FrameCase>.self, at: "download/frames.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            var parser = FrameParser()
            _ = parser.read(test.buffer)
            let read = parser.read(test.chunk)
            let lastEventID = read.reduce(EventID(test.lastEventId)) { $1.lastEventID(after: $0) }

            #expect(read == test.expect.blocks.map(\.parsed), "\(test.name)")
            #expect(lastEventID.value == test.expect.lastEventId, "\(test.name)")
            #expect(
                parser.read("\n\n") == blocks(of: test.expect.remainder, "\n\n"), "\(test.name)")
        }
    }

    @Test("the frames are the same wherever the text is cut in two, and cut at every character")
    func anyCut() {
        let text = Self.mixedText
        let whole = blocks(of: text)
        #expect(whole.count == 4)

        for index in text.unicodeScalars.indices {
            let start = String(text.unicodeScalars[..<index])
            let rest = String(text.unicodeScalars[index...])
            #expect(blocks(of: start, rest) == whole, "cut after \(start.debugDescription)")
        }
        var parser = FrameParser()
        #expect(text.unicodeScalars.flatMap { parser.read(String($0)) } == whole)
    }

    private func frame(ofLength length: Int) -> String {
        let start = "id: 9\nevent: x\ndata: {\"title\":\""
        let end = "\"}"
        return start + String(repeating: "y", count: length - start.count - end.count) + end
    }

    @Test(
        "every shared length is read or dropped the same, however the frame is cut",
        arguments: [1_000_000, 500_000, 999_999, 1])
    func tooLong(cut: Int) throws {
        let file = try TestCases.decode(
            CaseFile<LengthCase>.self, at: "download/frame-length.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let text = frame(ofLength: test.characters) + "\n\n"
            let read = blocks(of: String(text.prefix(cut)), String(text.dropFirst(cut)))

            #expect(read.count == 1, "\(test.name)")
            #expect((read != [.tooLong(id: "9", event: "x")]) == test.read, "\(test.name)")
        }
    }

    @Test("a frame that never ends is dropped once, and the next frame is read alone")
    func endless() {
        let half = String(repeating: "y", count: 500_000)

        let read = blocks(
            of: "id: 9\nevent: x\ndata: " + half, half, half + "\ndata: more", "\n\n",
            "id: 10\nevent: y\ndata: {}\n\n")

        #expect(
            read == [
                .tooLong(id: "9", event: "x"),
                .frame(ServerFrame(id: "10", event: "y", data: [:])),
            ])
    }
}
