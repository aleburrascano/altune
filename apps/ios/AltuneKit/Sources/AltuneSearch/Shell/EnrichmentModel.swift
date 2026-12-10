import AltuneShared
import Observation

/// MusicBrainz's year and Deezer's guests for one page. A failed call is quietly ignored: the page
/// does not depend on it.
@MainActor
@Observable
public final class EnrichmentModel {
    public private(set) var enrichment = Enrichment.none

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private var loadedFor: EnrichmentLookup?

    init(detail: any DetailServer) {
        self.detail = detail
    }

    public func load(for hit: Hit) async {
        guard let lookup = EnrichmentLookup(hit: hit), lookup != loadedFor else { return }
        loadedFor = lookup
        async let year = detail.quietYear(of: lookup)
        async let guests = detail.quietGuests(of: lookup)
        enrichment = Enrichment(releaseYear: await year, deezerGuests: await guests)
    }
}

extension DetailServer {
    fileprivate func quietYear(of lookup: EnrichmentLookup) async -> Int? {
        try? await releaseYear(of: lookup)
    }

    fileprivate func quietGuests(of lookup: EnrichmentLookup) async -> [String] {
        (try? await guestArtists(of: lookup)) ?? []
    }
}

/// The "Wrong album?" report: one `wrong_album` event whose id is made once per page and kept
/// across retries, so the server drops a duplicate. It cannot be sent while sending or after it
/// was sent.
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
    @ObservationIgnored private let eventID: String

    init(detail: any DetailServer, clock: any WallClock, eventID: String) {
        self.detail = detail
        self.clock = clock
        self.eventID = eventID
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
            if error != .cancelled { failure = error.message(whileTrying: "send that") }
        }
    }
}
