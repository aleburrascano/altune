public struct Correction: Equatable, Sendable {
    public let corrected: String
    public let original: String

    package init?(page: SearchPage?) {
        guard let corrected = page?.correctedQuery, let original = page?.originalQuery else {
            return nil
        }
        self.corrected = corrected
        self.original = original
    }
}
