import AltuneShared
import AltuneTestCases
import Foundation
import Testing

@testable import AltuneTelemetry

private struct FixedClock: MonotonicClock {
    func nowMs() -> Int { 1_000 }
}

@Suite(.timeLimit(.minutes(1)))
struct SharedCasesTests {
    private static let occurredAt = "2026-12-10T08:00:00.000Z"

    @Test("every file under spec/cases/telemetry is run here")
    func everyFileIsRun() throws {
        let paths = try TestCases.jsonPaths(in: "telemetry")
        let names = paths.map { String($0.dropFirst("telemetry/".count)) }
        #expect(names == SharedCases.files.sorted())
    }

    private func impression(searchID: String, hits: [ImpressionHit]) throws -> ClientEvent {
        let env = JourneyEnv(clock: FixedClock(), newCorrelationID: { "journey-1" })
        let journey = ClientEvent.beginSearchSubmitted(env: env).journey
        return try #require(Impressions.event(journey: journey, searchID: searchID, hits: hits))
    }

    private func entry(_ row: JSONValue) throws -> OutboxEntry {
        let typeName = row["type"].text ?? "screen_view"
        let type = try #require(EventType(rawValue: typeName), "unknown event type \(typeName)")
        return OutboxEntry(
            event: WireEvent(
                type: type, searchID: nil, correlationID: nil, payload: nil,
                eventID: row["id"].text ?? "", clientOccurredAt: Self.occurredAt),
            owner: row["owner"].text,
            open: row["open"].flag ?? false
        )
    }

    private func ids(_ entries: [OutboxEntry]) -> [String] {
        entries.map(\.event.eventID)
    }

    @Test("the limits match the shared limits")
    func limits() throws {
        let limits = try SharedCases.load("outbox.json")["limits"]
        #expect(OutboxLimits.maxEntries == limits["maxEntries"].whole)
        #expect(OutboxLimits.maxDiagnosticEntries == limits["maxDiagnosticEntries"].whole)
        #expect(OutboxLimits.batchSize == limits["batchSize"].whole)
        #expect(OutboxLimits.flushDelayMs == limits["flushDelayMs"].whole)
    }

    @Test("the cap keeps what the shared cases keep")
    func cap() throws {
        for row in try SharedCases.cases("outbox.json", "cap") {
            let entries = try row["entries"].items.map(entry)
            let kept = OutboxRules.cap(
                entries, max: row["max"].whole, maxDiagnostic: row["maxDiagnostic"].whole)
            #expect(ids(kept) == row["expectKept"].texts, Comment(rawValue: row.name))
        }
    }

    @Test("dedupe by id keeps the later entry in the earlier place")
    func dedupe() throws {
        for row in try SharedCases.cases("outbox.json", "dedupe") {
            let kept = OutboxRules.dedupeByID(try row["entries"].items.map(entry))
            let seen = kept.map { "\($0.event.eventID):\($0.event.type.rawValue)" }
            let want = row["expect"].items.map { "\($0["id"].text ?? ""):\($0["type"].text ?? "")" }
            #expect(seen == want, Comment(rawValue: row.name))
        }
    }

    @Test("the next batch is the oldest entries not yet tried")
    func batch() throws {
        for row in try SharedCases.cases("outbox.json", "batch") {
            let queue = try row["queue"].texts.map { try entry(.object(["id": .string($0)])) }
            let next = OutboxRules.nextBatch(
                queue, attempted: Set(row["attempted"].texts), size: row["size"].whole)
            #expect(ids(next) == row["expect"].texts, Comment(rawValue: row.name))
        }
    }

