import AltuneOffline
import AltuneOfflineTesting
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct OwnershipTests {
    @Test("signing out removes every file, the index and every pin")
    func signOutWipes() async throws {
        let rig = await Rig().signedIn()
        rig.service.pinMany(["t1", "t2"])
        try await rig.settle()
        #expect(rig.audioFiles.count == 2)
        #expect(rig.store.names(in: "offline") == ["pinned.json"])

        #expect(await rig.service.signOut() == .allRemoved)
        #expect(rig.audioFiles.isEmpty)
        #expect(rig.store.names(in: "offline").isEmpty)
        #expect(rig.service.entries.isEmpty)
        #expect(rig.service.localURL(for: "t1") == nil)
        #expect(!rig.service.isSignedIn)
        #expect(rig.urls.clearCount == 1)
        #expect(rig.service.pin("t3") == .notSignedIn)
    }

    @Test("signing out stops the downloads in flight and leaves no half file")
    func signOutStopsDownloads() async throws {
        let rig = await Rig().signedIn()
        for id in ["t1", "t2", "t3"] {
            rig.downloader.script(FakePinnedAudioURLs.url(for: id), [.hold])
        }
        rig.service.pinMany(["t1", "t2", "t3"])
        try await rig.downloader.log.waitForCalls(2)

        #expect(await rig.service.signOut() == .allRemoved)
        #expect(rig.audioFiles.isEmpty)
        #expect(rig.service.entries.isEmpty)
        // The third was queued, and never starts for the person who left.
        #expect(await rig.downloader.log.calls.count == 2)
    }

    @Test("a download that finishes after sign-out is not kept")
    func lateFinishAfterSignOut() async throws {
        let rig = await Rig().signedIn()
        rig.downloader.script(FakePinnedAudioURLs.url(for: "t1"), [.hold])
        rig.service.pin("t1")
        try await rig.downloader.log.waitForCalls(1)
        await rig.service.signOut()
        rig.downloader.release(FakePinnedAudioURLs.url(for: "t1"))
        try await rig.settle()
        #expect(rig.audioFiles.isEmpty)
        #expect(rig.service.entries.isEmpty)
    }

    @Test("the same person signing in again after a restart keeps their pins")
    func samePersonKeepsPins() async throws {
        let first = await Rig().signedIn("user-1")
        first.service.pin("t1")
        try await first.settle()

        let second = await first.relaunched().signedIn("user-1")
        #expect(second.entry("t1")?.status == .ready)
        #expect(second.service.localURL(for: "t1") != nil)
        #expect(await second.downloader.log.calls.isEmpty)
    }

    @Test("another person signing in finds nothing of the last person's")
    func anotherPersonFindsNothing() async throws {
        let first = await Rig().signedIn("user-1")
        first.service.pinMany(["t1", "t2"])
        try await first.settle()

        // The app was killed before it could sign the first person out.
        let second = await first.relaunched().signedIn("user-2")
        #expect(second.service.entries.isEmpty)
        #expect(second.audioFiles.isEmpty)
        #expect(second.service.localURL(for: "t1") == nil)

        second.service.pin("t1")
        try await second.settle()
        #expect(second.entry("t1")?.status == .ready)
    }

    @Test("signing in as someone else while signed in signs the first person out")
    func switchPerson() async throws {
        let rig = await Rig().signedIn("user-1")
        rig.service.pin("t1")
        try await rig.settle()
        await rig.service.signIn(userID: "user-2")
        #expect(rig.service.entries.isEmpty)
        #expect(rig.audioFiles.isEmpty)
        #expect(rig.urls.clearCount == 1)
        #expect(rig.service.localURL(for: "t1") == nil)
    }

    @Test("nothing plays from disk until someone signs in")
    func noPlayBeforeSignIn() async throws {
        let first = await Rig().signedIn()
        first.service.pin("t1")
        try await first.settle()
        let second = first.relaunched()
        #expect(second.service.localURL(for: "t1") == nil)
        #expect(second.service.entries.isEmpty)
    }

    @Test(
        "a file that cannot be deleted at sign-out never plays and is removed at the next sign-in")
    func partialWipe() async throws {
        let first = await Rig().signedIn("user-1")
        first.service.pinMany(["t1", "t2"])
        try await first.settle()
        first.store.failDeleting(["t1.m4a"])

        #expect(await first.service.signOut() == .partial)
        #expect(first.audioFiles == ["t1.m4a"])
        #expect(first.service.localURL(for: "t1") == nil)
        #expect(first.service.entries.isEmpty)

        first.store.failDeleting([])
        // Even the same person starts clean: no index says whose the leftover file is.
        let next = await first.relaunched().signedIn("user-1")
        #expect(next.audioFiles.isEmpty)
        #expect(next.service.entries.isEmpty)
    }

    @Test("an unreadable index is not trusted: the folder is wiped")
    func unreadableIndex() async throws {
        let first = await Rig().signedIn()
        first.service.pin("t1")
        try await first.settle()
        try first.store.write(Data("{ not an index".utf8), "offline", "pinned.json")

        let next = await first.relaunched().signedIn()
        #expect(next.service.entries.isEmpty)
        #expect(next.audioFiles.isEmpty)
    }

    @Test("removing every pin keeps the person signed in, and reports files it could not delete")
    func unpinAll() async throws {
        let rig = await Rig().signedIn()
        rig.service.pinMany(["t1", "t2"])
        try await rig.settle()
        rig.store.failDeleting(["t2.m4a"])

        #expect(await rig.service.unpinAll() == .partial)
        #expect(rig.service.entries.keys.sorted() == ["t2"])
        #expect(rig.service.isSignedIn)

        rig.store.failDeleting([])
        #expect(await rig.service.unpinAll() == .allRemoved)
        #expect(rig.service.entries.isEmpty)
        #expect(rig.audioFiles.isEmpty)
    }
}
