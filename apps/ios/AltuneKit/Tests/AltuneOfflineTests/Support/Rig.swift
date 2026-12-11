import AltuneAuthTesting
import AltuneOffline
import AltuneOfflineTesting
import AltuneTestSupport
import Foundation
import Testing

@MainActor
struct Rig {
    nonisolated static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let store: InMemoryFileStore
    let urls = FakePinnedAudioURLs()
    let downloader = FakeAudioDownloader()
    let clock = ManualWallClock(start: Rig.start)
    let service: OfflineService
    let failures = FailureLog()

    init(store: InMemoryFileStore = InMemoryFileStore(), limits: OfflineLimits = .standard) {
        self.store = store
        service = OfflineService(
            store: store, urls: urls, downloader: downloader, clock: clock, random: { 0 },
            limits: limits)
        let failures = failures
        service.onAttemptFailed = { id, failure, willRetry in
            failures.record(id, failure, willRetry)
        }
    }

    func relaunched(limits: OfflineLimits = .standard) -> Rig {
        Rig(store: store, limits: limits)
    }

    func signedIn(_ user: String = "user-1") async -> Rig {
        await service.signIn(userID: user)
        return self
    }

    func settle() async throws {
        for _ in 0..<20_000 where !service.isIdle {
            await Task.yield()
        }
        guard service.isIdle else {
            throw WaitTimedOut(what: "the downloads to end", timeout: .seconds(0))
        }
    }

    func entry(_ id: String) -> PinnedEntry? {
        service.entries[id]
    }

    var audioFiles: [String] {
        store.names(in: "offline-audio")
    }
}

@MainActor
final class FailureLog {
    struct Record: Equatable {
        let id: String
        let failure: AttemptFailure
        let willRetry: Bool
    }

    private(set) var records: [Record] = []

    func record(_ id: String, _ failure: AttemptFailure, _ willRetry: Bool) {
        records.append(Record(id: id, failure: failure, willRetry: willRetry))
    }
}
