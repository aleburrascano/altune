import AltuneShared
import AltuneStrings
import Observation

struct ReadReport<Value> {
    typealias Sink = @MainActor (_ value: Value, _ asked: ReadAsked) -> Void

    let work: SearchWork
    let about: FailureSubject?
    let onRead: Sink

    init(_ work: SearchWork, about: FailureSubject?, onRead: @escaping Sink = { _, _ in }) {
        self.work = work
        self.about = about
        self.onRead = onRead
    }
}

struct Fetch<Value: Sendable> {
    typealias First = @Sendable (_ shown: Value?) async throws(RequestFailure) -> Value
    typealias Next = @Sendable (_ shown: Value) async throws(RequestFailure) -> Value?

    let first: First
    let hasNextPage: (Value) -> Bool
    let next: Next

    init(_ first: @escaping First) {
        self.init(first, hasNextPage: Self.onePage, next: Self.noNextPage)
    }

    private static func onePage(_ shown: Value) -> Bool {
        false
    }

    @Sendable
    private static func noNextPage(_ shown: Value) async throws(RequestFailure) -> Value? {
        nil
    }

    init(_ first: @escaping First, hasNextPage: @escaping (Value) -> Bool, next: @escaping Next) {
        self.first = first
        self.hasNextPage = hasNextPage
        self.next = next
    }
}

@MainActor
@Observable
public final class Loader<Value: Sendable> {
    private(set) var state: Load<Value> = .loading
    private var more = MorePages.idle
    @ObservationIgnored private let fetch: Fetch<Value>
    @ObservationIgnored private let report: ReadReport<Value>
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let loads = ReadSite<ReadEnded>()
    @ObservationIgnored private let refreshes = ReadSite<RequestFailure?>()
    @ObservationIgnored private let moreLoads = ReadSite<ReadEnded>()

    init(_ setup: ReadSetup, report: ReadReport<Value>, fetch: Fetch<Value>) {
        signals = setup.signals
        reads = ReadQueue(readCounter: setup.counter)
        self.report = report
        self.fetch = fetch
    }

    var value: Value? {
        state.value
    }

    func loadIfNeeded() async {
        guard state.value == nil else { return }
        await load()
    }

    public func load() async {
        let before = state
        state = .loading
        let ended = await reads.run(at: loads) { asked in
            await readOnce(asked)
            return ReadEnded.read
        }
        state = ended.shown(state, before: before)
    }

    @discardableResult
    func refresh() async -> RequestFailure? {
        await reads.run(at: refreshes) { asked in await readOnce(asked) }
    }

    package func waitForRefreshesWaiting(_ count: Int) async {
        await reads.waitUntil(count, waitAt: refreshes)
    }

    @discardableResult
    private func readOnce(_ asked: ReadAsked) async -> RequestFailure? {
        do throws(RequestFailure) {
            let value = try await fetch.first(state.value)
            state = .loaded(value)
            more = more.after(reread: fetch.hasNextPage(value))
            report.onRead(value, asked)
            return nil
        } catch {
            if state.reports(error) { signals.report(report.work, about: report.about, error) }
            state = state.after(error)
            return error
        }
    }

    private func readMore() async {
        do throws(RequestFailure) {
            let value = try await nextPage()
            more = .idle
            guard let value else { return }
            state = .loaded(value)
        } catch {
            more = more.after(error, saying: Strings.Library.LoadMore.failed(reason:))
        }
    }

    private func nextPage() async throws(RequestFailure) -> Value? {
        guard let shown = state.value else { return nil }
        return try await fetch.next(shown)
    }
}

public typealias LibraryTracks = Loader<LibraryTrackPage>

extension Loader where Value == HitList {
    public var view: ListView {
        state.listView
    }
}

extension Loader where Value == LibraryTrackPage {
    static func section(
        _ filter: LibraryFilter?, from access: DetailAccess
    ) -> LibraryTracks? {
        guard let filter else { return nil }
        let detail = access.detail
        return Loader(
            access.setup, report: ReadReport(filter.refreshWork, about: filter.subject),
            fetch: pages(of: filter, from: detail))
    }

    private static func pages(
        of filter: LibraryFilter, from detail: any DetailServer
    ) -> Fetch<LibraryTrackPage> {
        Fetch(
            { (shown: LibraryTrackPage?) async throws(RequestFailure) -> LibraryTrackPage in
                try await detail.libraryTracks(filter, LibraryPageRequest.rereading(shown))
            },
            hasNextPage: \.hasMore,
            next: { shown async throws(RequestFailure) in
                guard let next = shown.nextPage else { return nil }
                return shown.adding(try await detail.libraryTracks(filter, next))
            })
    }

    public var view: LibraryTracksView {
        LibraryTracksView(state, more: more)
    }

    public func rowAppeared(_ id: TrackID) async {
        guard more.asksNextPage(when: id, appearsIn: value) else { return }
        await retryNextPage()
    }

    public func retryNextPage() async {
        guard more.canLoad(after: value) else { return }
        let before = more
        more = .loading
        let ended = await reads.run(at: moreLoads) { _ in
            await readMore()
            return ReadEnded.read
        }
        more = ended.shown(more, before: before)
    }
}
