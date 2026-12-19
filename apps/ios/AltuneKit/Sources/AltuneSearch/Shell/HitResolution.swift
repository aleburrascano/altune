import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class HitResolution {
    public typealias Phase = ResolutionPhase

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
        phase.hit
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
        guard let request = target.lookupRequest else {
            phase = .missing
            return nil
        }
        do throws(RequestFailure) {
            let page = try await search.search(request)
            let found = target.found(in: page)
            phase = phase.after(found)
            if let found { onFound?(found) }
            return nil
        } catch {
            if ReadFailure(error, isShowingValue: hit != nil) == .reported {
                signals.report(.refreshHit, about: target.source.reference, error)
            }
            phase = phase.after(error)
            return error
        }
    }

}
