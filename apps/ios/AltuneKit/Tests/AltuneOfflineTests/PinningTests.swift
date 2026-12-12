import AltuneOffline
import AltuneOfflineTesting
import AltuneShared
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct PinningTests {
    @Test("a pinned track downloads and then plays from its file")
    func pinsAndDownloads() async throws {
        let rig = await Rig().signedIn()
        #expect(rig.service.pin("t1") == .accepted)
        #expect(rig.entry("t1")?.status == .queued || rig.entry("t1")?.status == .downloading)
        try await rig.settle()
        let entry = try #require(rig.entry("t1"))
        #expect(entry.status == .ready)
        #expect(entry.file == "t1.m4a")
        #expect(entry.version == "v1")
        #expect(entry.bytes == Int64(FakeAudioDownloader.audio.count))
        #expect(rig.audioFiles == ["t1.m4a"])
        #expect(rig.service.localURL(for: "t1") != nil)
        #expect(rig.service.pinnedBytes() == Int64(FakeAudioDownloader.audio.count))
    }

    @Test("nothing is pinned before sign-in, and an unsafe id is refused")
    func refusals() async throws {
        let rig = Rig()
        #expect(rig.service.pin("t1") == .notSignedIn)
        let signedIn = await rig.signedIn()
        #expect(signedIn.service.pin("../t1") == .invalidTrack)
        #expect(signedIn.service.pin("") == .invalidTrack)
        #expect(signedIn.service.entries.isEmpty)
        #expect(await signedIn.downloader.log.calls.isEmpty)
    }

    @Test("pinning a track twice downloads it once")
    func pinTwice() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        #expect(rig.service.pin("t1") == .accepted)
        try await rig.settle()
        #expect(await rig.downloader.log.calls.count == 1)
    }

    @Test("a batch counts only the tracks it queued, and repeats count once")
    func batch() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        let result = rig.service.pinMany(["t1", "t2", "t2", "t3"])
        #expect(result == PinBatchResult(queued: 2, refused: nil, queuedIDs: ["t2", "t3"]))
        try await rig.settle()
        #expect(rig.audioFiles == ["t1.m4a", "t2.m4a", "t3.m4a"])
        #expect(rig.service.pinMany(["t1"]) == PinBatchResult(queued: 0, refused: nil))
    }

    @Test("only the allowed number of downloads run at once")
    func boundedConcurrency() async throws {
        let rig = await Rig().signedIn()
        let ids = ["t1", "t2", "t3", "t4", "t5"]
        for id in ids { rig.downloader.script(FakePinnedAudioURLs.url(for: id), [.hold]) }
        rig.service.pinMany(ids)
        try await rig.downloader.log.waitForCalls(2)
        #expect(await rig.downloader.log.calls.count == 2)
        for id in ids { rig.downloader.release(FakePinnedAudioURLs.url(for: id)) }
        try await rig.settle()
        #expect(
            await rig.downloader.concurrency.highest
                == OfflineLimits.standard.maxConcurrentDownloads)
        #expect(rig.audioFiles.count == ids.count)
        #expect(ids.allSatisfy { rig.entry($0)?.status == .ready })
    }

    @Test("a device that is nearly full refuses a pin and a batch, and keeps nothing")
    func deviceFull() async throws {
        let rig = await Rig().signedIn()
        rig.store.setFreeBytes(OfflineLimits.standard.minFreeBytes - 1)
        #expect(rig.service.pin("t1") == .storageFull)
        #expect(
            rig.service.pinMany(["t2", "t3"]) == PinBatchResult(queued: 0, refused: .storageFull))
        #expect(rig.service.entries.isEmpty)
        #expect(await rig.downloader.log.calls.isEmpty)
    }

    @Test("the cap on pinned bytes refuses the next pin but never removes a pin")
    func capReached() async throws {
        let size = Int64(FakeAudioDownloader.audio.count)
        let rig = await Rig(limits: OfflineLimits(maxPinnedBytes: size)).signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        #expect(rig.service.pin("t2") == .storageFull)
        #expect(rig.entry("t1")?.status == .ready)
        #expect(rig.entry("t2") == nil)
    }

    @Test("a queued track fails when the device fills before its turn")
    func filledWhileQueued() async throws {
        let rig = await Rig(limits: OfflineLimits(maxConcurrentDownloads: 1)).signedIn()
        let first = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(first, [.hold])
        rig.service.pinMany(["t1", "t2", "t3"])
        try await rig.downloader.log.waitForCalls(1)
        rig.store.setFreeBytes(0)
        rig.downloader.release(first)
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .ready)
        #expect(rig.entry("t2")?.status == .failed)
        #expect(rig.entry("t3")?.status == .failed)
        #expect(rig.failures.records.map(\.failure) == [.storageFull, .storageFull])
        #expect(rig.failures.records.map(\.willRetry) == [false, false])
        #expect(rig.audioFiles == ["t1.m4a"])
    }

    @Test("a track the server no longer has fails at once, and can be pinned again")
    func notFound() async throws {
        let rig = await Rig().signedIn()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.fail(.status(404))])
        rig.service.pin("t1")
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .failed)
        #expect(await rig.downloader.log.calls.count == 1)
        #expect(rig.failures.records == [.init(id: "t1", failure: .notFound, willRetry: false)])
        #expect(rig.audioFiles.isEmpty)

        #expect(rig.service.pin("t1") == .accepted)
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .ready)
    }

    @Test("a refused url request fails without a retry when retrying cannot help")
    func requestRefused() async throws {
        let rig = await Rig().signedIn()
        rig.urls.failNext("t1", with: [.refused(.notFound)])
        rig.service.pin("t1")
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .failed)
        #expect(rig.urls.requested == ["t1"])
        #expect(await rig.downloader.log.calls.isEmpty)
    }

    @Test("a dropped connection is tried again after one second, then the file arrives")
    func retriesAfterTransportFailure() async throws {
        let rig = await Rig().signedIn()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.fail(.transport), .succeed(Data("whole".utf8))])
        rig.service.pin("t1")
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(1)])
        #expect(rig.entry("t1")?.status == .downloading)
        #expect(rig.audioFiles.isEmpty)
        rig.clock.advance(by: 1)
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .ready)
        #expect(rig.entry("t1")?.bytes == 5)
        #expect(rig.failures.records == [.init(id: "t1", failure: .network, willRetry: true)])
    }

    @Test("a track is given up after three tries, waiting longer each time")
    func givesUpAfterThree() async throws {
        let rig = await Rig().signedIn()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.fail(.transport), .fail(.timedOut), .fail(.transport)])
        rig.service.pin("t1")
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(1)])
        rig.clock.advance(by: 1)
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(3)])
        rig.clock.advance(by: 2)
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .failed)
        #expect(await rig.downloader.log.calls.count == 3)
        #expect(rig.failures.records.map(\.willRetry) == [true, true, false])
        #expect(rig.audioFiles.isEmpty)
    }

    @Test("an expired link is dropped and a fresh one is asked for")
    func expiredLink() async throws {
        let rig = await Rig().signedIn()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.fail(.status(403))])
        rig.service.pin("t1")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 1)
        try await rig.settle()
        #expect(rig.urls.forgotten == ["t1"])
        #expect(rig.urls.requested == ["t1", "t1"])
        #expect(rig.entry("t1")?.status == .ready)
    }

    @Test("a url request that fails for lack of a network is tried again")
    func requestRetried() async throws {
        let rig = await Rig().signedIn()
        rig.urls.failNext("t1", with: [.offline])
        rig.service.pin("t1")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 1)
        try await rig.settle()
        #expect(rig.urls.requested == ["t1", "t1"])
        #expect(rig.entry("t1")?.status == .ready)
    }

    @Test("a track unpinned while it downloads stops, and leaves no file")
    func unpinWhileDownloading() async throws {
        let rig = await Rig().signedIn()
        rig.downloader.script(FakePinnedAudioURLs.url(for: "t1"), [.hold])
        rig.service.pin("t1")
        try await rig.downloader.log.waitForCalls(1)
        #expect(rig.service.unpin("t1"))
        try await rig.settle()
        #expect(rig.entry("t1") == nil)
        #expect(rig.audioFiles.isEmpty)
        #expect(rig.service.localURL(for: "t1") == nil)
    }

    @Test("unpinning a ready track deletes its file")
    func unpinReady() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        #expect(rig.service.unpin("t1"))
        #expect(rig.entry("t1") == nil)
        #expect(rig.audioFiles.isEmpty)
    }

    @Test("a file that cannot be deleted keeps its pin, since it still plays")
    func unpinFails() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        rig.store.failDeleting(["t1.m4a"])
        #expect(!rig.service.unpin("t1"))
        #expect(rig.entry("t1")?.status == .ready)
        #expect(rig.service.localURL(for: "t1") != nil)
    }

    @Test("many pins are removed in chunks and the result counts what failed")
    func unpinMany() async throws {
        let rig = await Rig().signedIn()
        let ids = (0..<130).map { "t\($0)" }
        rig.service.pinMany(ids)
        try await rig.settle()
        rig.store.failDeleting(["t5.m4a"])
        let result = await rig.service.unpinMany(ids + ["t0"])
        #expect(result == UnpinBatchResult(requested: 130, failed: 1))
        #expect(rig.service.entries.keys.sorted() == ["t5"])
        #expect(rig.audioFiles == ["t5.m4a"])
    }

}
