import AltuneAuthTesting
import AltuneSearch
import AltuneSearchTesting
import Foundation
import Testing

@MainActor
@Suite("The live feature reaches the API through one client", .timeLimit(.minutes(1)))
struct LiveSearchTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    @Test("a live feature sends every lookup through the one client, with the token")
    func featureSendsThroughTheClient() async throws {
        let transport = StubTransport(wire: WireBody.page([WireBody.hit(kind: .artist, id: "7")]))
        let feature = SearchFeature(
            servers: LiveSearch.servers(
                serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1")),
            device: SearchDevice(
                playback: RecordingPlayback(), clock: ManualWallClock(start: Rig.start)),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID }))

        let model = feature.makeTopMatch()
        model.explore("Daft Punk")
        try await eventually { model.match != nil }

        #expect(
            model.match
                == DetailTarget(
                    kind: .artist, source: HitSource(provider: "deezer", externalID: "7"),
                    query: "One More Time Daft Punk"
                ).found(in: "s1"))
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/search")
        #expect(sent.query["q"] == "Daft Punk")
        #expect(sent.authorization == "Bearer tok-1")
    }

    @Test("a live feature plays through the player it was given")
    func featurePlaysThroughItsPlayer() {
        let playback = RecordingPlayback(outcome: PlayOutcome(started: true, notice: nil))
        let feature = SearchFeature(
            servers: LiveSearch.servers(
                serverURL: baseURL, transport: StubTransport(wire: WireBody.page([])),
                tokens: FixedTokens(token: nil)),
            device: SearchDevice(playback: playback, clock: ManualWallClock(start: Rig.start)),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID }))
        let owned = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))

        feature.makeSearchModel().rows.play(owned)

        #expect(playback.requests.count == 1)
    }
}
