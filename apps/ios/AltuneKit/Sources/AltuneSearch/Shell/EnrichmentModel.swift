import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class EnrichmentModel {
    public private(set) var enrichment = Enrichment.none

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var loadedFor: EnrichmentLookup?

    init(detail: any DetailServer, signals: SearchSignals) {
        self.detail = detail
        self.signals = signals
    }

    public func load(for hit: Hit) async {
        guard let lookup = EnrichmentLookup(hit: hit), lookup != loadedFor else { return }
        loadedFor = lookup
        async let year = detail.yearOutcome(of: lookup)
        async let guests = detail.guestsOutcome(of: lookup)
        let (yearRead, guestsRead) = await (year, guests)
        let about = hit.sources.first?.reference
        if case .failure(let failure) = yearRead {
            signals.report(.readYear, about: about, failure)
        }
        if case .failure(let failure) = guestsRead {
            signals.report(.readGuests, about: about, failure)
        }
        enrichment = Enrichment(
            releaseYear: try? yearRead.get(), deezerGuests: (try? guestsRead.get()) ?? [])
    }
}

extension DetailServer {
    fileprivate func yearOutcome(
        of lookup: EnrichmentLookup
    ) async -> Result<Int?, RequestFailure> {
        do throws(RequestFailure) {
            return .success(try await releaseYear(of: lookup))
        } catch {
            return .failure(error)
        }
    }

    fileprivate func guestsOutcome(
        of lookup: EnrichmentLookup
    ) async -> Result<[String], RequestFailure> {
        do throws(RequestFailure) {
            return .success(try await guestArtists(of: lookup))
        } catch {
            return .failure(error)
        }
    }
}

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
            if error != .cancelled {
                failure = Strings.Search.WrongAlbum.failed(reason: error.reason)
            }
        }
    }
}
