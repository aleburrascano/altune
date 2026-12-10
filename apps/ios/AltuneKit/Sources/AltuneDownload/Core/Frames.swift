import Foundation

/// One server-sent event: its id, its event name and its JSON object payload.
public struct ServerFrame: Equatable, Sendable {
    public let id: String
    public let event: String
    public let data: [String: JSONValue]

    public init(id: String, event: String, data: [String: JSONValue]) {
        self.id = id
        self.event = event
        self.data = data
    }
}

/// A block of the stream: a frame, or one whose payload was not a JSON object. A malformed block
/// keeps only what is safe to log: its id, its event name and the payload length.
public enum ParsedBlock: Equatable, Sendable {
    case frame(ServerFrame)
    case malformed(id: String, event: String, length: Int)
}

public struct ParsedChunk: Equatable, Sendable {
    public let blocks: [ParsedBlock]
    public let remainder: String
    public let lastEventID: String
}

/// Reads the `text/event-stream` format a chunk at a time. Keep `remainder` and `lastEventID`
/// from one call and pass them to the next.
public enum FrameParser {
    private static let defaultEvent = "message"

    public static func parse(buffer: String, chunk: String, lastEventID: String) -> ParsedChunk {
        let text = buffer + normalizedLineBreaks(chunk)
        var pieces = text.components(separatedBy: "\n\n")
        let remainder = pieces.removeLast()
        let blocks = pieces.compactMap(block)
        return ParsedChunk(
            blocks: blocks,
            remainder: remainder,
            lastEventID: latestID(blocks, fallback: lastEventID)
        )
    }

    private static func normalizedLineBreaks(_ text: String) -> String {
        text.replacingOccurrences(of: "\r\n", with: "\n").replacingOccurrences(of: "\r", with: "\n")
    }

    private static func block(_ raw: String) -> ParsedBlock? {
        let fields = raw.split(separator: "\n", omittingEmptySubsequences: false).map(field)
        let dataLines = values(of: "data", in: fields)
        guard !dataLines.isEmpty else { return nil }
        let id = values(of: "id", in: fields).last ?? ""
        let event = values(of: "event", in: fields).last ?? defaultEvent
        let text = dataLines.joined(separator: "\n")
        guard let payload = object(text) else {
            return .malformed(id: id, event: event, length: text.utf16.count)
        }
        return .frame(ServerFrame(id: id, event: event, data: payload))
    }

    private static func field(_ line: Substring) -> (name: String, value: String) {
        guard let colon = line.firstIndex(of: ":") else { return (String(line), "") }
        var value = line[line.index(after: colon)...]
        if value.first == " " { value = value.dropFirst() }
        return (String(line[..<colon]), String(value))
    }

    private static func values(
        of name: String, in fields: [(name: String, value: String)]
    ) -> [String] {
        fields.filter { $0.name == name }.map(\.value)
    }

    private static func object(_ text: String) -> [String: JSONValue]? {
        guard let value = try? JSONDecoder().decode(JSONValue.self, from: Data(text.utf8)),
            case .object(let fields) = value
        else { return nil }
        return fields
    }

    private static func latestID(_ blocks: [ParsedBlock], fallback: String) -> String {
        var latest = fallback
        for case .frame(let frame) in blocks where !frame.id.isEmpty {
            latest = frame.id
        }
        return latest
    }
}
