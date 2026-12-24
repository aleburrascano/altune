import Foundation
import Testing

@Suite("One place sends the retry of a download", .timeLimit(.minutes(1)))
struct RetrySenderTests {
    private static let app = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
        .deletingLastPathComponent()
    private static let folders = ["Altune", "AltuneKit/Sources"]
    private static let generatedFolder = "/AltuneAPI/Generated/"
    private static let owner = "OpenAPIAcquisition.swift"

    private static let request =
        #"[Pp]ostV1TracksTrackIdRetry|["/]retry(\?[^"\n]*)?""#

    private func sendsRetry(_ source: String) -> Bool {
        source.range(of: Self.request, options: .regularExpression) != nil
    }

    private func handWrittenSwiftFiles(in folder: String) throws -> [URL] {
        let root = Self.app.appendingPathComponent(folder)
        let walk = try #require(
            FileManager.default.enumerator(at: root, includingPropertiesForKeys: nil))
        return walk.compactMap { $0 as? URL }.filter {
            $0.pathExtension == "swift" && !$0.path.contains(Self.generatedFolder)
        }
    }

    @Test("only the downloads adapter sends it, so one song has one retry at a time")
    func oneSender() throws {
        let files = try Self.folders.flatMap { folder in
            let found = try handWrittenSwiftFiles(in: folder)
            try #require(!found.isEmpty, "no Swift file was found under \(folder)")
            return found
        }

        let senders = try files.filter { try sendsRetry(String(contentsOf: $0, encoding: .utf8)) }
            .map(\.lastPathComponent).sorted()

        #expect(
            senders == [Self.owner],
            "retry through the port that the app fills with DownloadsService, not in \(senders)")
    }

    @Test(
        "a second sender is found",
        arguments: [
            "try await client.postV1TracksTrackIdRetry(input).accepted",
            "let input = Operations.PostV1TracksTrackIdRetry.Input(path: path)",
            #"request.url = server.appending(path: "/v1/tracks/\(id)/retry")"#,
            #"let url = URL(string: "\(server)/v1/tracks/\(id)/retry?source=search")"#,
            #"url.appending(path: "v1/tracks").appending(path: id).appending(path: "retry")"#,
        ])
    func findsASender(source: String) {
        #expect(sendsRetry(source))
    }

    @Test(
        "a retry of something else is not a sender",
        arguments: [
            "await downloads.retry(trackID)",
            #"case libraryBrowseTrackRetry = "library-browse.track.retry""#,
        ])
    func leavesOthers(source: String) {
        #expect(!sendsRetry(source))
    }
}
