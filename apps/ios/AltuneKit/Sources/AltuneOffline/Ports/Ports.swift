import AltuneShared
import Foundation

/// Moves one audio file from a url into the file store.
public protocol AudioDownloader: Sendable {
    /// Downloads `url` into `directory/name` of the store. Gives up after `timeoutSeconds` with
    /// `timedOut`, and with `cancelled` when its task is cancelled; either way no file is left
    /// under that name.
    func fetch(
        _ url: URL,
        into store: any FileStore,
        directory: String,
        name: String,
        timeoutSeconds: Double
    ) async throws(DownloadFailure)
}

public struct PinnedAudioLink: Equatable, Sendable {
    public let url: URL
    /// The server's version of the audio, when it said one.
    public let version: String?

    public init(url: URL, version: String?) {
        self.url = url
        self.version = version
    }
}

/// Where a download gets the signed url of a track. `AltunePlayback`'s `AudioURLBook` is the
/// real one (`BookedAudioURLs`).
@MainActor
public protocol PinnedAudioURLs: Sendable {
    func link(for trackID: String) async throws(RequestFailure) -> PinnedAudioLink
    /// Drops a link that did not work, so the next `link` asks for a new one.
    func forget(trackID: String)
    /// Forgets every link: a different person is signing in.
    func clear()
}
