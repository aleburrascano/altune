import AltuneDownloadTesting
import AltuneNetworking
import AltuneShared
import Testing

@MainActor
@Suite(.serialized, .timeLimit(.minutes(1)))
struct LiveDownloadsTests {
    private static let started = """
        id: evt-7
        event: track_acquisition_started
        data: {"track_id":"t1","title":"First Light","artist":"Ada Artist"}


        """

    private func afterOneChange(_ reply: StreamServer.Reply) async -> [String?] {
        let (changes, change) = AsyncStream<Void>.makeStream()
        let downloads = StreamServer.downloads(
            replying: reply, transport: AuthTransport.makeTransport(), clock: SystemWallClock(),
            onStateShown: { change.yield() })
        defer { downloads.disconnect() }
        downloads.connect()
        var next = changes.makeAsyncIterator()
        await next.next()
        return downloads.state.items.map(\.names.title)
    }

    @Test("the wired service follows a real stream as the signed-in person")
    func followsTheStream() async throws {
        #expect(await afterOneChange(.open(text: Self.started)) == ["First Light"])

        let asked = try #require(StreamServer.requests.first)
        #expect(asked.url?.path == "/v1/events")
        #expect(asked.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
    }
}
