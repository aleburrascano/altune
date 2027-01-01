package enum ProviderOutcome: Equatable, Sendable {
    case answered
    case pending
    case failed
}

package protocol ListedHits: Sendable {
    var hits: [Hit] { get }
}
