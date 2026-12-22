package struct WriteOrder<Key: Hashable & Sendable>: Equatable, Sendable {
    private var writing: Set<Key> = []
    private var landed: [Key: ReadAsked] = [:]

    package init() {}

    package var landings: Int {
        landed.count
    }

    package mutating func forgetLandings(notAfter oldestOpenRead: ReadAsked?) {
        landed = landed.filter { _, landing in
            oldestOpenRead.map { $0.number < landing.number } ?? false
        }
    }

    package mutating func begin(_ key: Key) {
        writing.insert(key)
    }

    package mutating func land(_ key: Key, at landing: ReadAsked) {
        writing.remove(key)
        landed[key] = landing
    }

    package func answers(_ read: ReadAsked, for key: Key) -> Bool {
        guard !writing.contains(key) else { return false }
        guard let write = landed[key] else { return true }
        return write.number < read.number
    }

    package func answered(by read: ReadAsked, among keys: [Key]) -> [Key] {
        keys.filter { answers(read, for: $0) }
    }

    package func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        let held = writing.union(landed.keys).filter { !answers(read, for: $0) }
        return listed.subtracting(held).union((shown ?? []).intersection(held))
    }
}
