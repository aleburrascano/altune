/// A search result as the impression sees it.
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

/// Held to `packages/test-cases/telemetry/impressions.json`.
public enum Impressions {
    public static let visibleFrom = 0.5

    public static func isVisible(ratio: Double) -> Bool {
        ratio >= visibleFrom
    }

    /// One `results_shown` per search id, once something is in view.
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
        let rows: [JSONValue] = hits.enumerated().map { position, hit in
            .object([
                "result_signature": .string(hit.resultSignature ?? ""),
                "position": .int(position),
                "provider": hit.provider.map(JSONValue.string) ?? .null,
                "confidence": hit.confidence.map(JSONValue.string) ?? .null,
            ])
        }
        return ClientEvent(
            type: .resultsShown,
            searchID: searchID,
            payload: ["results": .array(rows)]
        )
    }
}
