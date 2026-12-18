public struct FactValue: Equatable, Sendable, Identifiable {
    public let label: String
    public let value: String
    public let links: [String]

    init(label: String, value: String, links: [String] = []) {
        self.label = label
        self.value = value
        self.links = links
    }

    public var id: String { label }
}
