import AltuneSearch

package enum Stamps {
    package static func taken(_ count: Int) -> [ReadAsked] {
        var counter = ReadCounter()
        return (0..<count).map { _ in counter.next() }
    }
}
