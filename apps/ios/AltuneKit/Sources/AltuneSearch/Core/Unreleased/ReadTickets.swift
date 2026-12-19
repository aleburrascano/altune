import AltuneShared

package struct ReadTicket: Equatable, Sendable {
    package let number: Int
    package let query: String
}

package struct ReadTickets: Equatable, Sendable {
    private var latest = 0
    private var running = 0

    package init() {}

    package var isReading: Bool {
        running > 0
    }

    package mutating func issue(for query: String) -> ReadTicket {
        latest += 1
        running += 1
        return ReadTicket(number: latest, query: query)
    }

    package mutating func end(_ ticket: ReadTicket) {
        running -= 1
    }

    package func isNewest(_ ticket: ReadTicket, query: String) -> Bool {
        ticket.number == latest && ticket.query == query
    }

    package func isReplaced(_ ticket: ReadTicket, query: String) -> Bool {
        ticket.query != query
    }

    package func shows(_ ticket: ReadTicket, query: String, isCancelled: Bool) -> Bool {
        isNewest(ticket, query: query) && !isCancelled
    }

    package func waitsForNewest(_ ticket: ReadTicket, query: String) -> Bool {
        !isNewest(ticket, query: query) && !isReplaced(ticket, query: query)
    }

    package func failure(
        of ticket: ReadTicket, query: String, newest: RequestFailure?
    ) -> RequestFailure? {
        isReplaced(ticket, query: query) ? .cancelled : newest
    }
}
