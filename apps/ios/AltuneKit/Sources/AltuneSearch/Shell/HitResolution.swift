import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class HitResolution {
    package typealias Phase = ResolutionPhase

    package let target: DetailTarget
    public private(set) var phase = ResolutionPhase.loading

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let onFound: @MainActor (Hit, ReadAsked) -> Void

    init(
        target: DetailTarget,
        feature: SearchFeature,
        onFound: @escaping @MainActor (Hit, ReadAsked) -> Void = { _, _ in }
    ) {
        self.target = target
        self.onFound = onFound
        search = feature.servers.search
        signals = feature.signals
        reads = ReadQueue(readClock: feature.readClock)
    }

    @ObservationIgnored private let reads: ReadQueue

    package var waitingReads: Int {
        reads.waiting
    }

    package var hit: Hit? {
        phase.hit
    }

    package func loadIfNeeded() async {
        guard hit == nil else { return }
        await load()
    }

    package func retry() async {
        let before = phase
        phase = .loading
        let ended = await reads.run { asked in
            await lookUp(asked)
            return ReadEnded.read
        }
        phase = ended.shown(phase, before: before)
    }

    @discardableResult
    package func load() async -> RequestFailure? {
        await reads.run { asked in await lookUp(asked) }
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
                signals.report(.refreshHit, about: target.source.reference, error)
            }
            phase = phase.after(error)
            return error
        }
    }

}
