public struct ChangeWatch: Sendable {
    private var seen: Int?

    public init() {}

    public func hasChanged(to generation: Int) -> Bool {
        guard let seen else { return false }
        return seen != generation
    }

    public mutating func record(_ generation: Int) {
        seen = generation
    }
}
