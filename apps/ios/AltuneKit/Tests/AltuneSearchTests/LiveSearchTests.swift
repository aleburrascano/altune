import AltuneAuthTesting
import AltuneSearch
import AltuneSearchTesting
import Foundation
import Testing

@MainActor
@Suite("The live feature reaches the API through one client", .timeLimit(.minutes(1)))
struct LiveSearchTests {
    @Test("a live feature sends every lookup through the one client, with the token")
    func featureSendsThroughTheClient() async throws {
        let transport = StubTransport(
            wire: WireBody.find(top: WireBody.found(kind: .artist, id: "7")))
        let feature = Rig.feature(servers: Rig.liveServers(transport))

        let model = feature.makeTopMatch()
        model.explore("Daft Punk")
        try await eventually { model.match != nil || model.failure != nil || model.missing != nil }

        #expect(
            model.match
                == DetailTarget(
                    kind: .artist, source: HitSource(provider: "youtube", externalID: "7"),
                    query: "One More Time Daft Punk"
                ).found(in: "s1"))
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/search")
        #expect(sent.query["q"] == "Daft Punk")
        #expect(sent.authorization == "Bearer tok-1")
    }

    @Test("a live feature plays through the player it was given")
    func featurePlaysThroughItsPlayer() {
        let playback = RecordingPlayback(outcome: PlayOutcome(started: true, notice: nil))
        let feature = Rig.feature(
            servers: Rig.liveServers(StubTransport(wire: WireBody.find()), token: nil),
            playback: playback)
        let owned = Fixture.track("t1", owned: Fixture.owned(.ready, id: "u1"))

        feature.makeSearchModel().rows.play(owned)

        #expect(playback.requests.count == 1)
    }
}
