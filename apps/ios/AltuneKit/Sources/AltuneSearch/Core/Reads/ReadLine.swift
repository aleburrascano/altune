package struct ReadMember: Hashable, Sendable {
    let number: Int

    package init(_ number: Int) {
        self.number = number
    }
}

package enum ReadPlace: Equatable, Sendable {
    case reads
    case waits(ReadMember)
}

package struct ReadHandOff: Equatable, Sendable {
    package let ending: [ReadMember]
    package let next: ReadMember?

    package init(ending: [ReadMember], next: ReadMember?) {
        self.ending = ending
        self.next = next
    }
}

package struct ReadLine<Site: Hashable>: Equatable {
    private struct Place: Equatable {
        let site: Site
        var members: [ReadMember]
    }

    private var isReading = false
    private var waiting: [Place] = []
    private var riders: Place?
    private var issued = 0

    package init() {}

    package mutating func ask(at site: Site) -> ReadPlace {
        guard isReading else {
            isReading = true
            return .reads
        }
        issued += 1
        let member = ReadMember(issued)
        if let index = waiting.firstIndex(where: { $0.site == site }) {
            waiting[index].members.append(member)
        } else {
            waiting.append(Place(site: site, members: [member]))
        }
        return .waits(member)
    }

    package mutating func leave(_ member: ReadMember) {
        for index in waiting.indices {
            waiting[index].members.removeAll { $0 == member }
        }
        waiting.removeAll { $0.members.isEmpty }
        riders?.members.removeAll { $0 == member }
    }

    package func waiting(at site: Site) -> Int {
        let places = waiting.filter { $0.site == site }
        let riding = riders.map { $0.site == site ? $0.members.count : 0 } ?? 0
        return places.reduce(riding) { $0 + $1.members.count }
    }

    package mutating func endRead() -> ReadHandOff {
        handOff(ending: riders?.members ?? [])
    }

    package mutating func cancelRead() -> ReadHandOff {
        rejoinRiders()
        return handOff(ending: [])
    }

    private mutating func handOff(ending: [ReadMember]) -> ReadHandOff {
        riders = nil
        guard !waiting.isEmpty else {
            isReading = false
            return ReadHandOff(ending: ending, next: nil)
        }
        var place = waiting.removeFirst()
        let next = place.members.removeLast()
        riders = place
        return ReadHandOff(ending: ending, next: next)
    }

    private mutating func rejoinRiders() {
        guard let riders, !riders.members.isEmpty else { return }
        var front = riders
        if let index = waiting.firstIndex(where: { $0.site == riders.site }) {
            front.members += waiting.remove(at: index).members
        }
        waiting.insert(front, at: 0)
    }
}
