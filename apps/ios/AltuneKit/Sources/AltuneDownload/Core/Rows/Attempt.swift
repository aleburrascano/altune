package struct Attempt: Comparable, Sendable {
    private let number: Int

    package init?(_ number: Int?) {
        guard let number, number > 0 else { return nil }
        self.number = number
    }

    var next: Attempt? { Attempt(number &+ 1) }

    package static func < (older: Attempt, newer: Attempt) -> Bool {
        older.number < newer.number
    }
}
