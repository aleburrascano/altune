package struct EventID: Equatable, Sendable {
    package static let none = EventID("")

    package let value: String

    package init(_ value: String) {
        self.value = value
    }
}
