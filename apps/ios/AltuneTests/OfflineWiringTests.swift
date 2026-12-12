import AltuneAuth
import AltuneAuthTesting
import AltuneLibrary
import AltuneOffline
import AltuneOfflineTesting
import Foundation
import Testing

@testable import Altune

@MainActor
struct OfflineWiringTests {
    private static let user = AuthUser(id: "u-1", email: "a@altune.test")

    @MainActor
    private struct Rig {
        let store = InMemoryFileStore()
        let downloader = FakeAudioDownloader()
        let urls = FakePinnedAudioURLs()
        let controls: OfflineControls
        let session: OfflineSession

        init(limits: OfflineLimits = .standard) {
            let service = OfflineService(
                store: store, urls: urls, downloader: downloader,
                clock: ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000)),
                random: { 0 }, limits: limits)
            controls = OfflineControls(service: service)
            session = OfflineSession(service: service)
        }

        var service: OfflineService { controls.service }

        func signedIn() async -> Rig {
            session.phaseChanged(to: .signedIn(OfflineWiringTests.user))
            await session.untilSettled()
            return self
        }
    }

    private func waitUntil(_ condition: @MainActor () -> Bool) async throws {
        for _ in 0..<200 where !condition() {
            try await Task.sleep(for: .milliseconds(50))
        }
        #expect(condition())
    }

    @Test("the Application Support store keeps the file store contract")
    func applicationSupportKeepsTheContract() throws {
        var folders: [String] = []
        defer { folders.forEach(Self.removeFolder) }
        try FileStoreContract.verify {
            let folder = "offline-tests-\(UUID().uuidString)"
            folders.append(folder)
            return try DiskFileStore.applicationSupport(folder: folder)
        }
    }

    @Test("downloads live in Application Support, outside the caches and the backup")
    func applicationSupportLocation() throws {
        let folder = "offline-tests-\(UUID().uuidString)"
        defer { Self.removeFolder(folder) }
        let store = try DiskFileStore.applicationSupport(folder: folder)
        try store.write(Data("x".utf8), "offline-audio", "t1.m4a")
        let file = try #require(store.location("offline-audio", "t1.m4a")).resolvingSymlinksInPath()
        let support = try Self.directory(.applicationSupportDirectory)
        let caches = try Self.directory(.cachesDirectory)
        #expect(file.path.hasPrefix(support.path + "/"))
        #expect(!file.path.hasPrefix(caches.path + "/"))
        let root = file.deletingLastPathComponent().deletingLastPathComponent()
        let values = try root.resourceValues(forKeys: [.isExcludedFromBackupKey])
        #expect(values.isExcludedFromBackup == true)
    }

    @Test("the first sign-in of a launch reports the saved check once")
    func reportsSavedCheckOnce() async {
        let rig = Rig()
        var checks: [SavedCheck] = []
        rig.session.onChecked = { checks.append($0) }

        rig.session.phaseChanged(to: .signedIn(Self.user))
        await rig.session.untilSettled()
        rig.session.phaseChanged(to: .signedOut)
        rig.session.phaseChanged(to: .signedIn(Self.user))
        await rig.session.untilSettled()

        #expect(checks.count == 1)
        #expect(checks.first?.verification.intact == true)
    }

    @Test("signing in keeps the downloads, and signing out removes every file")
    func signOutWipes() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        await rig.service.untilIdle()
        #expect(rig.service.entries["t1"]?.status == .ready)
        #expect(rig.store.names(in: "offline-audio") == ["t1.m4a"])

        rig.session.phaseChanged(to: .signedOut)
        await rig.session.untilSettled()

        #expect(rig.store.names(in: "offline-audio").isEmpty)
        #expect(rig.service.entries.isEmpty)
        #expect(!rig.service.isSignedIn)
        #expect(rig.service.localURL(for: "t1") == nil)
    }

    @Test("a sign-out straight after a sign-in still ends signed out")
    func phasesRunInOrder() async {
        let rig = Rig()
        rig.session.phaseChanged(to: .signedIn(Self.user))
        rig.session.phaseChanged(to: .signedOut)
        await rig.session.untilSettled()
        #expect(!rig.service.isSignedIn)
    }

    @Test("a session that is restoring or unreachable leaves the downloads alone")
    func restoringKeepsDownloads() async {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        await rig.service.untilIdle()

        rig.session.phaseChanged(to: .restoring)
        rig.session.phaseChanged(to: .unavailable(message: "offline"))
        await rig.session.untilSettled()

        #expect(rig.service.isSignedIn)
        #expect(rig.service.entries["t1"]?.status == .ready)
    }

    @Test("a replaced audio is downloaded again and the new version is kept")
    func audioReplacedFetchesAgain() async {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        await rig.service.untilIdle()
        #expect(rig.service.entries["t1"]?.version == "v1")

        rig.urls.setVersion("v2", for: "t1")
        rig.session.audioReplaced(trackID: "t1")
        await rig.service.untilIdle()

        #expect(rig.service.entries["t1"]?.status == .ready)
        #expect(rig.service.entries["t1"]?.version == "v2")
        #expect(await rig.downloader.log.calls.count == 2)
    }

    @Test("a replaced audio of a track that is not saved saves nothing")
    func audioReplacedForAStranger() async {
        let rig = await Rig().signedIn()
        rig.session.audioReplaced(trackID: "t9")
        await rig.service.untilIdle()
        #expect(rig.service.entries.isEmpty)
    }

    @Test("a track menu item saves, cancels or removes by the track's state")
    func toggleFollowsState() async {
        let rig = await Rig().signedIn()
        #expect(rig.controls.display(for: "t1").menuLabel == "Save offline")
        rig.controls.toggle("t1")
        #expect(rig.controls.display(for: "t1").menuLabel == "Cancel saving offline")
        await rig.service.untilIdle()
        #expect(rig.controls.display(for: "t1").menuLabel == "Remove from offline")
        rig.controls.toggle("t1")
        #expect(rig.service.entries["t1"] == nil)
        #expect(rig.controls.alert == nil)
    }

    @Test("a full store refuses the save and says so")
    func storageFullAlert() async {
        let rig = await Rig(limits: OfflineLimits(maxPinnedBytes: 0)).signedIn()
        rig.controls.toggle("t1")
        #expect(rig.controls.alert == .storageFull)
        #expect(rig.service.entries.isEmpty)
        rig.controls.save(["t1", "t2"])
        #expect(rig.controls.alert == .storageFull)
    }

    @Test("only ready tracks of a group can be saved")
    func eligibilitySkipsTracksStillAcquiring() async {
        let rig = await Rig().signedIn()
        let tracks = [
            LibraryEntry(id: "t1", title: "A", artist: "X", status: .ready),
            LibraryEntry(id: "t2", title: "B", artist: "X", status: .pending),
            LibraryEntry(id: "t3", title: "C", artist: "X", status: .failed),
        ]
        let eligibility = rig.controls.eligibility(of: tracks)
        #expect(eligibility.downloadableIDs == ["t1"])
        #expect(eligibility.groupAction.label == "Save all offline (1)")
        await rig.controls.apply(eligibility)
        await rig.service.untilIdle()
        #expect(rig.service.entries.keys.sorted() == ["t1"])
        let saved = rig.controls.eligibility(of: tracks)
        #expect(saved.groupAction.label == "Remove all from offline")
        await rig.controls.apply(saved)
        #expect(rig.service.entries.isEmpty)
    }

    @Test("the offline row counts saved tracks and the bytes on disk")
    func statsFollowTheFiles() async {
        let rig = await Rig().signedIn()
        #expect(rig.controls.stats.usageLabel == "Nothing saved offline on this device")
        rig.controls.save(["t1", "t2"])
        await rig.service.untilIdle()
        rig.controls.refreshBytes()
        #expect(rig.controls.stats.usageLabel == "2 songs")
        #expect(rig.controls.stats.bytes == Int64(FakeAudioDownloader.audio.count * 2))
    }

    @Test("removing all downloads empties the card and keeps the person signed in")
    func removeAll() async {
        let rig = await Rig().signedIn()
        rig.controls.save(["t1"])
        await rig.service.untilIdle()
        rig.controls.refreshBytes()

        await rig.controls.removeAll()

        #expect(rig.controls.lastRemoval == .allRemoved)
        #expect(rig.controls.stats.usage == .none)
        #expect(rig.service.isSignedIn)
        #expect(!rig.controls.isRemoving)
    }

    @Test("a file that will not delete is reported and still counted")
    func removeAllPartial() async {
        let rig = await Rig().signedIn()
        rig.controls.save(["t1"])
        await rig.service.untilIdle()
        rig.store.failDeleting(["t1.m4a"])

        await rig.controls.removeAll()

        #expect(rig.controls.lastRemoval == .partial)
        #expect(rig.controls.stats.usage != .none)
    }

    @Test("the mixed fixture shows a saved, a downloading and a failed track")
    func mixedFixture() async throws {
        let controls = try #require(
            FixtureOffline.makeControls(environment: [FixtureOffline.sceneVariable: "mixed"]))
        try await waitUntil {
            controls.service.entries.mapValues(\.status) == FixtureOffline.mixedStatuses
        }
    }

    @Test("the off fixture has no offline downloads at all")
    func offFixture() {
        let off = [FixtureOffline.sceneVariable: "off"]
        #expect(FixtureOffline.makeControls(environment: off) == nil)
    }

    private static func directory(_ kind: FileManager.SearchPathDirectory) throws -> URL {
        let url = try FileManager.default.url(
            for: kind, in: .userDomainMask, appropriateFor: nil, create: false)
        return url.resolvingSymlinksInPath()
    }

    private static func removeFolder(_ folder: String) {
        guard let support = try? directory(.applicationSupportDirectory) else { return }
        try? FileManager.default.removeItem(at: support.appendingPathComponent(folder))
    }
}
