public struct HitSection: Equatable, Sendable {
    public let kind: HitKind
    public let hasMore: Bool
    public let items: [Hit]

    package init(kind: HitKind, hasMore: Bool, items: [Hit]) {
        self.kind = kind
        self.hasMore = hasMore
        self.items = items
    }
}
