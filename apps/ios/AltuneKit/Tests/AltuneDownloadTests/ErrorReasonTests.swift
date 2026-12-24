import AltuneDownload
import AltuneTestCases
import Testing

private struct ReasonCase: Decodable {
    let name: String
    let sent: String?
    let reason: ErrorReason
    let words: String
}

@Suite(.timeLimit(.minutes(1)))
struct ErrorReasonTests {
    @Test("every shared reason of a failure is read and worded the same, without its detail")
    func shared() throws {
        let file = try TestCases.decode(CaseFile<ReasonCase>.self, at: "download/error-reason.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let reason = ErrorReason(sent: test.sent)
            let row = Row(names: .unknown, progress: .failed(.download(reason), refusal: nil))
            let shown = ShownDownload(trackID: "t1", row: row)
            #expect(reason == test.reason, "\(test.name)")
            #expect(shown.reasonText == test.words, "\(test.name)")
        }
    }
}
