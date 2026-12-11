import AltuneAuthTesting
import AltuneShared
import AltuneTelemetry
import AltuneTestSupport
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct ClientErrorsTests {
    private struct Recorded: Equatable, Sendable {
        let atMs: Int
        let payload: Payload
    }

    private static let start = Date(timeIntervalSince1970: 1_800_000_000)

    private func source(_ name: String?) throws -> ClientErrorSource {
        try #require(ClientErrorSource(rawValue: name ?? ""), "unknown source \(name ?? "nil")")
    }

    private func kind(_ name: String?) throws -> ErrorKind {
        switch name {
        case "failure": return .failure
        case "cancelled": return .cancelled
        case "session_ended": return .sessionEnded
        default: throw CaseFailure(description: "unknown kind \(name ?? "nil")")
        }
    }

    @Test("the limits match the shared limits")
    func limits() throws {
        let limits = try SharedCases.load("client-errors.json")["limits"]
        #expect(ClientErrors.maxMessage == limits["maxMessage"].whole)
        #expect(ClientErrors.maxStack == limits["maxStack"].whole)
        #expect(ClientErrors.dedupeWindowMs == limits["dedupeWindowMs"].whole)
        #expect(ClientErrors.dedupeStackHead == limits["dedupeStackHead"].whole)
        #expect(ClientErrors.maxTracked == limits["maxTracked"].whole)
    }

    @Test("which errors are reported is what the shared cases say")
    func reported() throws {
        for row in try SharedCases.cases("client-errors.json", "reported") {
            let reported = ClientErrors.isReported(
                source: try source(row["source"].text), kind: try kind(row["kind"].text))
            #expect(reported == row["expect"].flag, Comment(rawValue: row.name))
        }
    }

    @Test("a cancelled call, an ended session and a plain failure are told apart")
    func kinds() {
        #expect(ClientErrors.kind(of: CancellationError()) == .cancelled)
        #expect(ClientErrors.kind(of: URLError(.cancelled)) == .cancelled)
        #expect(ClientErrors.kind(of: RequestFailure.cancelled) == .cancelled)
        #expect(ClientErrors.kind(of: RequestFailure.refused(.unauthorized)) == .sessionEnded)
        #expect(ClientErrors.kind(of: RequestFailure.offline) == .failure)
        #expect(ClientErrors.kind(of: URLError(.notConnectedToInternet)) == .failure)
    }

    @Test("the client_error payload is what the shared cases say")
    func payload() throws {
        for row in try SharedCases.cases("client-errors.json", "payload") {
            let error = row["error"]
            let facts = ErrorFacts(
                message: error["message"].expanded,
                stack: error["stack"].isNull ? nil : error["stack"].expanded,
                correlationID: error["correlationId"].text)
            let event = ClientErrors.event(
                source: try source(row["source"].text), facts: facts,
                appVersion: row["appVersion"].text ?? "", suppressed: 0)
            #expect(
                .object(event.payload ?? [:]) == row["expect"].resolved,
                Comment(rawValue: row.name))
        }
    }

    @Test("a message is counted in UTF-16 units and never cut through a character")
    func astral() {
        let message = String(repeating: "😀", count: 300)
        let body = ClientErrors.event(
            source: .uncaught, facts: ErrorFacts(message: message), appVersion: "1", suppressed: 0
        ).payload
        #expect(body?["message"] == .string(String(repeating: "😀", count: 250) + "…"))
    }

    @Test("an error read from a thrown value has a message and no stack")
    func factsFromError() {
        struct Boom: LocalizedError { var errorDescription: String? { "boom" } }
        #expect(ErrorFacts(Boom()) == ErrorFacts(message: "boom"))
    }

    private func run(_ row: JSONValue) async throws -> [Recorded] {
        let clock = ManualWallClock(start: Self.start)
        let log = CallLog<Recorded>()
        let reporter = ClientErrorReporter(clock: clock, monotonic: clock, appVersion: "test") {
            event in
            let elapsed = clock.now().timeIntervalSince(Self.start) * 1_000
            await log.record(Recorded(atMs: Int(elapsed.rounded()), payload: event.payload ?? [:]))
        }
        let expected = row["expect"].items
        let steps = row["steps"].items
        let times = Set(
            steps.map { $0["atMs"].whole } + expected.map { $0["atMs"].whole }
                + [row["untilMs"].whole]
        ).sorted()
        var now = 0
        for time in times {
            clock.advance(by: Double(time - now) / 1_000)
            now = time
            for step in steps where step["atMs"].whole == time {
                let facts = ErrorFacts(
                    message: step["message"].expanded,
                    stack: step["stack"].isNull ? nil : step["stack"].expanded)
                let origin = try source(step["source"].text)
                await reporter.report(facts, kind: .failure, source: origin)
            }
            let due = expected.filter { $0["atMs"].whole <= time }.count
            try await log.waitForCalls(due)
        }
        await reporter.dispose()
        return await log.calls
    }

    @Test("repeats are counted and reported once the window ends, as the shared cases say")
    func dedupe() async throws {
        for row in try SharedCases.cases("client-errors.json", "dedupe") {
            let seen = try await run(row)
            let expected = row["expect"].items
            #expect(seen.count == expected.count, Comment(rawValue: row.name))
            for (got, want) in zip(seen, expected) {
                #expect(got.atMs == want["atMs"].whole, Comment(rawValue: row.name))
                guard case .object(let fields) = want.resolved else { continue }
                for (key, value) in fields where key != "atMs" {
                    #expect(got.payload[key] == value, Comment(rawValue: "\(row.name): \(key)"))
                }
            }
        }
    }

    @Test("the number of tracked errors stays bounded")
    func bounded() async throws {
        let clock = ManualWallClock(start: Self.start)
        let log = CallLog<Recorded>()
        let reporter = ClientErrorReporter(clock: clock, monotonic: clock, appVersion: "test") {
            event in
            await log.record(Recorded(atMs: 0, payload: event.payload ?? [:]))
        }
        for index in 0...ClientErrors.maxTracked {
            await reporter.report(
                ErrorFacts(message: "failure \(index)"), kind: .failure, source: .query)
        }
        await reporter.report(ErrorFacts(message: "failure 0"), kind: .failure, source: .query)
        await reporter.dispose()
        #expect(await log.calls.count == ClientErrors.maxTracked + 2)
    }

    @Test("a cancelled query is not reported")
    func cancelledQuery() async {
        let clock = ManualWallClock(start: Self.start)
        let log = CallLog<Recorded>()
        let reporter = ClientErrorReporter(clock: clock, monotonic: clock, appVersion: "test") {
            event in
            await log.record(Recorded(atMs: 0, payload: event.payload ?? [:]))
        }
        await reporter.report(ErrorFacts(message: "gone"), kind: .cancelled, source: .query)
        await reporter.report(ErrorFacts(message: "gone"), kind: .cancelled, source: .boundary)
        #expect(await log.calls.count == 1)
    }
}
