public struct HitSource: Equatable, Hashable, Sendable {
    public let provider: String
    package let externalID: ExternalID

    package init(provider: String, externalID: ExternalID) {
        self.provider = provider
        self.externalID = externalID
    }

    package var reference: String {
        "\(provider):\(externalID.value)"
    }
}
