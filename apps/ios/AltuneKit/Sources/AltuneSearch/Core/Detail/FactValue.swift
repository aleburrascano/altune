public struct FactValue: Equatable, Sendable, Identifiable {
    public let label: String
    public let value: String

    init(label: String, value: String) {
        self.label = label
        self.value = value
    }

    public var id: String { label }
}
