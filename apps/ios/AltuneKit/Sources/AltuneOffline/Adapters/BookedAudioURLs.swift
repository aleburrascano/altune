import AltunePlayback
import AltuneShared

/// Gets download urls from the player's `AudioURLBook`, so one batching, sharing and refresh
/// rule serves both playing and pinning. Give the worker its own book: it must not warm or
/// refresh urls for what the person is not playing.
@MainActor
public struct BookedAudioURLs: PinnedAudioURLs {
    private let book: AudioURLBook

    public init(dedicatedBook: AudioURLBook) {
        self.book = dedicatedBook
    }

    public func link(for trackID: String) async throws(RequestFailure) -> PinnedAudioLink {
        let taken = try await book.take(trackID)
        return PinnedAudioLink(url: taken.url, version: taken.version)
    }

    public func forget(trackID: String) {
        book.forget(trackID)
    }

    public func clear() {
        book.clear()
    }
}
