import AltuneOffline
import AltuneShared
import Foundation

@MainActor
public final class FakePinnedAudioURLs: PinnedAudioURLs {
    public private(set) var requested: [String] = []
    public private(set) var forgotten: [String] = []
    public private(set) var clearCount = 0

    private var versions: [String: String] = [:]
    private var failures: [String: [RequestFailure]] = [:]

    public init() {}

    nonisolated public static func url(for trackID: String) -> URL {
        URL(string: "https://audio.altune.test/\(trackID).m4a") ?? URL(fileURLWithPath: "/")
    }

    public func setVersion(_ version: String, for trackID: String) {
        versions[trackID] = version
    }

    public func failNext(_ trackID: String, with answers: [RequestFailure]) {
        failures[trackID] = answers
    }

    public func link(for trackID: String) async throws(RequestFailure) -> PinnedAudioLink {
        requested.append(trackID)
        if var queued = failures[trackID], !queued.isEmpty {
            let failure = queued.removeFirst()
            failures[trackID] = queued
            throw failure
        }
        return PinnedAudioLink(url: Self.url(for: trackID), version: versions[trackID] ?? "v1")
    }

    public func forget(trackID: String) {
        forgotten.append(trackID)
    }

    public func clear() {
        clearCount += 1
    }
}
