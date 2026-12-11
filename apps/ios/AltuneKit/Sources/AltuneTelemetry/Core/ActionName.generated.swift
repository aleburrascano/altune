public struct ActionName: EventValue, Sendable {
    private let rawValue: String

    var json: JSONValue { .string(rawValue) }
}
