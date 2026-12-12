import AltuneOffline
import AltuneOfflineTesting
import AltuneShared
import Foundation
import Testing

@MainActor
private final class Settled {
    private(set) var all: [SaveSettlement] = []

    func add(_ settlement: SaveSettlement) {
        all.append(settlement)
    }
}

@MainActor
private final class Removed {
    private(set) var ids: [String] = []

    func add(_ id: String) {
        ids.append(id)
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SettlementTests {
    private static func make() async -> (Rig, Settled) {
        let rig = await Rig().signedIn()
        let settled = Settled()
        rig.service.onSettled = { settled.add($0) }
        return (rig, settled)
    }

    @Test("a song that downloads settles as ready after one attempt, with its size")
    func ready() async throws {
        let (rig, settled) = await Self.make()
        rig.service.pin("t1")
        try await rig.settle()

        #expect(
            settled.all == [
                SaveSettlement(
                    trackID: "t1", attempts: 1, failure: nil,
                    bytes: Int64(FakeAudioDownloader.audio.count))
            ])
    }

    @Test("a song that fails once and then arrives counts both attempts")
    func retried() async throws {
        let (rig, settled) = await Self.make()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.fail(.transport), .succeed(Data("whole".utf8))])
        rig.service.pin("t1")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 1)
        try await rig.settle()

        #expect(settled.all.map(\.attempts) == [2])
        #expect(settled.all.first?.ready == true)
    }

    @Test("a song that is given up on settles with the last failure and every attempt")
    func givenUp() async throws {
        let (rig, settled) = await Self.make()
        let url = FakePinnedAudioURLs.url(for: "t1")
        rig.downloader.script(url, [.fail(.status(404))])
        rig.service.pin("t1")
        try await rig.settle()

        #expect(settled.all.map(\.failure) == [.notFound])
        #expect(settled.all.map(\.attempts) == [1])
        #expect(settled.all.first?.ready == false)
    }

    @Test("an unpinned song and every song on sign-out are told as removed")
    func removed() async throws {
        let (rig, _) = await Self.make()
        let seen = Removed()
        rig.service.onRemoved = { seen.add($0) }
        rig.service.pinMany(["t1", "t2", "t3"])
        try await rig.settle()

        rig.service.unpin("t1")
        #expect(seen.ids == ["t1"])

        await rig.service.signOut()
        #expect(Set(seen.ids) == ["t1", "t2", "t3"])
    }

    @Test("a batch names the songs it queued")
    func queuedIDs() async throws {
        let (rig, _) = await Self.make()
        let result = rig.service.pinMany(["t1", "t1", "t2"])

        #expect(result.queuedIDs == ["t1", "t2"])
        try await rig.settle()
    }

    @Test("verify finds saved songs intact, then notices a missing file and a wrong size")
    func verify() async throws {
        let (rig, _) = await Self.make()
        rig.service.pinMany(["t1", "t2"])
        try await rig.settle()
        #expect(rig.service.verify() == VerifyReport(checked: 2, failure: nil))

        try rig.store.write(Data("x".utf8), "offline-audio", "t1.m4a")
        #expect(rig.service.verify() == VerifyReport(checked: 2, failure: .sizeMismatch))

        try rig.store.delete("offline-audio", "t2.m4a")
        #expect(rig.service.verify().failure == .fileMissing)
    }

    @Test("verify of nothing saved is intact")
    func verifyEmpty() async {
        let (rig, _) = await Self.make()

        #expect(rig.service.verify() == VerifyReport(checked: 0, failure: nil))
    }
}
