import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class HitResolution {
    typealias Find = @Sendable () async throws(RequestFailure) -> FoundPage?

    let target: DetailTarget
    public private(set) var phase = ResolutionPhase.loading
    private(set) var listed: [Hit] = []

    @ObservationIgnored private let find: Find
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let onFound: @MainActor ([Hit], ReadAsked) -> Void

    init(
        target: DetailTarget,
        find: @escaping Find,
        setup: ReadSetup,
        onFound: @escaping @MainActor ([Hit], ReadAsked) -> Void
    ) {
        self.target = target
        self.find = find
        self.onFound = onFound
        signals = setup.signals
        reads = ReadQueue(readCounter: setup.counter)
    }

    static func searching(_ target: DetailTarget, in search: any SearchServer) -> Find {
        { () async throws(RequestFailure) -> FoundPage? in try await search.page(of: target) }
    }

    static func readingAlbum(of target: DetailTarget, from detail: any DetailServer) -> Find {
        { () async throws(RequestFailure) -> FoundPage? in try await detail.albumPage(of: target) }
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
        do throws(RequestFailure) {
            let found = try await find()
            phase = phase.after(found?.hit)
            if let found {
                listed = found.listed
                onFound(found.hits, asked)
            }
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
