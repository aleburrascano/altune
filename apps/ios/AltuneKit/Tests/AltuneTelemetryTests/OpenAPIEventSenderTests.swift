import AltuneAuthTesting
import AltuneShared
import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIEventSenderTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func rig(
        _ transport: StubTransport,
        token: String? = "tok-1"
    ) -> (Telemetry, InMemoryOutboxStore) {
        let store = InMemoryOutboxStore()
        let clock = ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000))
        let telemetry = LiveTelemetry.make(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: token),
            appVersion: "9.9",
            host: TelemetryHost(
                store: store, log: RecordingLog(), clock: clock, monotonic: clock,
                entropy: SequentialEntropy()))
        return (telemetry, store)
    }

    @Test("a discovery event goes to the discovery endpoint with its search id and payload")
    func discovery() async throws {
        let transport = StubTransport()
        let (telemetry, store) = rig(transport)
        let started = ClientEvent.beginSearchSubmitted(env: telemetry.journeys)
        let event = Impressions.event(
            journey: started.journey,
            searchID: "s-1",
            hits: [ImpressionHit(resultSignature: "sig", provider: "deezer", confidence: "high")])
        await telemetry.record(event)
        await telemetry.flush()

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/discovery/events")
        #expect(sent.authorization == "Bearer tok-1")
        let body = try JSONDecoder().decode(JSONValue.self, from: Data(sent.body.utf8))
        #expect(body["type"] == .string("results_shown"))
        #expect(body["search_id"] == .string("s-1"))
        #expect(started.journey.correlationID == "id-1")
        #expect(body["event_id"] == .string("id-2"))
        #expect(body["payload"]["results"].items.count == 1)
        #expect(body["payload"]["results"].items.first?["position"] == .int(0))
        #expect(body["payload"]["session_id"].text != nil)
        #expect(await store.entries.isEmpty)
    }

    @Test("an operational event goes to the telemetry endpoint with its correlation id on top")
    func operational() async throws {
        let transport = StubTransport()
        let (telemetry, _) = rig(transport)
        await telemetry.reportClientError(
            ErrorFacts(message: "boom", stack: "at a", correlationID: "corr-1"), source: .uncaught)
        await telemetry.flush()

        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/telemetry/events")
        let body = try JSONDecoder().decode(JSONValue.self, from: Data(sent.body.utf8))
        #expect(body["type"] == .string("client_error"))
        #expect(body["correlation_id"] == .string("corr-1"))
        #expect(body["payload"]["correlation_id"].isNull)
        #expect(body["payload"]["source"] == .string("uncaught"))
        #expect(body["payload"]["message"] == .string("boom"))
        #expect(body["payload"]["app_version"] == .string("9.9"))
        #expect(body["payload"]["session_id"].text != nil)
    }

    @Test("a screen view is an operational event with the route")
    func screenView() async throws {
        let transport = StubTransport()
        let (telemetry, _) = rig(transport)
        await telemetry.recordScreenView(.track)
        await telemetry.flush()

        let body = try JSONDecoder().decode(
            JSONValue.self, from: Data(try #require(transport.requests.first).body.utf8))
        #expect(body["type"] == .string("screen_view"))
        #expect(body["payload"]["route"] == .string("/track/:provider/:externalId"))
        #expect(body["payload"]["screen"] == .string("track"))
    }

    @Test("without a session nothing is sent and the event waits")
    func noToken() async throws {
        let transport = StubTransport()
        let (telemetry, store) = rig(transport, token: nil)
        await telemetry.recordScreenView(.search)
        await telemetry.flush()
        #expect(transport.requests.isEmpty)
        #expect(await store.entries.count == 1)
    }

    @Test("a signed-out screen goes to the public endpoint with no token and no session")
    func signedOutScreenIsSentOpen() async throws {
        let transport = StubTransport()
        let (telemetry, store) = rig(transport, token: "tok-1")
        await telemetry.recordScreenView(.signIn)
        await telemetry.flush()

        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/public/telemetry/events")
        #expect(sent.authorization == nil)
        let body = try JSONDecoder().decode(JSONValue.self, from: Data(sent.body.utf8))
        #expect(body["type"] == .string("screen_view"))
        #expect(body["payload"]["screen"] == .string("sign_in"))
        #expect(body["payload"]["session_id"].isNull)
        #expect(body["event_id"].text != nil)
        #expect(await store.entries.isEmpty)
    }

    @Test("an open event names its platform and build in the headers the server requires")
    func openEventNamesItsClient() async throws {
        let transport = StubTransport()
        let (telemetry, _) = rig(transport, token: nil)
        await telemetry.recordScreenView(.signIn)
        await telemetry.flush()

        let sent = try #require(transport.requests.first)
        let required = try SharedCases.load("events.json")["openHeaders"].texts
        #expect(!required.isEmpty)
        for name in required {
            #expect(sent.headers[name.lowercased()]?.isEmpty == false, Comment(rawValue: name))
        }
        #expect(sent.headers["x-altune-platform"] == "ios")
        #expect(sent.headers["x-altune-app-version"] == "9.9")
    }

    @Test("the signed-out account journey goes to the public endpoint and the sign-in end does not")
    func accountJourneyDoors() async throws {
        let transport = StubTransport()
        let (telemetry, _) = rig(transport, token: "tok-1")
        let journey = await telemetry.begin { ClientEvent.beginSigninSubmitted(env: $0) }
        await telemetry.record(ClientEvent.buildFailureShown(area: .signin, cause: .network))
        await telemetry.flush()
        await telemetry.setOwner("user-1")
        await telemetry.record(ClientEvent.endSessionEstablished(journey: journey))
        await telemetry.flush()

        let sent = transport.requests
        #expect(sent.count == 3, "sent \(sent.map { "\($0.path) \($0.body.prefix(60))" })")
        let open = sent.filter { $0.path == "/v1/public/telemetry/events" }
        #expect(open.count == 2)
        #expect(open.allSatisfy { $0.authorization == nil })
        let openBodies = try open.map {
            try JSONDecoder().decode(JSONValue.self, from: Data($0.body.utf8))
        }
        #expect(Set(openBodies.map { $0["type"].text }) == ["signin_submitted", "failure_shown"])
        let started = try #require(
            openBodies.first { $0["type"] == .string("signin_submitted") })
        #expect(started["correlation_id"].text == journey.correlationID)
        #expect(started["payload"]["session_id"].isNull)
        let closed = try #require(sent.first { $0.path == "/v1/telemetry/events" })
        #expect(closed.authorization == "Bearer tok-1")
        let ended = try JSONDecoder().decode(JSONValue.self, from: Data(closed.body.utf8))
        #expect(ended["type"] == .string("session_established"))
        #expect(ended["correlation_id"].text == journey.correlationID)
    }

    @Test("an open event is sent with no session at all")
    func openEventNeedsNoSession() async throws {
        let transport = StubTransport()
        let (telemetry, _) = rig(transport, token: nil)
        for screen in Screen.allCases where !screen.isSignedIn {
            await telemetry.recordScreenView(screen)
        }
        await telemetry.flush()
        let signedOut = Screen.allCases.filter { !$0.isSignedIn }
        #expect(transport.requests.count == signedOut.count)
        #expect(transport.requests.allSatisfy { $0.path == "/v1/public/telemetry/events" })
    }

    @Test("an open event stays when the owner changes or the person signs out")
    func openEventSurvivesOwnerChanges() async throws {
        let transport = StubTransport(status: 503)
        let (telemetry, store) = rig(transport, token: nil)
        await telemetry.recordScreenView(.signIn)
        await telemetry.recordScreenView(.search)
        await telemetry.setOwner("user-1")
        #expect(await store.entries.map(\.open) == [true])
        await telemetry.signOut()
        #expect(await store.entries.map(\.open) == [true])
    }

    @Test("a refused open event is dropped and a server error keeps it")
    func openEventStatuses() async throws {
        let refused = StubTransport(status: 400)
        let (first, firstStore) = rig(refused, token: nil)
        await first.recordScreenView(.signIn)
        await first.flush()
        #expect(await firstStore.entries.isEmpty)

        let busy = StubTransport(status: 429)
        let (second, secondStore) = rig(busy, token: nil)
        await second.recordScreenView(.signIn)
        await second.flush()
        #expect(await secondStore.entries.count == 1)
    }

    @Test("an event made with no session is not sent as the person who signs in next")
    func signedOutEventIsDroppedAtSignIn() async throws {
        let transport = StubTransport()
        let (telemetry, store) = rig(transport, token: nil)
        await telemetry.recordScreenView(.search)
        await telemetry.flush()
        #expect(transport.requests.isEmpty)
        #expect(await store.entries.count == 1)

        await telemetry.setOwner("user-1")
        #expect(await store.entries.isEmpty)
        await telemetry.flush()
        #expect(transport.requests.isEmpty)
    }

    @Test("the saved outbox holds the event and not the token")
    func storeHoldsNoToken() async throws {
        let transport = StubTransport(status: 500)
        let (telemetry, store) = rig(transport)
        await telemetry.recordScreenView(.search)
        await telemetry.flush()
        let saved = try JSONEncoder().encode(await store.entries)
        let text = try #require(String(bytes: saved, encoding: .utf8))
        #expect(!text.contains("tok-1"))
        #expect(await store.entries.count == 1)
    }

    @Test("a refusal the server will never accept drops the event, a server error keeps it")
    func statuses() async throws {
        let refused = StubTransport(status: 400)
        let (first, firstStore) = rig(refused)
        await first.recordScreenView(.library)
        await first.flush()
        #expect(await firstStore.entries.isEmpty)

        let broken = StubTransport(status: 503)
        let (second, secondStore) = rig(broken)
        await second.recordScreenView(.library)
        await second.flush()
        #expect(await secondStore.entries.count == 1)
    }

    @Test("a number that is not finite is sent as null and does not stop the save or the send")
    func nonFiniteNumber() async throws {
        let transport = StubTransport()
        let (telemetry, store) = rig(transport)
        await telemetry.record(
            ClientEvent.buildClientError()
                .withPayloadValue("ratio", .number(.nan))
                .withPayloadValue("rows", .array([.number(.infinity)])))
        let saved = try JSONEncoder().encode(await store.entries)
        #expect(!saved.isEmpty)
        await telemetry.flush()

        let sent = try #require(transport.requests.first)
        let body = try JSONDecoder().decode(JSONValue.self, from: Data(sent.body.utf8))
        #expect(body["payload"]["ratio"].isNull)
        #expect(body["payload"]["rows"].items.first?.isNull == true)
        #expect(await store.entries.isEmpty)
    }

    @Test("403 is dropped and 504 is kept, as on the web")
    func forbiddenAndGatewayTimeout() async throws {
        let forbidden = StubTransport(status: 403)
        let (first, firstStore) = rig(forbidden)
        await first.recordScreenView(.library)
        await first.flush()
        #expect(await firstStore.entries.isEmpty)

        let gateway = StubTransport(status: 504)
        let (second, secondStore) = rig(gateway)
        await second.recordScreenView(.library)
        await second.flush()
        #expect(await secondStore.entries.count == 1)
    }

    @Test("a lost connection keeps the event")
    func offline() async throws {
        let transport = StubTransport(failing: URLError(.notConnectedToInternet))
        let (telemetry, store) = rig(transport)
        await telemetry.recordScreenView(.library)
        await telemetry.flush()
        #expect(await store.entries.count == 1)
    }
}
