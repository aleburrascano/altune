import AltuneSearch
import AltuneSearchTesting

enum FavoriteFixtures {
    static let source = HitSource(provider: "deezer", externalID: "42")

    static func entry(
        _ title: String,
        _ section: FavoriteSection?,
        subtitle: String? = nil,
        source: HitSource? = nil
    ) -> FavoriteEntry {
        FakeFavoritesServer.entry(
            FavoriteRef(kind: .other, title: title) {
                $0.subtitle = subtitle
                $0.source = source
                $0.section = section
            })
    }
}
