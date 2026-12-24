import AltuneDownload
import AltuneTestCases
import Testing

private struct BarCase: Decodable {
    struct Expect: Decodable {
        let phase: Phase
        let activeIndex: Int
        let heading: String
        let label: String
    }

    let name: String
    let entries: [EntryShape]
    let expect: Expect
}

private struct PartCaseFile: Decodable {
    let partCases: [BarCase]
}

private func shown(_ id: String, _ title: String?, _ progress: Row.Progress) -> ShownDownload {
    ShownDownload(
        trackID: TrackID(id),
        row: Row(names: TrackNames(title: title, artist: nil), progress: progress))
}

private let finding = Row.Progress.running(.finding, hasAudio: false)
private let failed = Row.Progress.failed(.download(.unknown), refusal: nil)

@Suite(.timeLimit(.minutes(1)))
struct BarDisplayTests {
    @Test("every shared bar case reads the same")
    func shared() throws {
        let file = try TestCases.decode(CaseFile<BarCase>.self, at: "download/bar-display.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let bar = try #require(BarDisplay(test.entries.map { $0.shown() }), "\(test.name)")
            #expect(bar.phase == test.expect.phase, "\(test.name)")
            #expect(bar.activeIndex == test.expect.activeIndex, "\(test.name)")
            #expect(bar.heading == test.expect.heading, "\(test.name)")
            #expect(bar.label == test.expect.label, "\(test.name)")
        }
    }

    @Test("every shared case of a list that is a part reads the same in the state's bar")
    func sharedPart() throws {
        let file = try TestCases.decode(PartCaseFile.self, at: "download/bar-display.json")
        #expect(!file.partCases.isEmpty)
        for test in file.partCases {
            let state = DownloadsState(
                items: test.entries.map { $0.shown() }, isCutOff: false, isPart: true)
            let bar = try #require(state.bar, "\(test.name)")
            #expect(bar.phase == test.expect.phase, "\(test.name)")
            #expect(bar.activeIndex == test.expect.activeIndex, "\(test.name)")
            #expect(bar.heading == test.expect.heading, "\(test.name)")
            #expect(bar.label == test.expect.label, "\(test.name)")
        }
    }

    @Test("with no song there is no bar")
    func empty() {
        #expect(BarDisplay([]) == nil)
    }

    @Test(
        "a running bar speaks its heading and its step, and a settled one says its heading once",
        arguments: [
            ([finding], "Downloading \"Song\". Finding source…"),
            ([finding, failed], "Downloading \"Song\", 1 failed. Finding source…"),
            ([.done], "Done"),
            ([failed], "1 failed"),
            ([.done, failed], "Done, 1 failed"),
        ])
    func spoken(rows: [Row.Progress], words: String) {
        #expect(BarDisplay(rows.map { shown("a", "Song", $0) })?.spokenSummary == words)
    }

    @Test(
        "the bar says how to open the list, with no full stop after the dots of a step",
        arguments: [
            (finding, "Downloading \"Song\". Finding source… Tap to open the downloads list."),
            (failed, "1 failed. Tap to open the downloads list."),
        ])
    func openLabel(row: Row.Progress, words: String) {
        #expect(BarDisplay([shown("a", "Song", row)])?.openLabel == words)
    }

    @Test("the heading names the one running song, and no song whose title is part of its words")
    func named() {
        let titled = shown("a", "Midnight City", finding)
        let lookalike = shown("b", "2", finding)
        let failure = shown("c", "failed", failed)

        #expect(BarDisplay([failure, titled])?.namedTrackID == TrackID("a"))
        #expect(BarDisplay([titled, lookalike])?.namedTrackID == nil)
        #expect(BarDisplay([failure])?.namedTrackID == nil)
        #expect(BarDisplay([shown("d", nil, finding)])?.namedTrackID == nil)
    }
}
