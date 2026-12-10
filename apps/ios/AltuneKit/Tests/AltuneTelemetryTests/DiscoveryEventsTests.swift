import AltuneTelemetry
import Foundation
import Testing

/// The discovery event rules, read from the files the web tests run.
@Suite(.timeLimit(.minutes(1)))
struct DiscoveryEventsTests {
    private func ranked(_ row: JSONValue) -> RankedResult {
        RankedResult(
            kind: row["kind"].text ?? "", provider: row["provider"].text,
            externalID: row["externalId"].text, resultSignature: row["resultSignature"].text)
    }

    private func rankedList(_ value: JSONValue) -> [RankedResult] {
        value.items.map(ranked)
    }

    /// An event as a case writes it: `type`, `search_id` when there is one, and `payload`.
    private func json(_ event: ClientEvent?) -> JSONValue {
        guard let event else { return .null }
        var fields: [String: JSONValue] = ["type": .string(event.type.rawValue)]
        if let searchID = event.searchID { fields["search_id"] = .string(searchID) }
        if let payload = event.payload { fields["payload"] = .object(payload) }
        return .object(fields)
    }

    @Test("a tap carries what was tapped and its place in the whole list")
    func resultClicked() throws {
        let rows = try SharedCases.cases("discovery-events.json", "resultClicked")
        #expect(!rows.isEmpty)
        for row in rows {
            let tapped = TappedResult(
                result: ranked(row["tapped"]), title: row["tapped"]["title"].text ?? "",
                subtitle: row["tapped"]["subtitle"].text,
                confidence: row["tapped"]["confidence"].text)
            let event = DiscoveryEvents.resultClicked(
                searchID: row["searchId"].text, tapped: tapped,
                rowPosition: row["rowPosition"].whole, ranked: rankedList(row["ranked"]))
            #expect(json(event) == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("the rank of a tapped result is the same one the web finds")
    func rank() throws {
        let rows = try SharedCases.cases("discovery-events.json", "rank")
        #expect(!rows.isEmpty)
        for row in rows {
            let found = DiscoveryEvents.rank(
                of: ranked(row["tapped"]), in: rankedList(row["ranked"]))
            #expect(found == row["expect"].whole, Comment(rawValue: row.name))
        }
    }

    @Test("a library add carries the track and its signature")
    func libraryAdd() throws {
        let rows = try SharedCases.cases("discovery-events.json", "libraryAdd")
        #expect(!rows.isEmpty)
        for row in rows {
            let added = row["added"]
            let event = DiscoveryEvents.libraryAdd(
                searchID: row["searchId"].text,
                added: LibraryAdd(
                    title: added["title"].text ?? "", artist: added["artist"].text ?? "",
                    album: added["album"].text, year: added["year"].number.map { Int($0) },
                    resultSignature: added["resultSignature"].text))
            #expect(json(event) == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("a wrong album report carries the track as shown")
    func wrongAlbum() throws {
        let rows = try SharedCases.cases("discovery-events.json", "wrongAlbum")
        #expect(!rows.isEmpty)
        for row in rows {
            let report = row["report"]
            let payload = DiscoveryEvents.wrongAlbumPayload(
                WrongAlbum(
                    kind: report["kind"].text ?? "", title: report["title"].text ?? "",
                    subtitle: report["subtitle"].text, album: report["album"].text,
                    resultSignature: report["resultSignature"].text))
            #expect(.object(payload) == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("a failed search names its source and what the refusal said, and a cancel says nothing")
    func searchFailed() throws {
        let rows = try SharedCases.cases("discovery-events.json", "searchFailed")
        #expect(!rows.isEmpty)
        for row in rows {
            let error = row["error"]
            let kind: ErrorKind = error["kind"].text == "cancelled" ? .cancelled : .failure
            let source = try #require(QueryFailureSource(rawValue: row["source"].text ?? ""))
            let event = DiscoveryEvents.searchFailed(
                source: source, kind: kind, status: error["status"].number.map { Int($0) },
                correlationID: error["correlationId"].text)
            #expect(json(event) == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("a degraded search lists only the providers that did not answer well")
    func searchDegraded() throws {
        let rows = try SharedCases.cases("discovery-events.json", "searchDegraded")
        #expect(!rows.isEmpty)
        for row in rows {
            let providers = row["providers"].items.map {
                ProviderOutcome(
                    provider: $0["provider"].text ?? "", status: $0["status"].text ?? "")
            }
            let event = DiscoveryEvents.searchDegraded(
                searchID: row["searchId"].text, resultCount: row["resultCount"].whole,
                providers: providers)
            #expect(json(event) == row["expect"], Comment(rawValue: row.name))
        }
    }

    @Test("a listen event carries the track and the whole milliseconds listened")
    func listen() throws {
        let rows = try SharedCases.cases("discovery-events.json", "listen")
        #expect(!rows.isEmpty)
        for row in rows {
            let track = row["track"]
            let type = try #require(ListenSignalType(rawValue: row["type"].text ?? ""))
            let listened = ListenedTrack(
                title: track["title"].text ?? "", artist: track["artist"].text ?? "",
                sourceKind: track["sourceKind"].text == "preview" ? .preview : .library,
                trackID: track["trackId"].text, surface: track["surface"].text,
                resultSignature: track["resultSignature"].text, searchID: track["searchId"].text)
            let event = DiscoveryEvents.listen(
                type, track: listened, dwellMs: row["dwellMs"].number)
            #expect(json(event) == row["expect"], Comment(rawValue: row.name))
        }
    }
}
