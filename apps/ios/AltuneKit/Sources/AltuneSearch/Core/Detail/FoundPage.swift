struct FoundPage: Equatable, Sendable {
    let hit: Hit
    let listed: [Hit]

    init(hit: Hit, listed: [Hit] = []) {
        self.hit = hit
        self.listed = listed
    }

    init(_ page: AlbumPage) {
        self.init(hit: page.album, listed: page.tracks)
    }

    var hits: [Hit] {
        [hit] + listed
    }
}
