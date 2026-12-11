import AltuneTestCases
import Foundation
import Testing

private struct QueueCase: Decodable {
    let name: String
    let operation: String

    enum CodingKeys: String, CodingKey {
        case name
        case operation = "op"
    }
}

private struct CaseFile: Decodable {
    let cases: [QueueCase]
}

@Suite(.timeLimit(.minutes(1)))
struct TestCasesTests {
    @Test("a case file is read by its path below spec/cases")
    func decodesByPath() throws {
        let file = try TestCases.decode(CaseFile.self, at: "playback/insert.json")

        #expect(!file.cases.isEmpty)
        #expect(file.cases.allSatisfy { !$0.name.isEmpty && !$0.operation.isEmpty })
    }

    @Test("the event catalog is read from spec/events")
    func readsEventCatalog() throws {
        let text = try #require(String(bytes: try TestCases.eventCatalog(), encoding: .utf8))

        #expect(text.contains("\"results_shown\""))
    }

    @Test("every json file of a directory is listed, sorted, and can be read")
    func listsDirectory() throws {
        let paths = try TestCases.jsonPaths(in: "playback")

        #expect(paths.contains("playback/insert.json"))
        #expect(paths == paths.sorted())
        for path in paths {
            #expect(!(try TestCases.data(path)).isEmpty, "\(path)")
        }
    }

    @Test("a file that is not there is reported by its path")
    func missingFile() {
        #expect(throws: TestCases.Failure.missing("playback/nope.json")) {
            try TestCases.data("playback/nope.json")
        }
        #expect(throws: TestCases.Failure.missing("nope")) {
            try TestCases.jsonPaths(in: "nope")
        }
    }

    @Test(
        "a path that could leave the cases directory is refused",
        arguments: [
            "", "/etc/passwd", "../README.md", "playback/../../README.md", "playback//x.json",
            "./x.json",
        ]
    )
    func escapingPaths(path: String) {
        #expect(throws: TestCases.Failure.invalidPath(path)) {
            try TestCases.data(path)
        }
    }

    @Test("a caller outside any checkout finds no root")
    func noRoot() {
        #expect(throws: TestCases.Failure.rootNotFound(searchedFrom: "/nowhere/Test.swift")) {
            try TestCases.data("playback/insert.json", from: "/nowhere/Test.swift")
        }
    }
}
