import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite("A favourite that fails says what failed", .timeLimit(.minutes(1)))
struct FavoriteFailureTests {
    let rig = Rig()

    @Test("a removal the server refuses says it could not remove, not that it could not add")
    func removalFailureWords() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rig.favorites.holding([
            FavoriteEntry(
                key: try #require(hit.favoriteKey),
                ref: FavoriteRef(kind: .track, title: hit.title, subtitle: nil, imageURL: nil))
        ])
        await rows.loadFavorites()
        await rig.favorites.failChanges(with: .refused(.server))

        await rows.toggleFavorite(hit)

        #expect(rows.isFavorite(hit))
        #expect(
            rows.failure
                == "Couldn't remove \(hit.title) from favourites. The server had a problem. Try again."
        )
    }

    @Test("when the favourites cannot be read, nothing is changed and the person is told")
    func favouritesUnavailable() async {
        let rows = rig.rowActions()
        await rig.favorites.failList(with: .timedOut)

        await rows.toggleFavorite(Fixture.track("t1"))

        #expect(
            rows.failure
                == "Couldn't favourite Song t1. The server took too long to answer. Try again.")
        let changed = await rig.favorites.log.calls.contains {
            if case .list = $0 { return false }
            return true
        }
        #expect(!changed)
    }
}
