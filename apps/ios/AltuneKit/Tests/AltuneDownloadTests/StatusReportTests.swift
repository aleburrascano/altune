import AltuneDownload
import AltuneTestCases
import Testing

private struct ShownCase: Decodable {
    let name: String
    let shown: Phase?
    let expected: Phase
    let matches: Bool
}

@Suite(.timeLimit(.minutes(1)))
struct StatusReportTests {
    private let failure = StatusReport.ended(.failed(.storageFailed, AcquisitionStages()))
    private let ready = StatusReport.ended(.ready(AcquisitionStages(searchMilliseconds: 7)))

    @Test("every shared case says the same about whether what is shown matches the server")
    func shown() throws {
        let file = try TestCases.decode(CaseFile<ShownCase>.self, at: "download/status-shown.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            #expect(test.expected.isShown(by: test.shown) == test.matches, "\(test.name)")
        }
    }

    @Test("a song the server no longer knows counts as deleted")
    func missing() {
        #expect(StatusReport.missing.news == .deleted)
    }

    @Test("an ended song counts as completed or failed, and a pending or unknown one as no news")
    func news() {
        #expect(ready.news == .completed)
        #expect(failure.news == .failed(.storageFailed))
        #expect(StatusReport.pending.news == nil)
        #expect(StatusReport.unknown.news == nil)
    }

    @Test("a song ended as the server says, or as announced when the server can't say")
    func end() {
        let announced = EndReport.failed(.noMatchFound, AcquisitionStages())

        #expect(ready.end(announced: announced) == .ready(AcquisitionStages(searchMilliseconds: 7)))
        #expect(StatusReport.missing.end(announced: announced) == announced)
        #expect(StatusReport.unknown.end(announced: announced) == announced)
        #expect(StatusReport.pending.end(announced: announced) == nil)
    }
}
