import AltuneShared
import AltuneTelemetry
import AltuneTestCases
import Foundation

enum SharedCases {
    static let files = [
        "outbox.json", "retry.json", "client-errors.json", "events.json", "impressions.json",
        "discovery-events.json", "listen-signals.json",
    ]

    static func load(_ file: String, from path: String = #filePath) throws -> JSONValue {
        try TestCases.decode(JSONValue.self, at: "telemetry/\(file)", from: path)
    }

    static func cases(
        _ file: String,
        _ key: String,
        from path: String = #filePath
    ) throws -> [JSONValue] {
        try load(file, from: path)[key].items
    }
}

struct CaseFailure: Error, CustomStringConvertible {
    let description: String
}

extension JSONValue {
    subscript(key: String) -> JSONValue {
        guard case .object(let fields) = self else { return .null }
        return fields[key] ?? .null
    }

    var items: [JSONValue] {
        guard case .array(let values) = self else { return [] }
        return values
    }

    var text: String? {
        guard case .string(let value) = self else { return nil }
        return value
    }

    var number: Double? {
        guard case .number(let value) = self else { return nil }
        return value
    }

    var flag: Bool? {
        guard case .bool(let value) = self else { return nil }
        return value
    }

    var texts: [String] { items.compactMap(\.text) }

    var isNull: Bool { self == .null }

    var name: String { self["name"].text ?? "(unnamed)" }

    var whole: Int { Int(number ?? 0) }

    var expanded: String {
        if let plain = text { return plain }
        let unit = self["repeat"].text ?? ""
        return String(repeating: unit, count: self["count"].whole) + (self["suffix"].text ?? "")
    }

    var resolved: JSONValue {
        switch self {
        case .array(let values):
            return .array(values.map(\.resolved))
        case .object(let fields):
            if fields["repeat"] != nil { return .string(expanded) }
            return .object(fields.mapValues(\.resolved))
        default:
            return self
        }
    }
}

func asJSON<Value: Encodable>(_ value: Value) throws -> JSONValue {
    try JSONDecoder().decode(JSONValue.self, from: JSONEncoder().encode(value))
}
