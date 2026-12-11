import AltuneShared
import Foundation

public protocol AudioDownloader: Sendable {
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
    public let version: String?

    public init(url: URL, version: String?) {
        self.url = url
        self.version = version
    }
}

@MainActor
public protocol PinnedAudioURLs: Sendable {
    func link(for trackID: String) async throws(RequestFailure) -> PinnedAudioLink
    func forget(trackID: String)
    func clear()
}
