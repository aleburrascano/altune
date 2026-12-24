package struct ReadWatch: Hashable, Sendable {
    let number: Int
}

package struct ReadWatches<Site: Hashable> {
    private struct Watch {
        let id: ReadWatch
        let site: Site
        let count: Int
    }

    private var watches: [Watch] = []
    private var issued = 0

    package init() {}

    package mutating func watch(for count: Int, at site: Site, waiting: Int) -> ReadWatch? {
        guard waiting < count else { return nil }
        issued += 1
        let id = ReadWatch(number: issued)
        watches.append(Watch(id: id, site: site, count: count))
        return id
    }

    package mutating func removeMet(_ waiting: (Site) -> Int) -> [ReadWatch] {
        let isMet = { (watch: Watch) in waiting(watch.site) >= watch.count }
        let met = watches.filter(isMet)
        watches.removeAll(where: isMet)
        return met.map(\.id)
    }
}
