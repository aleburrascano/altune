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
    @ObservationIgnored package var onFound: (@MainActor (Hit) -> Void)?

    init(target: DetailTarget, feature: SearchFeature) {
        self.target = target
        search = feature.servers.search
        signals = feature.signals
    }

    @ObservationIgnored private let reads = ReadQueue()

    package var waitingReads: Int {
        reads.waiting
    }

    public var hit: Hit? {
        guard case .ready(let hit) = phase else { return nil }
        return hit
    }

    public func loadIfNeeded() async {
        guard hit == nil else { return }
        await load()
    }

    public func retry() async {
        phase = .loading
        await load()
    }

    @discardableResult
    public func load() async -> RequestFailure? {
        await reads.run { await lookUp() }
    }

    private func lookUp() async -> RequestFailure? {
        guard target.isResolvable else {
            phase = .missing
            return nil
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
                onFound?(found)
            } else if hit == nil {
                phase = .missing
            }
            return nil
        } catch .cancelled {
            return .cancelled
        } catch {
            if hit == nil {
                phase = .failed(Strings.Search.Load.failed(reason: error.reason))
            } else {
                signals.report(.refreshHit, about: target.source.reference, error)
            }
            return error
        }
    }

}
