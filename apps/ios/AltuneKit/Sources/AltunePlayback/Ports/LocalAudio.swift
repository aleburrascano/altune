import Foundation

@MainActor
public protocol LocalAudioSource: Sendable {
    func localURL(for trackID: String) -> URL?

    func markUnplayable(trackID: String)
}
