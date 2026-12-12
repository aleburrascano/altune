import AltuneOffline
import AltuneOfflineTesting
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct ReconcileTests {
    @Test("pins that were waiting when the app closed download again at the next launch")
    func resumesWaitingPins() async throws {
        let first = await Rig().signedIn()
        for id in ["t1", "t2"] {
            first.downloader.script(FakePinnedAudioURLs.url(for: id), [.hold])
        }
        first.service.pinMany(["t1", "t2", "t3"])
        try await first.downloader.log.waitForCalls(2)
        let second = await first.relaunched().signedIn()
        try await second.settle()
        #expect(["t1", "t2", "t3"].allSatisfy { second.entry($0)?.status == .ready })
        #expect(second.audioFiles == ["t1.m4a", "t2.m4a", "t3.m4a"])
        await first.service.signOut()
    }

    @Test("a file with no pin, and a half file nobody is writing, are removed")
    func removesStrays() async throws {
        let first = await Rig().signedIn()
        first.service.pin("t1")
        try await first.settle()
        try first.store.write(Data("x".utf8), "offline-audio", "orphan.m4a")
        try first.store.write(Data("x".utf8), "offline-audio", "t9.m4a.tmp")
        try first.store.write(Data("x".utf8), "offline-audio", "notes.txt.bak")

        let second = await first.relaunched().signedIn()
        #expect(second.audioFiles == ["t1.m4a"])
        #expect(second.entry("t1")?.status == .ready)
    }

    @Test("a pin whose file is gone is dropped")
    func dropsMissingFile() async throws {
        let first = await Rig().signedIn()
        first.service.pinMany(["t1", "t2"])
        try await first.settle()
        try first.store.delete("offline-audio", "t1.m4a")

        let second = await first.relaunched().signedIn()
        #expect(second.entry("t1") == nil)
        #expect(second.entry("t2")?.status == .ready)
    }

    @Test("the check at sign-in counts the ready songs whose file is gone or the wrong size")
    func verifiesReadySongs() async throws {
        let first = await Rig().signedIn()
        first.service.pinMany(["t1", "t2", "t3"])
        try await first.settle()
        try first.store.delete("offline-audio", "t1.m4a")
        try first.store.write(Data("longer than before".utf8), "offline-audio", "t2.m4a")

        let second = await first.relaunched().signedIn()
        let check = try #require(second.service.verification)

        #expect(check.checked == 3)
        #expect(check.missing == 1)
        #expect(check.sizeMismatched == 1)
        #expect(!check.intact)
        #expect(check.firstFailure == .fileMissing)
        #expect(check.errorPct > 66 && check.errorPct < 67)
        #expect(second.service.indexLoadMs != nil)
    }

    @Test("a check with every file in place is intact")
    func verifiesIntact() async throws {
        let first = await Rig().signedIn()
        first.service.pin("t1")
        try await first.settle()

        let second = await first.relaunched().signedIn()
        let check = try #require(second.service.verification)

        #expect(check.checked == 1)
        #expect(check.intact)
        #expect(check.firstFailure == nil)
        #expect(check.errorPct == 0)
    }

    @Test("a whole file whose pin was still waiting counts as downloaded")
    func adoptsWholeFile() async throws {
        let first = await Rig().signedIn()
        first.downloader.script(FakePinnedAudioURLs.url(for: "t1"), [.hold])
        first.service.pin("t1")
        try await first.downloader.log.waitForCalls(1)
        try first.store.write(Data("whole".utf8), "offline-audio", "t1.m4a")

        let second = await first.relaunched().signedIn()
        #expect(second.entry("t1")?.status == .ready)
        #expect(second.entry("t1")?.bytes == 5)
        #expect(await second.downloader.log.calls.isEmpty)
        await first.service.signOut()
    }

    @Test("a failed pin stays failed across a restart and is not retried by itself")
    func failedStaysFailed() async throws {
        let first = await Rig().signedIn()
        first.downloader.script(FakePinnedAudioURLs.url(for: "t1"), [.fail(.status(404))])
        first.service.pin("t1")
        try await first.settle()

        let second = await first.relaunched().signedIn()
        #expect(second.entry("t1")?.status == .failed)
        #expect(await second.downloader.log.calls.isEmpty)
    }

    @Test("reconciling while a download runs keeps that download")
    func reconcileDuringDownload() async throws {
        let rig = await Rig().signedIn()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.hold])
        rig.service.pin("t1")
        try await rig.downloader.log.waitForCalls(1)
        rig.service.reconcile()
        #expect(rig.entry("t1")?.status == .downloading)
        rig.downloader.release(url)
        try await rig.settle()
        #expect(rig.entry("t1")?.status == .ready)
        #expect(await rig.downloader.log.calls.count == 1)
    }

    @Test("an index that cannot be saved is reported and the pins still work")
    func indexSaveFailure() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        #expect(!rig.service.indexSaveFailed)
        rig.store.failWriting(in: ["offline"])
        rig.service.pin("t2")
        #expect(rig.service.indexSaveFailed)
        rig.store.failWriting(in: [])
        try await rig.settle()
        #expect(!rig.service.indexSaveFailed)
        #expect(rig.entry("t2")?.status == .ready)
    }
}
