import AltuneShared
import AltuneStrings
import Foundation
import Observation

private struct RefusedRetry {
    let trackID: String
    let text: String
}

@MainActor
@Observable
public final class TrackActions {
    private var refusals: [RefusedRetry] = []
    private var lastFailure: String?

    @ObservationIgnored public var onDeleted: (@MainActor (String) -> Void)?
    @ObservationIgnored public var onRetried: (@MainActor (String) async -> Void)?

    @ObservationIgnored private let library: any LibraryContentServer
    @ObservationIgnored private let downloads: any LibraryDownloads
    private var busy: Set<String> = []

    public init(library: any LibraryContentServer, downloads: any LibraryDownloads) {
        self.library = library
        self.downloads = downloads
    }

    public var failure: String? {
        let shown = refusals.map(\.text) + [lastFailure].compactMap(\.self)
        return shown.isEmpty ? nil : shown.joined(separator: "\n")
    }

    func forgetRefusals() {
        refusals = []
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
        lastFailure = nil
        do throws(RequestFailure) {
            try await library.deleteTrack(id: track.id)
        } catch {
            guard error.isGone else {
                if error != .cancelled {
                    lastFailure = Strings.Library.Track.RemoveNamed.failed(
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
        lastFailure = nil
        refusals.removeAll { $0.trackID == track.id }
        if case .refused(let why) = await downloads.retry(trackID: track.id) {
            let text = Strings.Download.Retry.Named.failed(title: track.title, reason: why)
            refusals.append(RefusedRetry(trackID: track.id, text: text))
        }
        await onRetried?(track.id)
    }

    public func reacquire(_ track: LibraryEntry) async {
        guard busy.insert(track.id).inserted else { return }
        defer { busy.remove(track.id) }
        lastFailure = nil
        do throws(RequestFailure) {
            try await library.reacquire(trackID: track.id)
        } catch {
            if error != .cancelled {
                lastFailure = Strings.Library.Track.ReacquireNamed.failed(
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
        lastFailure = nil
        do throws(RequestFailure) {
            try await library.setTrackNumber(id: track.id, to: number)
        } catch {
            if error != .cancelled {
                lastFailure = Strings.Library.Track.NumberNamed.failed(
                    title: track.title, reason: error.reason)
            }
            return false
        }
        await onRetried?(track.id)
        return true
    }
}
