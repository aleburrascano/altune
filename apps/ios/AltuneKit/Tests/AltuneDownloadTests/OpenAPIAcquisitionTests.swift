import AltuneAPI
import AltuneDownload
import AltuneShared
import AltuneTestCases
import Foundation
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

private struct FixedToken: AccessTokenSource {
    func accessToken() async -> String? { "tok" }
}

extension OpenAPIAcquisition {
    static func over(
        _ transport: StubTransport, warnings: Recorder<String> = Recorder()
    ) -> OpenAPIAcquisition {
        OpenAPIAcquisition(
            client: LiveDownloads.Server(
                url: URL(fileURLWithPath: "/"), transport: transport, tokens: FixedToken()
            ).client { warnings.add($0) },
            warn: { warnings.add($0) })
    }

    static func over(_ reply: StubTransport.Reply) -> OpenAPIAcquisition {
        over(StubTransport(reply))
    }
}

private struct StatusAnswer: Decodable {
    enum CodingKeys: String, CodingKey {
        case attempt
        case status = "acquisition_status"
        case isRunning = "is_running"
    }

    let status: Components.Schemas.AcquisitionStatusName
    let attempt: Int?
    let isRunning: Bool?
}

private struct StatusCase: Decodable {
    struct Expect: Decodable {
        let status: String
    }

    let name: String
    let answer: StatusAnswer
    let expect: Expect

    var report: StatusReport? {
        switch expect.status {
        case "replacing": .replacing
        case "pending": .pending
        case "ready": .ended(.ready(AcquisitionStages()), attempt: Attempt(answer.attempt))
        default: nil
        }
    }
}

private struct StatusCaseFile: Decodable {
    let statusCases: [StatusCase]
}

