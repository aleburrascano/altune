import AltuneDownloadTesting
import AltuneNetworking
import Testing

@MainActor
@Suite(.serialized, .timeLimit(.minutes(1)))
struct LiveDownloadsTests {
    private func titles(afterOneChangeFrom reply: StreamServer.Reply) async -> [String?] {
        let (changes, change) = AsyncStream<Void>.makeStream()
        let downloads = StreamServer.downloads(
            replying: reply, transport: AuthTransport.makeTransport(),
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

        #expect(await titles(afterOneChangeFrom: .open(text: frame)) == ["First Light"])

        let asked = try #require(StreamServer.requests.first)
        #expect(asked.url?.path == "/v1/events")
        #expect(asked.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
    }

    @Test("the real opener gives the server's answer, or says why there is none")
    func answers() async {
        let refusal = StreamServer.Reply.refused(status: 429, headers: ["Retry-After": "7"])

        #expect(await StreamServer.answer(replying: .open(text: "id: 1\n")) == .text("id: 1\n"))
        #expect(
            await StreamServer.answer(replying: refusal) == .refused(status: 429, retryAfter: "7"))
        #expect(
            await StreamServer.answer(replying: .fails(.notConnectedToInternet))
                == .failed(.offline))
        #expect(
            await StreamServer.answer(replying: .open(text: ""), token: nil)
                == .refused(status: 401, retryAfter: nil))
        #expect(StreamServer.requests.isEmpty)
    }
}
