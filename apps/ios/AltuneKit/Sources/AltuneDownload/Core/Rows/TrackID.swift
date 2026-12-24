public struct TrackID: Hashable, Sendable {
    public let value: String

    package init(_ value: String) {
        self.value = value
    }
}
