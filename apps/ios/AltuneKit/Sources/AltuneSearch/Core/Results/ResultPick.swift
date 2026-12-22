public struct ResultPick: Equatable, Sendable {
    public let hit: Hit
    public let position: Int
    package let wasTopResult: Bool
    public let searchID: SearchID?
    public let among: [Hit]

    package init(_ hit: Hit, among hits: [Hit], on page: SearchPage?) {
        self.hit = hit
        position = hits.firstIndex(of: hit) ?? 0
        wasTopResult = page?.isTop(hit) == true
        searchID = page?.searchID
        among = hits
    }
}
