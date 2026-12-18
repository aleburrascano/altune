public struct ResultPick: Equatable, Sendable {
    public let hit: Hit
    public let position: Int
    public let wasTopResult: Bool
    public let searchID: SearchID?
    public let among: [Hit]
}
