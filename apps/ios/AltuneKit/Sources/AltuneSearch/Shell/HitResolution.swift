import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class HitResolution {
    let target: DetailTarget
    public private(set) var phase = ResolutionPhase.loading

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let onFound: @MainActor (Hit, ReadAsked) -> Void

    init(
        target: DetailTarget,
        search access: SearchAccess,
        onFound: @escaping @MainActor (Hit, ReadAsked) -> Void
    ) {
        self.target = target
        self.onFound = onFound
        search = access.search
        signals = access.setup.signals
        reads = ReadQueue(readCounter: access.setup.counter)
    }

    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let retries = ReadSite<ReadEnded>()
    @ObservationIgnored private let loads = ReadSite<RequestFailure?>()

    var hit: Hit? {
        phase.hit
    }

    func loadIfNeeded() async {
        guard hit == nil else { return }
        await load()
    }

    func retry() async {
        let before = phase
        phase = .loading
        let ended = await reads.run(at: retries) { asked in
            await lookUp(asked)
            return ReadEnded.read
        }
        phase = ended.shown(phase, before: before)
    }

    @discardableResult
    func load() async -> RequestFailure? {
        await reads.run(at: loads) { asked in await lookUp(asked) }
    }

    package func waitForLoadsWaiting(_ count: Int) async {
        await reads.waitUntil(count, waitAt: loads)
    }

    @discardableResult
    private func lookUp(_ asked: ReadAsked) async -> RequestFailure? {
        guard let request = target.lookupRequest else {
            phase = phase.after(Hit?.none)
            return nil
        }
        do throws(RequestFailure) {
            let page = try await search.search(request)
            let found = target.found(in: page)
            phase = phase.after(found)
            if let found { onFound(found, asked) }
            return nil
        } catch {
            if phase.reports(error) {
                signals.report(.refreshHit, about: .source(target.source), error)
            }
            phase = phase.after(error)
            return error
        }
    }

}