    @Test("only the signed-in user's entries are sent, and none are dropped before anyone is known")
    func owner() throws {
        for row in try SharedCases.cases("outbox.json", "owner") {
            let owner = row["owner"].text
            let entries = try row["entries"].items.map(entry)
            let sendable = entries.filter { OutboxRules.isOwned($0, by: owner) }
            #expect(ids(sendable) == row["expectSendable"].texts, Comment(rawValue: row.name))
            let kept = OutboxRules.keep(entries, for: owner)
            #expect(ids(kept) == row["expectKeptAfterSwitch"].texts, Comment(rawValue: row.name))
            let afterSignOut = OutboxRules.keepOpen(entries)
            #expect(
                ids(afterSignOut) == row["expectKeptAfterSignOut"].texts,
                Comment(rawValue: row.name))
        }
    }

    @Test("an event is open by its session marker and, for either, by whether anyone is signed in")
    func openClass() throws {
        for row in try SharedCases.cases("outbox.json", "open") {
            let typeName = try #require(row["type"].text, Comment(rawValue: row.name))
            let type = try #require(EventType(rawValue: typeName), Comment(rawValue: row.name))
            var payload: Payload = [:]
            if let screen = row["screen"].text { payload["screen"] = .string(screen) }
            if let area = row["area"].text { payload["area"] = .string(area) }
            #expect(
                OutboxRules.isOpen(
                    type: type, payload: payload.isEmpty ? nil : payload,
                    signedIn: row["signedIn"].flag ?? false) == row["expectOpen"].flag,
                Comment(rawValue: row.name))
        }
    }

    @Test("a save is held back inside the window and made at its end")
    func persistWindow() throws {
        let window = try SharedCases.load("outbox.json")["persistWindowMs"].whole
        #expect(OutboxPersistence.windowMs == window)
        for row in try SharedCases.cases("outbox.json", "persist") {
            let last = row["lastWriteMs"].number.map { Int($0) }
            #expect(
                OutboxPersistence.writeAllowed(
                    lastWriteMs: last, nowMs: row["nowMs"].whole, windowMs: window)
                    == row["expectAllowed"].flag,
                Comment(rawValue: row.name))
        }
    }

    @Test("the backoff is what the shared cases say")
    func backoff() throws {
        for row in try SharedCases.cases("retry.json", "backoff") {
            let wait = SendRetry.backoffMs(
                failedPasses: row["failedPasses"].whole, random: row["random"].number ?? 0)
            #expect(wait == row["expectMs"].whole, Comment(rawValue: row.name))
        }
    }

    private func failure(_ error: JSONValue) -> SendFailure {
        switch error["kind"].text {
        case "api": return .api(status: error["status"].whole)
        case "network": return .network
        default: return .other
        }
    }

    @Test("a failed send is dropped, kept or stops the pass as the shared cases say")
    func outcome() throws {
        let names: [String: SendOutcome] = [
            "dropped": .dropped, "retry": .retry, "offline": .offline, "sent": .sent,
        ]
        for row in try SharedCases.cases("retry.json", "outcome") {
            let outcome = SendRetry.outcome(of: failure(row["error"]))
            #expect(outcome == names[row["expect"].text ?? ""], Comment(rawValue: row.name))
        }
    }

    @Test("a flush waits for its retry time")
    func gate() throws {
        for row in try SharedCases.cases("retry.json", "gate") {
            let allowed = SendRetry.flushAllowed(
                retryAtMs: row["retryAtMs"].whole, nowMs: row["nowMs"].whole)
            #expect(allowed == row["expectFlushNow"].flag, Comment(rawValue: row.name))
        }
    }

    @Test("the event types and their routes match the event catalog and the shared paths")
    func types() throws {
        let events = try SharedCases.load("events.json")
        let catalog = try JSONDecoder().decode(
            JSONValue.self, from: try TestCases.eventCatalog())["events"].items
            .filter { $0["senders"]["server"].text == nil }
        #expect(EventType.allCases.map(\.rawValue) == catalog.map { $0["name"].text ?? "" })
        for entry in catalog {
            let type = try #require(EventType(rawValue: entry["name"].text ?? ""))
            #expect(type.isOperational == (entry["channel"].text == "operational"))
        }
        for type in EventType.allCases {
            let path = type.isOperational ? "operational" : "discovery"
            #expect(type.path == events["paths"][path].text)
        }
        #expect(OpenEventPoster.path == events["paths"]["open"].text)
    }

    @Test("the request body of an event is what the shared cases say")
    func wire() throws {
        for row in try SharedCases.cases("events.json", "wire") {
            let source = row["event"]
            let type = try #require(EventType(rawValue: source["type"].text ?? ""))
            var payload: Payload?
            if case .object(let fields) = source["payload"] { payload = fields }
            let event = ClientEvent(
                type: type, searchID: source["search_id"].text,
                correlationID: source["correlation_id"].text, payload: payload)
            let wire = WireEvent.make(
                from: event.withSession(row["sessionId"].text ?? ""),
                eventID: row["eventId"].text ?? "", occurredAt: row["occurredAt"].text ?? "")
            #expect(try asJSON(wire) == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("a screen view carries the screen name and its route pattern")
    func screenView() throws {
        for row in try SharedCases.cases("events.json", "screenView") {
            let screen = try #require(
                Screen(rawValue: row["screen"].text ?? ""), Comment(rawValue: row.name))
            let event = ClientEvent.screenView(screen)
            #expect(event.type == .screenView, Comment(rawValue: row.name))
            #expect(.object(event.payload ?? [:]) == row["expect"]["payload"])
        }
    }

    @Test("a screen shown with no session is built, and is open")
    func signedOutScreenIsOpen() {
        let signedOut = Screen.allCases.filter { !$0.isSignedIn }
        #expect(!signedOut.isEmpty)
        for screen in signedOut {
            let event = ClientEvent.screenView(screen)
            #expect(event.session == .anonymous, Comment(rawValue: screen.rawValue))
        }
        for screen in Screen.allCases where screen.isSignedIn {
            #expect(ClientEvent.screenView(screen).session == .required)
        }
    }

    @Test("a session rotates after more than thirty quiet minutes")
    func session() throws {
        for row in try SharedCases.cases("events.json", "session") {
            let rotates = SessionRules.rotates(
                lastActivityMs: row["lastActivityMs"].whole, nowMs: row["nowMs"].whole)
            #expect(rotates == row["expectRotates"].flag, Comment(rawValue: row.name))
        }
    }

    @Test("a session id differs by moment and by luck")
    func sessionIDs() {
        let base = SessionRules.makeID(nowMs: 1_000, random: 0.25)
        #expect(base != SessionRules.makeID(nowMs: 2_000, random: 0.25))
        #expect(base != SessionRules.makeID(nowMs: 1_000, random: 0.75))
    }

    private func hits(_ row: JSONValue) -> [ImpressionHit] {
        row["results"].items.map { result in
            ImpressionHit(
                resultSignature: result["result_signature"].text,
                provider: result["sources"].items.first?["provider"].text,
                confidence: result["confidence"].text)
        }
    }

    @Test("a result counts as seen from half in view")
    func visible() throws {
        let shared = try SharedCases.load("impressions.json")
        #expect(Impressions.visibleFrom == shared["visibleFrom"].number)
        for row in try SharedCases.cases("impressions.json", "visible") {
            let seen = Impressions.isVisible(ratio: row["ratio"].number ?? 0)
            #expect(seen == row["expect"].flag, Comment(rawValue: row.name))
        }
    }

    @Test("an impression is sent once per search, when something is in view")
    func emit() throws {
        for row in try SharedCases.cases("impressions.json", "emit") {
            let send = Impressions.shouldEmit(
                searchID: row["searchId"].text, emittedFor: row["emittedFor"].text,
                resultCount: row["resultCount"].whole, visibleCount: row["visibleCount"].whole)
            #expect(send == row["expect"].flag, Comment(rawValue: row.name))
        }
    }

    @Test("the rows carry position, first provider and confidence")
    func rows() throws {
        for row in try SharedCases.cases("impressions.json", "rows") {
            let event = try impression(searchID: "search-1", hits: hits(row))
            #expect(event.payload?["results"] == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("the impression is a results_shown event for the search")
    func event() throws {
        for row in try SharedCases.cases("impressions.json", "event") {
            let event = try impression(searchID: row["searchId"].text ?? "", hits: hits(row))
            let wire = WireEvent.make(from: event, eventID: "x", occurredAt: Self.occurredAt)
            var payload = wire.payload ?? [:]
            payload["elapsed_ms"] = nil
            #expect(wire.type == .resultsShown, Comment(rawValue: row.name))
            #expect(wire.searchID == row["expect"]["search_id"].text)
            #expect(.object(payload) == row["expect"]["payload"])
        }
    }
}
