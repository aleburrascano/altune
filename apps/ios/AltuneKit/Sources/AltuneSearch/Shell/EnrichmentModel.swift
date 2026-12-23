import AltuneShared
import Observation

@MainActor
@Observable
public final class EnrichmentModel {
    public private(set) var enrichment = Enrichment.none

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var loadedFor: EnrichmentLookup?
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let loads = ReadSite<ReadEnded>()

    init(detail: any DetailServer, signals: SearchSignals, readClock: ReadClock) {
        self.detail = detail
        self.signals = signals
        reads = ReadQueue(readClock: readClock)
    }

    func load(for hit: Hit) async {
        guard let lookup = EnrichmentLookup(hit: hit) else { return }
        await reads.run(at: loads) { _ in
            await read(lookup, about: hit.sources.first.map(FailureSubject.source))
            return ReadEnded.read
        }
    }

    private func read(_ lookup: EnrichmentLookup, about: FailureSubject?) async {
        guard lookup.needsRead(after: loadedFor) else { return }
        async let year = yearOutcome(of: lookup)
        async let guests = guestsOutcome(of: lookup)
        let (yearRead, guestsRead) = await (year, guests)
        if case .failure(let failure) = yearRead {
            signals.report(.readYear, about: about, failure)
        }
        if case .failure(let failure) = guestsRead {
            signals.report(.readGuests, about: about, failure)
        }
        guard let read = Enrichment.read(year: yearRead, guests: guestsRead) else { return }
        enrichment = read
        loadedFor = lookup
    }

    nonisolated private func yearOutcome(
        of lookup: EnrichmentLookup
    ) async -> Result<Int?, RequestFailure> {
        do throws(RequestFailure) {
            return .success(try await detail.releaseYear(of: lookup))
        } catch {
            return .failure(error)
        }
    }

    nonisolated private func guestsOutcome(
        of lookup: EnrichmentLookup
    ) async -> Result<[String], RequestFailure> {
        do throws(RequestFailure) {
            return .success(try await detail.guestArtists(of: lookup))
        } catch {
            return .failure(error)
        }
    }
}
