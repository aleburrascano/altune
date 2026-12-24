import AltuneShared
import Foundation

protocol EventValue {
    var json: JSONValue { get }
}

extension EventValue where Self: RawRepresentable, RawValue == String {
    var json: JSONValue { .string(rawValue) }
}

extension Bool: EventValue {
    var json: JSONValue { .bool(self) }
}

extension Int: EventValue {
    var json: JSONValue { JSONValue.int(self) }
}

extension Double: EventValue {
    var json: JSONValue { .number(self) }
}

extension String: EventValue {
    var json: JSONValue { .string(self) }
}

extension Array: EventValue where Element: EventValue {
    var json: JSONValue { .array(map(\.json)) }
}

public enum SessionRequirement: Equatable, Sendable {
    case required
    case anonymous
    case either
}

struct AnonymousWhen {
    let field: String
    let values: Set<String>
}

enum EventID {
    private static let allowed = CharacterSet(
        charactersIn: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_.:~/()[]*-")

    static func isValid(_ value: String, maxLength: Int) -> Bool {
        value.count <= maxLength && value.unicodeScalars.allSatisfy(allowed.contains)
    }
}

enum EventPayload {
    static func field<Value: EventValue>(_ value: Value??) -> JSONValue? {
        value.map { $0?.json ?? .null }
    }

    static func row(_ entries: [String: JSONValue?]) -> JSONValue {
        .object(entries.compactMapValues { $0 })
    }

    static func object(_ entries: [String: JSONValue?]) -> Payload? {
        let present = entries.compactMapValues { $0 }
        return present.isEmpty ? nil : present
    }
}
