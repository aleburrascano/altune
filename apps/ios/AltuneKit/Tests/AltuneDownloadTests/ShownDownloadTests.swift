import AltuneDownload
import AltuneTestCases
import Testing

private struct RetryCase: Decodable {
    let name: String
    let refusal: RefusalShape
    let events: [EventShape]
    let offersRetry: Bool
}

private struct ReasonCase: Decodable {
    let name: String
    let sent: String?
    let reason: ErrorReason
    let words: String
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
        let song = TrackID("t1")
        for test in file.cases {
            let refused: [LifecycleEvent] = [
                .news(song, .failed(.unknown)), .retry(song, .sent),
                .retry(song, .refused(test.refusal.parsed)),
            ]
            let state = (refused + test.events.map(\.event)).reduce(LifecycleState.empty) {
                Lifecycle.next($0, $1)?.state ?? $0
            }
            #expect(
                state.shown.map(\.retry) == [test.offersRetry ? .offered : .none], "\(test.name)")
        }
    }

    @Test("every shared reason of a failure is read and worded the same, without its detail")
    func reasons() throws {
        let file = try TestCases.decode(CaseFile<ReasonCase>.self, at: "download/error-reason.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let reason = ErrorReason(sent: test.sent)
            #expect(reason == test.reason, "\(test.name)")
            #expect(
                shown(.failed(.download(reason), refusal: nil)).reasonText == test.words,
                "\(test.name)")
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

    @Test("a refusal is told once, when it comes, and again when the next retry is refused")
    func refusalsOnce() {
        let waiting = DownloadsState(
            items: [shown(.retrying(.download(.unknown)))], isCutOff: false)
        let refused = DownloadsState(
            items: [shown(.failed(.download(.unknown), refusal: .paused))], isCutOff: false)

        #expect(refused.refusals(since: waiting) == [RetryRefusal.paused.text])
        #expect(refused.refusals(since: refused).isEmpty)
        #expect(waiting.refusals(since: refused).isEmpty)
    }

    @Test("a completed song that still shows Finishing up counts as running")
    func runningCount() {
        let rows: [Row.Progress] = [
            .running(.downloading, hasAudio: false), .completed, .done,
            .failed(.replace, refusal: nil), .retrying(.replace),
        ]

        #expect(DownloadsState(items: rows.map(shown), isCutOff: false).runningCount == 2)
    }

    @Test("Clear failed is offered from two failed songs up, without one whose retry waits")
    func clearFailed() {
        let failed = shown(.failed(.download(.unknown), refusal: nil))
        let waiting = shown(.retrying(.download(.unknown)))

        #expect(!DownloadsState(items: [failed, waiting], isCutOff: false).offersClearFailed)
        #expect(DownloadsState(items: [failed, failed], isCutOff: false).offersClearFailed)
    }
}
