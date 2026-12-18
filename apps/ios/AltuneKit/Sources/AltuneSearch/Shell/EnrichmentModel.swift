import AltuneShared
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
            releaseYear: try? yearRead.get(), lookedUpGuests: (try? guestsRead.get()) ?? [])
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
