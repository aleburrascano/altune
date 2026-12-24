import AltuneShared
import Foundation

package struct ServerFrame: Equatable, Sendable {
    package let id: EventID
    package let event: String
    package let data: [String: JSONValue]

    package init(id: EventID, event: String, data: [String: JSONValue]) {
        self.id = id
        self.event = event
        self.data = data
    }
}

package enum ParsedBlock: Equatable, Sendable {
    case frame(ServerFrame)
    case malformed(id: EventID, event: String, utf16Count: Int)
    case tooLong(id: EventID, event: String)

    package func lastEventID(after previous: EventID) -> EventID {
        guard case .frame(let frame) = self, frame.id != .none else { return previous }
        return frame.id
    }
}

package struct FrameParser {
    package static let tooLongUTF16Count = 1_000_000
    private static let defaultEvent = "message"

    private var lines: [String] = []
    private var line = ""
    private var utf16Count = 0
    private var previous: Unicode.Scalar?

    private var isTooLong: Bool { utf16Count >= Self.tooLongUTF16Count }

    package init() {}

    package mutating func read(_ chunk: String) -> [ParsedBlock] {
        chunk.unicodeScalars.compactMap { read($0) }
    }

    private mutating func read(_ scalar: Unicode.Scalar) -> ParsedBlock? {
        let isRestOfLineBreak = scalar == "\n" && previous == "\r"
        previous = scalar
        if isRestOfLineBreak { return nil }
        guard scalar == "\n" || scalar == "\r" else { return hold(scalar) }
        return line.isEmpty ? endFrame() : endLine()
    }

    private mutating func hold(_ scalar: Unicode.Scalar) -> ParsedBlock? {
        guard !isTooLong else {
            line = String(scalar)
            return nil
        }
        if line.isEmpty && !lines.isEmpty { utf16Count += 1 }
        line.unicodeScalars.append(scalar)
        utf16Count += UTF16.width(scalar)
        guard isTooLong else { return nil }
        let head = Self.head(of: (lines + [line]).map(Self.field))
        lines = []
        return .tooLong(id: head.id, event: head.event)
    }

    private mutating func endLine() -> ParsedBlock? {
        if !isTooLong { lines.append(line) }
        line = ""
        return nil
    }

    private mutating func endFrame() -> ParsedBlock? {
        let block = Self.block(lines.map(Self.field))
        lines = []
        utf16Count = 0
        return block
    }

    private typealias Field = (name: String, value: String)

    private static func block(_ fields: [Field]) -> ParsedBlock? {
        let dataLines = values(of: "data", in: fields)
        guard !dataLines.isEmpty else { return nil }
        let (id, event) = head(of: fields)
        let text = dataLines.joined(separator: "\n")
        guard let payload = object(text) else {
            return .malformed(id: id, event: event, utf16Count: text.utf16.count)
        }
        return .frame(ServerFrame(id: id, event: event, data: payload))
    }

    private static func head(of fields: [Field]) -> (id: EventID, event: String) {
        (
            values(of: "id", in: fields).last.map(EventID.init) ?? .none,
            values(of: "event", in: fields).last ?? defaultEvent
        )
    }

    private static func field(_ line: String) -> Field {
        let scalars = line.unicodeScalars
        guard let colon = scalars.firstIndex(of: ":") else { return (line, "") }
        var value = scalars[scalars.index(after: colon)...]
        if value.first == " " { value = value.dropFirst() }
        return (String(scalars[..<colon]), String(value))
    }

    private static func values(of name: String, in fields: [Field]) -> [String] {
        fields.filter { $0.name == name }.map(\.value)
    }

    private static func object(_ text: String) -> [String: JSONValue]? {
        guard let value = try? JSONDecoder().decode(JSONValue.self, from: Data(text.utf8)),
            case .object(let fields) = value
        else { return nil }
        return fields
    }
}
