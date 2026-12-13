import AltuneShared
import AltuneStrings
import Foundation
import Observation

public enum FileFacts: Equatable, Sendable {
    case loading
    case none
    case loaded([DetailRow])
    case failed(String)
}

@MainActor
@Observable
public final class TrackDetailsModel {
    public let title: String
    public let rows: [DetailRow]
    public private(set) var facts: FileFacts = .loading

    @ObservationIgnored private let trackID: String
    @ObservationIgnored private let library: any LibraryContentServer
    @ObservationIgnored private let zone: TimeZone

    init(track: LibraryEntry, library: any LibraryContentServer, zone: TimeZone) {
        trackID = track.id
        title = TrackDetails.title(track)
        rows = TrackDetails.rows(for: track, in: zone)
        self.library = library
        self.zone = zone
    }

    public func load() async {
        let before = facts
        facts = .loading
        do throws(RequestFailure) {
            let found = try await library.facts(trackID: trackID)
            facts = found.map { .loaded(TrackDetails.rows(for: $0, in: zone)) } ?? .none
        } catch {
            guard error != .cancelled else {
                facts = before
                return
            }
            facts = .failed(Strings.Library.Track.Details.failed(reason: error.reason))
        }
    }
}
