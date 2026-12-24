public struct ShownResult: Equatable, Sendable {
    public package(set) var resultSignature: ResultSignature?
    public package(set) var provider: Provider?
    public package(set) var confidence: String?
    public package(set) var externalID: ExternalID?
    public package(set) var isTop: Bool = false

    package init(_ fill: (inout Self) -> Void = { _ in }) {
        fill(&self)
    }

    package init(hit: Hit, isTop: Bool) {
        self.init { shown in
            shown.resultSignature = hit.resultSignature
            shown.provider = hit.sources.first?.provider
            shown.confidence = hit.confidence.map(EventSpelling.confidence)
            shown.externalID = hit.sources.first?.externalID
            shown.isTop = isTop
        }
    }
}
