import AltuneSearch

@MainActor
package enum Stamps {
    package static func taken(_ count: Int) async -> [ReadAsked] {
        let counter = ReadCounter()
        var stamps: [ReadAsked] = []
        for _ in 0..<count {
            stamps.append(await counter.read { $0 })
        }
        return stamps
    }
}
