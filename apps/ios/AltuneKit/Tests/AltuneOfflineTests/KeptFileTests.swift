import AltuneOffline
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct KeptFileTests {
    @Test("an audio file the server replaced is fetched again and not played meanwhile")
    func staleVersion() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        #expect(rig.service.localURL(for: "t1", expectedVersion: "v1") != nil)
        rig.urls.setVersion("v2", for: "t1")
        #expect(rig.service.localURL(for: "t1", expectedVersion: "v2") == nil)
        try await rig.settle()
        #expect(rig.entry("t1")?.version == "v2")
        #expect(rig.service.localURL(for: "t1", expectedVersion: "v2") != nil)
    }

    @Test("repinning a track that is not pinned does nothing")
    func repinUnpinned() async throws {
        let rig = await Rig().signedIn()
        rig.service.repinIfPinned("t1")
        #expect(rig.service.entries.isEmpty)
    }

    @Test("a file the player could not play is removed and the track fails")
    func unplayable() async throws {
        let rig = await Rig().signedIn()
        rig.service.pin("t1")
        try await rig.settle()
        rig.service.markUnplayable(trackID: "t1")
        #expect(rig.service.localURL(for: "t1") == nil)
        #expect(rig.entry("t1")?.status == .failed)
        #expect(rig.audioFiles.isEmpty)
    }
}
