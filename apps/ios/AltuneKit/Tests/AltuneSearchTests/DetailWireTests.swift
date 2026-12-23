import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "A detail list says whether its source answered, is pending or failed", .timeLimit(.minutes(1)))
struct DetailWireTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")
    private let source = HitSource(provider: "deezer", externalID: "9")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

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
        let body = WireBody.encoded(WireBody.content(status: known ?? .ok, items: []))
        let transport = StubTransport(
            json: known != nil
                ? body : UnknownWireValue.replacing("status", "ok", with: "something_new", in: body)
        )

        let list = try await servers(transport).catalog.detail.relatedTracks(of: source)

        #expect(list == HitList(items: [], outcome: outcome))
    }
}
