import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class WrongAlbumModel {
    package typealias State = WrongAlbumState

    package private(set) var state = State.idle
    public private(set) var failure: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let eventID: EventID
    @ObservationIgnored private let writes: WriteMarks<SaveKey>

    init(detail: any DetailServer, clock: any WallClock, readClock: ReadClock, eventID: EventID) {
        self.detail = detail
        writes = WriteMarks(readClock: readClock)
        self.clock = clock
        self.eventID = eventID
    }

    public func isOffered(for hit: Hit) -> Bool {
        WrongAlbumReport.isOffered(for: hit)
    }

    public var isSending: Bool {
        state.isSending
    }

    public var canReport: Bool {
        state.canReport
    }

    public var actionText: String {
        state.actionText
    }

    public func report(_ hit: Hit) async {
        guard state.canReport else { return }
        state = .sending
        failure = nil
        let report = WrongAlbumReport(eventID: eventID, occurredAt: clock.now(), hit: hit)
        let failed = await writes.write(hit.saveKey) { writing in await send(report, writing) }
        state = WrongAlbumState.after(failed)
        failure = WrongAlbumState.message(failed)
    }

    private func send(_ report: WrongAlbumReport, _ writing: Writing) async -> RequestFailure? {
        do throws(RequestFailure) {
            try await detail.reportWrongAlbum(report, writing)
            return nil
        } catch {
            return error
        }
    }
}
