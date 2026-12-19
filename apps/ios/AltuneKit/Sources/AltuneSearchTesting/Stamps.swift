import AltuneSearch

@MainActor
package enum Stamps {
    package static func taken(_ count: Int) async -> [ReadAsked] {
        let queue = ReadQueue(readClock: ReadClock())
        var taken: [ReadAsked] = []
        for _ in 0..<count {
            await queue.run { asked in
                taken.append(asked)
                return ReadEnded.read
            }
        }
        return taken
    }
}
