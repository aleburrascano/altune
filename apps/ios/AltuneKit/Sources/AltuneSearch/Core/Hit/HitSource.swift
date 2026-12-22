public struct Provider: Equatable, Hashable, Sendable {
    public let name: String

    package init(_ name: String) {
        self.name = name
    }
}

public struct HitSource: Equatable, Hashable, Sendable {
    public let provider: Provider
    package let externalID: ExternalID

    package init(provider: Provider, externalID: ExternalID) {
        self.provider = provider
        self.externalID = externalID
    }

    package var reference: String {
        "\(provider.name):\(externalID.value)"
    }
}
