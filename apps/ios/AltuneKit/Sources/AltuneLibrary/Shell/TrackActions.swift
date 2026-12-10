import AltuneShared
import Foundation
import Observation

/// Delete and retry for one track at a time. A second call for a track already in flight is
/// ignored, and a failure leaves the list as it was.
@MainActor
@Observable
public final class TrackActions {
    public private(set) var failure: String?

    @ObservationIgnored public var onDeleted: (@MainActor (String) -> Void)?
    @ObservationIgnored public var onRetried: (@MainActor (String) async -> Void)?

    @ObservationIgnored private let library: any LibraryContentServer
    private var busy: Set<String> = []

    public init(library: any LibraryContentServer) {
        self.library = library
    }

    public func isBusy(_ trackID: String) -> Bool {
        busy.contains(trackID)
    }

    /// True when the track is gone: deleted now, or already gone before.
    @discardableResult
    public func delete(_ track: LibraryEntry) async -> Bool {
        guard busy.insert(track.id).inserted else { return false }
        defer { busy.remove(track.id) }
        failure = nil
        do throws(RequestFailure) {
            try await library.deleteTrack(id: track.id)
        } catch {
            // Already gone is what the person asked for.
            guard error.isGone else {
                if error != .cancelled {
                    failure = error.message(whileTrying: "remove \(track.title)")
                }
                return false
            }
        }
        onDeleted?(track.id)
        return true
    }

    public func retry(_ track: LibraryEntry) async {
        guard busy.insert(track.id).inserted else { return }
        defer { busy.remove(track.id) }
        failure = nil
        do throws(RequestFailure) {
            try await library.retryDownload(trackID: track.id)
        } catch {
            if error != .cancelled {
                failure = error.message(whileTrying: "retry \(track.title)")
            }
            return
        }
        await onRetried?(track.id)
    }
}
