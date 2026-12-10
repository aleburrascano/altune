/// A value of an event payload: any JSON, so the payload keys stay the server's and the client
/// never narrows them.
public enum JSONValue: Equatable, Sendable {
    case null
    case bool(Bool)
    case number(Double)
    case string(String)
    case array([JSONValue])
    case object([String: JSONValue])

    public static func int(_ value: Int) -> JSONValue {
        .number(Double(value))
    }
}

extension JSONValue: Codable {
    public init(from decoder: any Decoder) throws {
        let single = try decoder.singleValueContainer()
        if single.decodeNil() {
            self = .null
        } else if let value = try? single.decode(Bool.self) {
            self = .bool(value)
        } else if let value = try? single.decode(Double.self) {
            self = .number(value)
        } else if let value = try? single.decode(String.self) {
            self = .string(value)
        } else if let value = try? single.decode([JSONValue].self) {
            self = .array(value)
        } else {
            self = .object(try single.decode([String: JSONValue].self))
        }
    }

    public func encode(to encoder: any Encoder) throws {
        var single = encoder.singleValueContainer()
        switch self {
        case .null:
            try single.encodeNil()
        case .bool(let value):
            try single.encode(value)
        case .number(let value):
            // JSON has no NaN or infinity: like the web, send null rather than fail the save.
            if value.isFinite { try single.encode(value) } else { try single.encodeNil() }
        case .string(let value):
            try single.encode(value)
        case .array(let value):
            try single.encode(value)
        case .object(let value):
            try single.encode(value)
        }
    }
}
