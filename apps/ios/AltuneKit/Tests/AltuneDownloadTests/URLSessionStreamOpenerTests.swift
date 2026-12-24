#if !canImport(FoundationNetworking)

    import AltuneDownloadTesting
    import AltuneShared
    import Testing

    @MainActor
    @Suite(
        "The fake and the real stream opener answer alike", .serialized, .timeLimit(.minutes(1)))
    struct URLSessionStreamOpenerTests {
        @Test("an accepted stream hands over its text")
        func accepted() async {
            let fake = FakeOpener()
            async let faked = StreamServer.answer(of: fake)
            await eventually { fake.streams.count == 1 }
            fake.push("id: 1\n")

            #expect(await faked == .text("id: 1\n"))
            #expect(await StreamServer.answer(replying: .open(text: "id: 1\n")) == .text("id: 1\n"))
        }

        @Test("a refusal keeps its status and how long to wait")
        func refused() async {
            let fake = FakeOpener(.refused(status: 429, retryAfter: "7"))
            let real = StreamServer.Reply.refused(status: 429, headers: ["Retry-After": "7"])

            #expect(await StreamServer.answer(of: fake) == .refused(status: 429, retryAfter: "7"))
            #expect(
                await StreamServer.answer(replying: real) == .refused(status: 429, retryAfter: "7"))
        }

        @Test("a phone without a network fails as offline")
        func offline() async {
            let fake = FakeOpener(.fails(.offline))
            let real = StreamServer.Reply.fails(.notConnectedToInternet)

            #expect(await StreamServer.answer(of: fake) == .failed(.offline))
            #expect(await StreamServer.answer(replying: real) == .failed(.offline))
        }
    }

#endif
