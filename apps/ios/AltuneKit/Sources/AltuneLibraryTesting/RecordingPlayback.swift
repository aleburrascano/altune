import AltuneLibrary
import Foundation

/// A player that writes down what it was asked and answers with a fixed notice.
public final class RecordingLibraryPlayback: LibraryPlayback, @unchecked Sendable {
    public enum Call: Equatable, Sendable {
        case play(String, among: [String])
        case playAll([String])
        case shuffle([String])
        case addToQueue([String])
    }

    private let lock = NSLock()
    private var recorded: [Call] = []
    private let notice: String?

    public init(notice: String? = nil) {
        self.notice = notice
    }

    public var calls: [Call] {
        lock.withLock { recorded }
    }

    public func play(_ track: LibraryEntry, in tracks: [LibraryEntry]) -> String? {
        record(.play(track.id, among: tracks.map(\.id)))
    }

    public func play(all tracks: [LibraryEntry]) -> String? {
        record(.playAll(tracks.map(\.id)))
    }

    public func shuffle(_ tracks: [LibraryEntry]) -> String? {
        record(.shuffle(tracks.map(\.id)))
    }

    public func addToQueue(_ tracks: [LibraryEntry]) -> String? {
        record(.addToQueue(tracks.map(\.id)))
    }

    private func record(_ call: Call) -> String? {
        lock.withLock { recorded.append(call) }
        return notice
    }
}
