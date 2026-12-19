package struct ReadTicket: Equatable, Sendable {
    package let number: Int
    package let query: String
}

package struct ReadTickets: Equatable, Sendable {
    private var latest = 0

    package init() {}

    package mutating func issue(for query: String) -> ReadTicket {
        latest += 1
        return ReadTicket(number: latest, query: query)
    }

    package func isNewest(_ ticket: ReadTicket, query: String) -> Bool {
        ticket.number == latest && ticket.query == query
    }
}
