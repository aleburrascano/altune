import AltuneDownloadTesting
import AltuneNetworking
import AltuneShared
import Testing

@MainActor
@Suite(.serialized, .timeLimit(.minutes(1)))
struct LiveDownloadsTests {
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
        let frame = try StreamServer.startedFrame(title: "First Light")

        #expect(await afterOneChange(.open(text: frame)) == ["First Light"])

        let asked = try #require(StreamServer.requests.first)
        #expect(asked.url?.path == "/v1/events")
        #expect(asked.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
    }
}
