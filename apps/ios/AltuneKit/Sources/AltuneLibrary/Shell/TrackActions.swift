import AltuneShared
import AltuneStrings
import Foundation
import Observation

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

    public func details(of track: LibraryEntry, in zone: TimeZone = .current) -> TrackDetailsModel {
        TrackDetailsModel(track: track, library: library, zone: zone)
    }

    @discardableResult
    public func delete(_ track: LibraryEntry) async -> Bool {
        guard busy.insert(track.id).inserted else { return false }
        defer { busy.remove(track.id) }
        failure = nil
        do throws(RequestFailure) {
            try await library.deleteTrack(id: track.id)
        } catch {
            guard error.isGone else {
                if error != .cancelled {
                    failure = Strings.Library.Track.RemoveNamed.failed(
                        title: track.title, reason: error.reason)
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
            guard error.isGone else {
                if error != .cancelled {
                    failure = Strings.Library.Track.RetryNamed.failed(
                        title: track.title, reason: error.reason)
                }
                return
            }
            failure = Strings.Download.Retry.Named.failed(
                title: track.title, reason: Strings.Download.Retry.Gone.failed)
        }
        await onRetried?(track.id)
    }

    public func reacquire(_ track: LibraryEntry) async {
        guard busy.insert(track.id).inserted else { return }
        defer { busy.remove(track.id) }
        failure = nil
        do throws(RequestFailure) {
            try await library.reacquire(trackID: track.id)
        } catch {
            if error != .cancelled {
                failure = Strings.Library.Track.ReacquireNamed.failed(
                    title: track.title, reason: error.reason)
            }
            return
        }
        await onRetried?(track.id)
    }

    @discardableResult
    public func setTrackNumber(_ track: LibraryEntry, to number: Int) async -> Bool {
        guard busy.insert(track.id).inserted else { return false }
        defer { busy.remove(track.id) }
        failure = nil
        do throws(RequestFailure) {
            try await library.setTrackNumber(id: track.id, to: number)
        } catch {
            if error != .cancelled {
                failure = Strings.Library.Track.NumberNamed.failed(
                    title: track.title, reason: error.reason)
            }
            return false
        }
        await onRetried?(track.id)
        return true
    }
}
