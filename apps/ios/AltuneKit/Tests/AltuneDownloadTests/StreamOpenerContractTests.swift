#if !canImport(FoundationNetworking)

    import AltuneDownload
    import AltuneShared
    import Foundation
    import Testing

    @MainActor
    @Suite(
        "The fake and the real stream opener answer alike", .serialized, .timeLimit(.minutes(1)))
    struct StreamOpenerContractTests {
        enum Kind: CaseIterable {
            case fake
            case real
        }

        private func open(
            _ kind: Kind, _ step: FakeOpener.Step, _ reply: StreamServer.Reply
        ) async throws -> StreamOpening {
            let opener: any StreamOpener
            switch kind {
            case .fake: opener = FakeOpener(step)
            case .real: opener = StreamServer.opener(replying: reply)
            }
            return try await opener.open(StreamRequest(lastEventID: .none))
        }

        @Test("an accepted stream hands over its text", arguments: Kind.allCases)
        func accepted(kind: Kind) async throws {
            let opener: any StreamOpener
            let fake = FakeOpener()
            switch kind {
            case .fake: opener = fake
            case .real: opener = StreamServer.opener(replying: .open(text: "id: 1\n"))
            }

            let opening = try await opener.open(StreamRequest(lastEventID: .none))
            if kind == .fake { fake.push("id: 1\n") }

            guard case .open(let chunks) = opening else {
                Issue.record("the stream was refused")
                return
            }
            var texts = chunks.makeAsyncIterator()
            let text = try await texts.next()
            #expect(text == "id: 1\n")
        }

        @Test("a refusal keeps its status and how long to wait", arguments: Kind.allCases)
        func refused(kind: Kind) async throws {
            let opening = try await open(
                kind, .refused(status: 429, retryAfter: "7"),
                .refused(status: 429, headers: ["Retry-After": "7"]))

            guard case .refused(let status, let retryAfter) = opening else {
                Issue.record("the stream was opened")
                return
            }
            #expect(status == 429)
            #expect(retryAfter == "7")
        }

        @Test("a phone without a network fails as offline", arguments: Kind.allCases)
        func offline(kind: Kind) async {
            await #expect(throws: RequestFailure.offline) {
                _ = try await open(kind, .fails(.offline), .fails(.notConnectedToInternet))
            }
        }

        @Test("without a signed-in person it refuses, and asks the server nothing")
        func signedOut() async throws {
            let opener = StreamServer.opener(replying: .open(text: ""), token: nil)

            let opening = try await opener.open(StreamRequest(lastEventID: .none))

            guard case .refused(let status, _) = opening else {
                Issue.record("the stream was opened")
                return
            }
            #expect(status == 401)
            #expect(StreamServer.requests.isEmpty)
        }

        @Test("the wired service follows the real stream as the signed-in person")
        func wired() async throws {
            let (shown, sees) = AsyncStream<Bool>.makeStream()
            let downloads = LiveDownloads.service(
                StreamServer.server(transport: StubTransport(.text(500, ""))),
                on: LiveDownloads.Device(
                    session: StreamServer.session(replying: .open(text: StreamRig.started)),
                    clock: SystemWallClock(), timers: ManualScheduler(), warn: { _ in }),
                hooks: DownloadHooks(
                    onLibraryChanged: {}, onAudioReplaced: { _ in },
                    reporting: DownloadReporting(
                        onStateChanged: { _ in { sees.yield($0) } }, onEnding: { _ in { _ in } })))
            defer { downloads.disconnect() }

            downloads.connect()
            var changes = shown.makeAsyncIterator()
            _ = await changes.next()

            #expect(downloads.state.items.map(\.names.title) == ["First Light"])
            let asked = try #require(StreamServer.requests.first)
            #expect(asked.url?.path == "/v1/events")
            #expect(asked.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
        }
    }

#endif
