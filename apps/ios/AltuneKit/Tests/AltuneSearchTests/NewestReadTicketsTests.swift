import AltuneSearch
import Testing

@Suite("Only the newest read for the text shown is applied", .timeLimit(.minutes(1)))
struct NewestReadTicketsTests {
    @Test("an older read is not the newest")
    func olderIsNot() {
        var tickets = NewestReadTickets()
        let older = tickets.issue(for: "x")
        let newer = tickets.issue(for: "x")

        #expect(!tickets.isNewest(older, query: "x"))
        #expect(tickets.isNewest(newer, query: "x"))
    }

    @Test("a read for text no longer shown is not the newest")
    func otherText() {
        var tickets = NewestReadTickets()
        let ticket = tickets.issue(for: "x")

        #expect(!tickets.isNewest(ticket, query: "y"))
    }

    @Test(
        "a read replaced by other text fails as cancelled, an overtaken one gives the newest outcome"
    )
    func replacedReads() {
        var tickets = NewestReadTickets()
        let ticket = tickets.issue(for: "a")

        #expect(tickets.isReplaced(ticket, query: "b"))
        #expect(!tickets.isReplaced(ticket, query: "a"))
        #expect(tickets.failure(of: ticket, query: "b", newest: nil) == .cancelled)
        #expect(tickets.failure(of: ticket, query: "a", newest: .offline) == .offline)
    }

    @Test("an older read of the same text waits for the newest, and a read of other text does not")
    func waitsForNewest() {
        var tickets = NewestReadTickets()
        let older = tickets.issue(for: "a")
        let newest = tickets.issue(for: "a")

        #expect(tickets.waitsForNewest(older, query: "a"))
        #expect(!tickets.waitsForNewest(newest, query: "a"))
        #expect(!tickets.waitsForNewest(older, query: "b"))
    }

    @Test("a read is running while one issued read has not ended")
    func isReading() {
        var tickets = NewestReadTickets()
        _ = tickets.issue(for: "a")
        _ = tickets.issue(for: "a")

        tickets.end()

        #expect(tickets.isReading)
    }

    @Test("no read is running once every issued read has ended")
    func noneReading() {
        var tickets = NewestReadTickets()
        _ = tickets.issue(for: "a")
        _ = tickets.issue(for: "a")

        tickets.end()
        tickets.end()

        #expect(!tickets.isReading)
    }
}
