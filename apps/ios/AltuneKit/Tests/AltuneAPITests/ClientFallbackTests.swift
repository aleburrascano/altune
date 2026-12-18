import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct ClientFallbackTests {
    private static let sources = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
        .appendingPathComponent("Sources")

    private static let generatedFolder = "/AltuneAPI/Generated/"

    private func clientsWithoutFallback(in source: String) -> Int {
        let builtClient = /(?:^|[^A-Za-z0-9_])Client(?:\s*=\s*)?(?:\.init)?\s*\(/
        let fallback =
            /EnumFallbackMiddleware\(\s*rulesByOperation:\s*EnumRules\.byOperation\s*\)/
        return max(0, source.matches(of: builtClient).count - source.matches(of: fallback).count)
    }

    private func handWrittenSwiftFiles() throws -> [URL] {
        let walk = try #require(
            FileManager.default.enumerator(at: Self.sources, includingPropertiesForKeys: nil))
        return walk.compactMap { $0 as? URL }.filter {
            $0.pathExtension == "swift" && !$0.path.contains(Self.generatedFolder)
        }
    }

    @Test("every client of the generated API replaces the enum values this app does not know")
    func everyClientHasTheFallback() throws {
        let files = try handWrittenSwiftFiles()
        try #require(!files.isEmpty, "no Swift file was found under \(Self.sources.path)")

        let unprotected = try files.filter {
            try clientsWithoutFallback(in: String(contentsOf: $0, encoding: .utf8)) > 0
        }.map(\.lastPathComponent).sorted()

        #expect(
            unprotected.isEmpty,
            "add EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation) in \(unprotected)")
    }

    @Test(
        "a client built without the fallback is found",
        arguments: [
            "Client(serverURL: url, transport: transport)",
            "let client = AltuneAPI.Client(serverURL: url, transport: transport)",
            "let client = Client.init(serverURL: url, transport: transport)",
            "let client: Client = .init(serverURL: url, transport: transport)",
        ])
    func findsUnprotectedClient(source: String) {
        #expect(clientsWithoutFallback(in: source) == 1)
    }
}
