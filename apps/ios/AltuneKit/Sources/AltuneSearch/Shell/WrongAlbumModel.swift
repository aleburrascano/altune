import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class WrongAlbumModel {
    public private(set) var state = WrongAlbumState.idle

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let eventID: EventID
    @ObservationIgnored private let writes: WriteMarks<SaveKey>

    init(detail access: DetailAccess, clock: any WallClock, eventID: EventID) {
        detail = access.detail
        writes = WriteMarks(readCounter: access.setup.counter)
        self.clock = clock
        self.eventID = eventID
    }

    public var failure: String? {
        state.failure
    }

    public func report(_ hit: Hit) async {
        guard state.canReport else { return }
        state = .sending
        let report = WrongAlbumReport(eventID: eventID, occurredAt: clock.now(), hit: hit)
        let failed = await writes.write(hit.saveKey) { writing in await send(report, writing) }
        state = WrongAlbumState.after(failed)
    }

    private func send(_ report: WrongAlbumReport, _ writing: Writing) async -> RequestFailure? {
        await Result(asking: { () async throws(RequestFailure) in
            try await detail.reportWrongAlbum(report, writing)
        }).failure
    }
}
