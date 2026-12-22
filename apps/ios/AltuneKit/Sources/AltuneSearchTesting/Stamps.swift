import AltuneSearch

@MainActor
package enum Stamps {
    package static func taken(_ count: Int) async -> [ReadAsked] {
        let clock = ReadClock()
        return (0..<count).map { _ in clock.now() }
    }
}
