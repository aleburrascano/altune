import AltuneDownload
import AltuneTestCases
import Testing

private struct RetryCase: Decodable {
    let name: String
    let refusal: RefusalShape
    let events: [EventShape]
    let offersRetry: Bool
}

private struct ClearCase: Decodable {
    let name: String
    let phases: [Phase]
    let offered: Bool
}

private func shown(_ progress: Row.Progress) -> ShownDownload {
    ShownDownload(trackID: TrackID("t1"), row: Row(names: .unknown, progress: progress))
}

@Suite(.timeLimit(.minutes(1)))
struct ShownDownloadTests {
    @Test("every shared refusal case offers Retry the same, and every refusal has one")
    func offersRetry() throws {
        let file = try TestCases.decode(CaseFile<RetryCase>.self, at: "download/refusal.json")
        #expect(Set(file.cases.map(\.refusal.parsed)) == Set(RetryRefusal.allCases))
        let trackID = TrackID("t1")
        for test in file.cases {
            let refused: [LifecycleEvent] = [
                .news(trackID, .failed(.unknown)), .retry(trackID, .sent),
                .retry(trackID, .refused(test.refusal.parsed)),
            ]
            let state = (refused + test.events.map(\.event)).reduce(LifecycleState.empty) {
                Lifecycle.next($0, $1)?.state ?? $0
            }
            #expect(
                state.shown.map(\.retry) == [test.offersRetry ? .offered : .none], "\(test.name)")
        }
    }

    @Test("a failed replace says that the old audio still plays, also after a refused retry")
    func failedReplace() {
        for refusal in [nil, RetryRefusal.server] {
            let download = shown(.failed(.replace, refusal: refusal))
            #expect(
                download.reasonText == "Couldn't replace the audio. The old audio still plays.")
            #expect(download.refusalText == nil)
        }
    }

    @Test("a refusal takes the place of the reason, which is the older of the two")
    func newerOfTheTwo() {
        let refused = shown(.failed(.download(.storageFailed), refusal: .paused))

        #expect(refused.reasonText == nil)
        #expect(refused.refusalText == "Downloads are paused right now. Retry later.")
    }

    @Test("a song whose retry waits says so, and gives no reason and no refusal")
    func waiting() {
        let waiting = shown(.retrying(.download(.storageFailed)))

        #expect(waiting.retry == .waiting)
        #expect(waiting.reasonText == nil)
        #expect(waiting.refusalText == nil)
    }

    @Test(
        "updates count as interrupted only while the stream is cut off and a song downloads",
        arguments: [
            ([Row.Progress.running(.finding, hasAudio: false), .done], true, true),
            ([.running(.finding, hasAudio: false)], false, false),
            ([.done, .failed(.replace, refusal: nil), .retrying(.replace)], true, false),
            ([], true, false),
        ])
    func interrupted(rows: [Row.Progress], isCutOff: Bool, expected: Bool) {
        let state = DownloadsState(items: rows.map(shown), isCutOff: isCutOff)

        #expect(state.isInterrupted == expected)
    }

    @Test(
        "a list that is a part counts its rows and says when the rest come, while a song runs",
        arguments: [
            (
                [Row.Progress.running(.finding, hasAudio: false)], true,
                "Showing 1 download. The rest appear as it finishes."
            ),
            (
                [.running(.finding, hasAudio: false), .failed(.replace, refusal: nil)], true,
                "Showing 2 downloads. The rest appear as these finish."
            ),
            ([.running(.finding, hasAudio: false)], false, nil),
            ([.failed(.replace, refusal: nil)], true, nil),
            ([], true, nil),
        ])
    func more(rows: [Row.Progress], isPart: Bool, words: String?) {
        let state = DownloadsState(items: rows.map(shown), isCutOff: false, isPart: isPart)

        #expect(state.moreText == words)
    }

    @Test("a refusal is told once, when it comes, and again when the next retry is refused")
    func refusalsOnce() {
        let waiting = DownloadsState(
            items: [shown(.retrying(.download(.unknown)))], isCutOff: false)
        let refused = DownloadsState(
            items: [shown(.failed(.download(.unknown), refusal: .paused))], isCutOff: false)

        #expect(refused.announcements(since: waiting) == [RetryRefusal.paused.text])
        #expect(refused.announcements(since: refused).isEmpty)
        #expect(waiting.announcements(since: refused).isEmpty)
    }

    @Test("interrupted updates are told once, when they begin")
    func interruptionOnce() {
        let running = [shown(.running(.finding, hasAudio: false))]
        let live = DownloadsState(items: running, isCutOff: false)
        let cutOff = DownloadsState(items: running, isCutOff: true)

        #expect(
            cutOff.announcements(since: live)
                == ["Live download updates are interrupted. Reconnecting…"])
        #expect(cutOff.announcements(since: cutOff).isEmpty)
        #expect(live.announcements(since: cutOff).isEmpty)
    }

    @Test(
        "the header counts the songs in progress, Finishing up included, with a plus for more",
        arguments: [
            (
                [
                    Row.Progress.running(.downloading, hasAudio: false), .completed, .done,
                    .failed(.replace, refusal: nil), .retrying(.replace),
                ], false, "2 in progress"
            ),
            ([.running(.finding, hasAudio: false), .completed], true, "2+ in progress"),
            ([.running(.finding, hasAudio: false)], true, "1+ in progress"),
            ([.failed(.replace, refusal: nil)], true, "None in progress"),
            ([], false, "None in progress"),
        ])
    func header(rows: [Row.Progress], isPart: Bool, words: String) {
        let state = DownloadsState(items: rows.map(shown), isCutOff: false, isPart: isPart)

        #expect(state.runningText == words)
    }

    @Test("every shared case offers Clear failed the same")
    func clearFailed() throws {
        let file = try TestCases.decode(CaseFile<ClearCase>.self, at: "download/clear-failed.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let state = DownloadsState(
                items: test.phases.map { shown(progress(at: $0)) }, isCutOff: false)
            #expect(state.items.map(\.phase) == test.phases, "\(test.name)")
            #expect(state.offersClearFailed == test.offered, "\(test.name)")
        }
    }

    private func progress(at phase: Phase) -> Row.Progress {
        switch phase {
        case .finding: .running(.finding, hasAudio: false)
        case .downloading: .running(.downloading, hasAudio: false)
        case .finishing: .completed
        case .done: .done
        case .failed: .failed(.download(.unknown), refusal: nil)
        case .retrying: .retrying(.download(.unknown))
        }
    }
}
