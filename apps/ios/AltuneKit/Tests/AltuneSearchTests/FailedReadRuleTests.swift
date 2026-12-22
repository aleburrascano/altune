import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite("One rule says what a failed or cancelled read leaves on screen", .timeLimit(.minutes(1)))
struct FailedReadRuleTests {
    private let shown = Load<[Int]>.loaded([1])

    @Test("a failure over a shown list keeps the list and is reported")
    func overAList() {
        #expect(shown.after(.offline) == shown)
        #expect(shown.reports(.offline))
    }

    @Test("a failure with nothing shown shows the failure and is not reported")
    func overNothing() {
        #expect(Load<[Int]>.loading.after(.offline) == .failed(.offline))
        #expect(!Load<[Int]>.loading.reports(.offline))
    }

    @Test("a cancelled read leaves the screen as it was, a shown failure included")
    func cancelled() {
        let failed = Load<[Int]>.failed(.refused(.server))

        #expect(failed.after(.cancelled) == failed)
        #expect(Load<[Int]>.loading.after(.cancelled) == .loading)
        #expect(shown.after(.cancelled) == shown)
        #expect(!shown.reports(.cancelled))
    }

    @Test("a detail lookup reports a failure only over a found hit")
    func lookup() {
        let track = Fixture.track("t1")

        #expect(ResolutionPhase.ready(track).reports(.offline))
        #expect(!ResolutionPhase.loading.reports(.offline))
        #expect(!ResolutionPhase.ready(track).reports(.cancelled))
    }

    @Test("a cancelled next page leaves load more idle, a failed one says why")
    func morePages() {
        #expect(MorePages.loading.after(.cancelled) == .idle)
        #expect(
            MorePages.loading.after(.offline)
                == .failed(Strings.Search.LoadMore.failed(reason: RequestFailure.offline.reason)))
    }

    @Test("a read again drops a failed next page once no next page is left, and nothing else")
    func morePagesAfterReread() {
        let failed = MorePages.failed("offline")

        #expect(failed.after(reread: false) == .idle)
        #expect(failed.after(reread: true) == failed)
        #expect(MorePages.loading.after(reread: false) == .loading)
        #expect(MorePages.loading.after(reread: true) == .loading)
        #expect(MorePages.idle.after(reread: false) == .idle)
        #expect(MorePages.idle.after(reread: true) == .idle)
    }

    @Test("an enrichment read with a cancelled half is not kept, so it is asked again")
    func enrichment() {
        #expect(Enrichment.read(year: .failure(.cancelled), guests: .success(["A"])) == nil)
        #expect(Enrichment.read(year: .success(1999), guests: .failure(.cancelled)) == nil)
        #expect(
            Enrichment.read(year: .success(1999), guests: .failure(.offline))
                == Enrichment(releaseYear: 1999, lookedUpGuests: []))
    }

    @Test("a lookup is read again only when it is not the one already read")
    func needsRead() throws {
        let lookup = try #require(EnrichmentLookup(hit: Fixture.track("t1")))
        let other = try #require(EnrichmentLookup(hit: Fixture.track("t2")))

        #expect(lookup.needsRead(after: nil))
        #expect(lookup.needsRead(after: other))
        #expect(!lookup.needsRead(after: lookup))
    }

    @Test("tickets say whether a read is running and which one is newest")
    func tickets() {
        var tickets = ReadTickets()
        let first = tickets.issue(for: "a")
        let second = tickets.issue(for: "a")

        #expect(tickets.isReading)
        tickets.end(first)
        #expect(tickets.isReading)
        tickets.end(second)
        #expect(!tickets.isReading)
        #expect(!tickets.isNewest(first, query: "a"))
        #expect(tickets.isNewest(second, query: "a"))
    }
}
