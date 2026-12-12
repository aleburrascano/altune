public struct ImpressionHit: Equatable, Sendable {
    public let resultSignature: String?
    public let provider: String?
    public let confidence: String?

    public init(resultSignature: String?, provider: String?, confidence: String?) {
        self.resultSignature = resultSignature
        self.provider = provider
        self.confidence = confidence
    }
}

public enum Impressions {
    public static let visibleFrom = 0.5

    public static func isVisible(ratio: Double) -> Bool {
        ratio >= visibleFrom
    }

    public static func shouldEmit(
        searchID: String?,
        emittedFor: String?,
        resultCount: Int,
        visibleCount: Int
    ) -> Bool {
        guard let searchID, !searchID.isEmpty else { return false }
        guard visibleCount > 0, resultCount > 0 else { return false }
        return emittedFor != searchID
    }

    public static func event(searchID: String, hits: [ImpressionHit]) -> ClientEvent {
        let rows = hits.enumerated().map { position, hit in
            EventResultsShownResultsRow(
                resultSignature: hit.resultSignature ?? "",
                position: position,
                provider: hit.provider.flatMap(EventProviderID.init),
                confidence: hit.confidence.flatMap(
                    EventResultsShownResultsRowConfidence.init(rawValue:)))
        }
        return ClientEvent.buildResultsShown(results: rows, searchID: searchID)
    }
}
