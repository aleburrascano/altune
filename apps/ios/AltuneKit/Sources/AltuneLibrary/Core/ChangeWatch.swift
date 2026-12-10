public struct ChangeWatch: Sendable, Equatable {
    private var seen: Int?

    public init() {}

    public mutating func hasChanged(to generation: Int) -> Bool {
        defer { seen = generation }
        guard let seen else { return false }
        return seen != generation
    }
}
