package struct ReadAsked: Equatable, Sendable {
    fileprivate let number: Int
}

package struct WriteOrder<Key: Hashable & Sendable>: Equatable, Sendable {
    private var clock = 0
    private var writing: Set<Key> = []
    private var landed: [Key: Int] = [:]

    package init() {}

    package mutating func ask() -> ReadAsked {
        clock += 1
        return ReadAsked(number: clock)
    }

    package mutating func begin(_ key: Key) {
        writing.insert(key)
    }

    package mutating func land(_ key: Key) {
        clock += 1
        writing.remove(key)
        landed[key] = clock
    }

    package func answers(_ read: ReadAsked, for key: Key) -> Bool {
        guard !writing.contains(key) else { return false }
        guard let write = landed[key] else { return true }
        return write < read.number
    }

    package func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        let held = writing.union(landed.keys).filter { !answers(read, for: $0) }
        return listed.subtracting(held).union((shown ?? []).intersection(held))
    }
}
