import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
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

        #expect(rows.row(for: hit, at: 0).favorite.isOn)
        #expect(
            rows.row(for: hit, at: 0).error
                == "Couldn't remove \(hit.title) from favourites. The server had a problem. Try again."
        )
    }

    @Test("when the favourites cannot be read, nothing is changed and the person is told")
    func favouritesUnavailable() async {
        let rows = rig.rowActions()
        await rig.favorites.failList(with: .timedOut)

        let hit = Fixture.track("t1")

        await rows.toggleFavorite(hit)

        #expect(
            rows.row(for: hit, at: 0).error
                == "Couldn't favourite Song t1. The server took too long to answer. Try again.")
        let changed = await rig.favorites.log.calls.contains {
            if case .list = $0 { return false }
            return true
        }
        #expect(!changed)
    }

    @Test(
        "an add says nothing once added, that favourites are full, or why it failed; a remove says why"
    )
    func favouriteMessages() {
        let hit = Fixture.track("t1")
        let reason = RequestFailure.offline.reason

        #expect(hit.favoriteMessage(added: .success(.added)) == nil)
        #expect(hit.favoriteMessage(added: .success(.full)) == Strings.Search.Favorite.Full.failed)
        #expect(
            hit.favoriteMessage(added: .failure(.offline))
                == Strings.Search.Favorite.Item.failed(title: hit.title, reason: reason))
        #expect(hit.favoriteMessage(added: .failure(.cancelled)) == nil)
        #expect(hit.favoriteMessage(removed: nil) == nil)
        #expect(
            hit.favoriteMessage(removed: .offline)
                == Strings.Search.Favorite.Remove.failed(title: hit.title, reason: reason))
        #expect(FailureMessage.favoriteRemove(.cancelled) == nil)
        #expect(
            FailureMessage.favoriteRemove(.offline)
                == Strings.Favorites.Remove.failed(reason: reason))
    }
}
