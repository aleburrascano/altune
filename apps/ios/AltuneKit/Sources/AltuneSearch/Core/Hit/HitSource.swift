public struct Provider: Equatable, Hashable, Sendable {
    static let youtube = Provider("youtube")

    public let name: String

    package init(_ name: String) {
        self.name = name
    }
}

public struct HitSource: Equatable, Hashable, Sendable {
    public let provider: Provider
    public let externalID: ExternalID

    package init(provider: Provider, externalID: ExternalID) {
        self.provider = provider
        self.externalID = externalID
    }

    package var reference: String {
        "\(provider.name):\(externalID.value)"
    }
}

public enum FailureSubject: Equatable, Sendable {
    case source(HitSource)
    case identity(IdentityKey)
    case search(SearchID)

    public var text: String {
        switch self {
        case .source(let source):
            return source.reference
        case .identity(let key):
            return key.value
        case .search(let id):
            return id.value
        }
    }
}
