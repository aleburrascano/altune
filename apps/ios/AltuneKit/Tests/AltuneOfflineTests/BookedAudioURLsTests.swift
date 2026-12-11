import AltuneAuthTesting
import AltuneOffline
import AltuneOfflineTesting
import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct BookedAudioURLsTests {
    nonisolated private static let start = Date(timeIntervalSince1970: 1_800_000_000)

    private func booked(_ server: FakeAudioURLServer) -> BookedAudioURLs {
        let book = AudioURLBook(
            server: server, clock: ManualWallClock(start: Self.start), timers: ManualTime())
        return BookedAudioURLs(dedicatedBook: book)
    }

    @Test("the link carries the url and the version the server named")
    func linkHasVersion() async throws {
        let server = FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600))
        await server.onResolve { ids in
            .success(
                AudioURLBatch(
                    urls: ids.map {
                        AudioURL(
                            trackID: $0,
                            url: FakePinnedAudioURLs.url(for: $0),
                            expiresAt: Self.start.addingTimeInterval(3_600),
                            version: "v7")
                    }, prefetchEnabled: true))
        }
        let link = try await booked(server).link(for: "t1")
        #expect(link == PinnedAudioLink(url: FakePinnedAudioURLs.url(for: "t1"), version: "v7"))
    }

    @Test("a forgotten link is asked for again, and a held one is not")
    func forgetAsksAgain() async throws {
        let server = FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600))
        let urls = booked(server)
        _ = try await urls.link(for: "t1")
        _ = try await urls.link(for: "t1")
        #expect(await server.log.calls == [["t1"]])
        urls.forget(trackID: "t1")
        _ = try await urls.link(for: "t1")
        #expect(await server.log.calls == [["t1"], ["t1"]])
    }

    @Test("a replaced audio is asked for again, not taken from the held link")
    func replacedAudioAsksAgain() async throws {
        let server = FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600))
        let store = InMemoryFileStore()
        let downloader = FakeAudioDownloader()
        let service = OfflineService(
            store: store, urls: booked(server), downloader: downloader,
            clock: ManualWallClock(start: Self.start), random: { 0 })
        await service.signIn(userID: "user-1")
        service.pin("t1")
        await service.untilIdle()
        #expect(await server.log.calls == [["t1"]])

        service.repinIfPinned("t1")
        await service.untilIdle()

        #expect(await server.log.calls == [["t1"], ["t1"]])
        #expect(service.entries["t1"]?.status == .ready)
    }

    @Test("clearing drops every held link")
    func clearAsksAgain() async throws {
        let server = FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600))
        let urls = booked(server)
        _ = try await urls.link(for: "t1")
        urls.clear()
        _ = try await urls.link(for: "t1")
        #expect(await server.log.calls.count == 2)
    }

    @Test("a failure of the server comes through unchanged")
    func failure() async throws {
        let server = FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600))
        await server.onResolve { _ in .failure(.offline) }
        await #expect(throws: RequestFailure.offline) { try await booked(server).link(for: "t1") }
    }
}
