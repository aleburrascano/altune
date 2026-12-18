import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class HitResolution {
    public enum Phase: Equatable, Sendable {
        case loading
        case failed(String)
        case missing
        case ready(Hit)
    }

    package static let lookupLimit = 20

    public let target: DetailTarget
    public private(set) var phase = Phase.loading

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let signals: SearchSignals

    init(target: DetailTarget, feature: SearchFeature) {
        self.target = target
        search = feature.servers.search
        signals = feature.signals
    }

    public var hit: Hit? {
        guard case .ready(let hit) = phase else { return nil }
        return hit
    }

    public func loadIfNeeded() async {
        guard hit == nil else { return }
        await load()
    }

    public func load() async {
        guard target.isResolvable else {
            phase = .missing
            return
        }
        let request = SearchRequest(
            query: target.query,
            limit: Self.lookupLimit,
            kinds: [target.kind.hitKind]
        )
        do throws(RequestFailure) {
            let page = try await search.search(request)
            if let found = page.results.first(where: target.matches) {
                phase = .ready(found)
            } else if hit == nil {
                phase = .missing
            }
        } catch .cancelled {
            return
        } catch {
            if hit == nil {
                phase = .failed(Strings.Search.Load.failed(reason: error.reason))
            } else {
                signals.report(.refreshHit, about: target.source.reference, error)
            }
        }
    }

    public func retry() async {
        phase = .loading
        await load()
    }
}
