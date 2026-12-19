import AltuneSearch
import Testing

@Suite("Only the newest read for the text shown is applied")
struct ReadTicketsTests {
    @Test("an older read is not the newest")
    func olderIsNot() {
        var tickets = ReadTickets()
        let older = tickets.issue(for: "x")
        let newer = tickets.issue(for: "x")

        #expect(!tickets.isNewest(older, query: "x"))
        #expect(tickets.isNewest(newer, query: "x"))
    }

    @Test("a read for text no longer shown is not the newest")
    func otherText() {
        var tickets = ReadTickets()
        let ticket = tickets.issue(for: "x")

        #expect(!tickets.isNewest(ticket, query: "y"))
    }
}