@Suite("Asking the server for a retry and a status", .timeLimit(.minutes(1)))
struct OpenAPIAcquisitionTests {
    @Test(
        "a retry is a POST by the signed-in person, and every kind of yes starts the download",
        arguments: [202, 200])
    func retryStarts(status: Int) async {
        let transport = StubTransport(.text(status, ""))

        let outcome = await OpenAPIAcquisition.over(transport).retry(trackID: "a/b")

        #expect(outcome == .started)
        #expect(
            transport.sent.values == [
                StubTransport.Sent(
                    method: "POST", path: "/v1/tracks/a%2Fb/retry", authorization: "Bearer tok")
            ])
    }

    @Test("a refused retry is named by the server's code, and by its status without one")
    func retryRefused() async {
        let coded = OpenAPIAcquisition.over(
            .wire(409, WireBody.problem(status: 409, code: .acquisition_jobInFlight)))
        #expect(await coded.retry(trackID: "t1") == .refused(.alreadyRunning))

        let uncoded = OpenAPIAcquisition.over(.text(503, "<html>"))
        #expect(await uncoded.retry(trackID: "t1") == .refused(.server))
    }

    @Test(
        "a retry with no answer may have started, and only a lost connection is offline",
        arguments: [
            (StubTransport.Reply.text(504, ""), RetryRefusal.timeout),
            (.failure(URLError(.timedOut)), .timeout),
            (.failure(URLError(.notConnectedToInternet)), .offline),
            (.failure(URLError(.cancelled)), .unknown),
        ])
    func retryUnanswered(reply: StubTransport.Reply, refusal: RetryRefusal) async {
        #expect(await OpenAPIAcquisition.over(reply).retry(trackID: "t1") == .refused(refusal))
    }

    @Test("the status is a GET, and is read with its reason and the times the server measured")
    func statusRead() async {
        let facts = WireBody.facts {
            $0.queueWaitMs = 5
            $0.downloadMs = 900
        }
        let transport = StubTransport(
            .wire(
                200,
                WireBody.status(.failed) {
                    $0.failureReason = "no_match_found: x"
                    $0.serverFacts = facts
                }))

        let report = await OpenAPIAcquisition.over(transport).status(trackID: "t 1")

        let stages = AcquisitionStages(queueWaitMilliseconds: 5, downloadMilliseconds: 900)
        #expect(report == .ended(.failed(.noMatchFound, stages)))
        #expect(
            transport.sent.values == [
                StubTransport.Sent(
                    method: "GET", path: "/v1/tracks/t%201/status", authorization: "Bearer tok")
            ])
    }

    @Test("every shared case of a status answer means the same")
    func sharedStatuses() async throws {
        let file = try TestCases.decode(StatusCaseFile.self, at: "download/signals.json")
        #expect(!file.statusCases.isEmpty)
        for test in file.statusCases {
            let body = WireBody.status(test.answer.status) {
                $0.attempt = test.answer.attempt
                $0.isRunning = test.answer.isRunning
            }
            let report = await OpenAPIAcquisition.over(.wire(200, body)).status(trackID: "t1")
            #expect(report == (try #require(test.report, "\(test.name)")), "\(test.name)")
        }
    }

    @Test("a failed song names its attempt")
    func failedAttempt() async {
        let body = WireBody.status(.failed) { $0.attempt = 4 }

        let report = await OpenAPIAcquisition.over(.wire(200, body)).status(trackID: "t1")

        let end = EndReport.failed(.unknown, AcquisitionStages())
        #expect(report == .ended(end, attempt: Attempt(4)))
    }

    @Test("the running songs are a GET, and one with no step or an unknown one is being found")
    func listRead() async {
        let body = WireBody.encoded(
            WireBody.running([("t1", .download), ("t2", nil), ("t3", .tag)])
        ).replacingOccurrences(of: "\"tag\"", with: "\"odd\"")
        let transport = StubTransport(.text(200, body))

        let tracks = await OpenAPIAcquisition.over(transport).running()?.tracks

        let names = TrackNames(title: "First Light", artist: "Ada Artist")
        #expect(
            tracks == [
                ListedTrack(id: "t1", phase: .downloading, names: names),
                ListedTrack(id: "t2", phase: .finding, names: names),
                ListedTrack(id: "t3", phase: .finding, names: names),
            ])
        #expect(
            transport.sent.values == [
                StubTransport.Sent(
                    method: "GET", path: "/v1/downloads", authorization: "Bearer tok")
            ])
    }

    @Test(
        "a list with more songs says how many run in all, and a whole one does not",
        arguments: [(true, 700), (false, nil)])
    func listInPart(hasMore: Bool, partOf: Int?) async {
        let body = WireBody.running([("t1", .download)], hasMore: hasMore, total: 700)

        let list = await OpenAPIAcquisition.over(.wire(200, body)).running()

        #expect(list?.partOf == partOf)
        #expect(list?.tracks.count == 1)
    }

    @Test("a list that cannot be read is no list, and is logged once; a cancel is not")
    func listFails() async {
        let warnings = Recorder<String>()
        let offline = StubTransport(.failure(URLError(.notConnectedToInternet)))
        #expect(await OpenAPIAcquisition.over(offline, warnings: warnings).running() == nil)
        let cancelled = StubTransport(.failure(CancellationError()))
        #expect(await OpenAPIAcquisition.over(cancelled, warnings: warnings).running() == nil)

        #expect(warnings.values == ["the list of running downloads failed (offline)"])
    }

    @Test("a status word the app does not know reads as pending, and is logged")
    func unknownStatus() async {
        let warnings = Recorder<String>()
        let body = WireBody.encoded(WireBody.status(.ready))
            .replacingOccurrences(of: "\"ready\"", with: "\"odd\"")
        let acquisition = OpenAPIAcquisition.over(
            StubTransport(.text(200, body)), warnings: warnings)

        #expect(await acquisition.status(trackID: "t1") == .pending)

        #expect(warnings.values == ["read an unknown acquisition_status, odd, as pending"])
    }

    @Test("an error is logged once, with its track, its kind and its code; a cancel or 404 is not")
    func logs() async {
        let warnings = Recorder<String>()
        let refused = StubTransport(
            .wire(409, WireBody.problem(status: 409, code: .acquisition_jobInFlight)))
        _ = await OpenAPIAcquisition.over(refused, warnings: warnings).retry(trackID: "t1")
        let offline = StubTransport(.failure(URLError(.notConnectedToInternet)))
        _ = await OpenAPIAcquisition.over(offline, warnings: warnings).status(trackID: "t2")
        let cancelled = StubTransport(.failure(CancellationError()))
        _ = await OpenAPIAcquisition.over(cancelled, warnings: warnings).status(trackID: "t3")
        let gone = StubTransport(.text(404, ""))
        _ = await OpenAPIAcquisition.over(gone, warnings: warnings).status(trackID: "t4")

        #expect(
            warnings.values == [
                "the retry of track t1 failed (conflict, acquisition.job_in_flight)",
                "the status check of track t2 failed (offline)",
            ])
    }
}
