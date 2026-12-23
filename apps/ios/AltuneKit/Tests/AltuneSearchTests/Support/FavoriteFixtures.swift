import AltuneSearch
import AltuneSearchTesting

enum FavoriteFixtures {
    static let source = HitSource(provider: "deezer", externalID: "42")

    static func entry(
        _ title: String,
        _ section: FavoriteSection?,
        _ fill: (inout FavoriteRef) -> Void = { _ in }
    ) -> FavoriteEntry {
        FakeFavoritesServer.entry(
            FavoriteRef(kind: .other, title: title) {
                $0.section = section
                fill(&$0)
            })
    }
}
