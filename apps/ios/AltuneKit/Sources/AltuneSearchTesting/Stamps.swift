import AltuneSearch

@MainActor
package enum Stamps {
    package static func taken(_ count: Int) async -> [ReadAsked] {
        let counter = ReadCounter()
        return (0..<count).map { _ in counter.next() }
    }
}
