package struct ShownResult: Equatable, Sendable {
    package let resultSignature: ResultSignature?
    public let provider: String?
    package let confidence: String?
    package let externalID: ExternalID?
    package let isTop: Bool

    package init(
        resultSignature: ResultSignature?,
        provider: String?,
        confidence: String?,
        externalID: ExternalID? = nil,
        isTop: Bool = false
    ) {
        self.resultSignature = resultSignature
        self.provider = provider
        self.confidence = confidence
        self.externalID = externalID
        self.isTop = isTop
    }

    package init(hit: Hit, isTop: Bool) {
        self.init(
            resultSignature: hit.resultSignature, provider: hit.sources.first?.provider.name,
            confidence: hit.confidence.map(EventSpelling.confidence),
            externalID: hit.sources.first?.externalID, isTop: isTop)
    }
}
