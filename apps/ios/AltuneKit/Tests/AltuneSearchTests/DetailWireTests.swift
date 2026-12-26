import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "A detail list says whether its source answered, is pending or failed", .timeLimit(.minutes(1)))
struct DetailWireTests {
    private let source = HitSource(provider: "deezer", externalID: "9")

    @Test(
        "a source that is pending or failed is told apart from an empty one",
        arguments: [
            ("ok", ProviderOutcome.answered),
            ("pending", .pending),
            ("timeout", .failed),
            ("error", .failed),
            ("rate_limited", .failed),
            ("circuit_open", .failed),
            ("an unknown status", .failed),
        ]
    )
    func outcomes(status: String, outcome: ProviderOutcome) async throws {
        let known = Schema.ProviderStatusName(rawValue: status)
        let body = WireBody.encoded(
            WireBody.artistContent(
                topTracks: WireBody.content(status: known ?? .ok, items: []),
                albums: WireBody.content(status: .pending, items: [])))
        let transport = StubTransport(
            json: known != nil
                ? body
                : UnknownWireValue(field: "status", known: "ok", unknown: "something_new").swapped(
                    in: body)
        )

        let content = try await Rig.liveServers(transport).catalog.detail.artistContent(of: source)

        #expect(
            content
                == ArtistContent(
                    topTracks: HitList(items: [], outcome: outcome),
                    albums: HitList(items: [], outcome: .pending)))
    }
}
