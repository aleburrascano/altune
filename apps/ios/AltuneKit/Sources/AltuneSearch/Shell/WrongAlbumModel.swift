import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class WrongAlbumModel {
    public enum State: Equatable, Sendable {
        case idle
        case sending
        case reported
    }

    public private(set) var state = State.idle
    public private(set) var failure: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let eventID: EventID

    init(detail: any DetailServer, clock: any WallClock, eventID: EventID) {
        self.detail = detail
        self.clock = clock
        self.eventID = eventID
    }

    public func isOffered(for hit: Hit) -> Bool {
        hit.album != nil
    }

    public var isSending: Bool {
        state == .sending
    }

    public var canReport: Bool {
        state == .idle
    }

    public var actionText: String {
        state == .reported
            ? Strings.Search.WrongAlbum.Thanks.status : Strings.Search.WrongAlbum.action
    }

    public func report(_ hit: Hit) async {
        guard state == .idle else { return }
        state = .sending
        failure = nil
        let report = WrongAlbumReport(eventID: eventID, occurredAt: clock.now(), hit: hit)
        do throws(RequestFailure) {
            try await detail.reportWrongAlbum(report)
            state = .reported
        } catch {
            state = .idle
            if error != .cancelled {
                failure = Strings.Search.WrongAlbum.failed(reason: error.reason)
            }
        }
    }
}
