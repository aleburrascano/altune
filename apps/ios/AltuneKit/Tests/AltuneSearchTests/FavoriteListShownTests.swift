import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import Testing

@Suite(
    "A favourites list shows the entries still favourited, with the adds that landed",
    .timeLimit(.minutes(1)))
struct FavoriteListShownTests {
    @Test(
        "a favourites list keeps the shown keys, adds the landed adds it did not list, and counts both"
    )
    func favouritesKept() {
        let first = FakeFavoritesServer.entry(
            FavoriteRef(
                kind: .other, title: "A", subtitle: nil, imageURL: nil, source: nil, section: .track
            ))
        let second = FakeFavoritesServer.entry(
            FavoriteRef(
                kind: .other, title: "B", subtitle: nil, imageURL: nil, source: nil, section: .track
            ))
        let list = FavoriteList(entries: [first, second], total: 5)

        let none = FavoriteAdds()
        #expect(
            list.shown(keys: [second.key], adds: none) == FavoriteList(entries: [second], total: 4))
        #expect(list.shown(keys: nil, adds: none) == list)
        let third = FakeFavoritesServer.entry(
            FavoriteRef(
                kind: .other, title: "C", subtitle: nil, imageURL: nil, source: nil, section: .track
            ))
        let landed = none.after(.added, adding: third)
        #expect(
            list.shown(keys: [second.key, third.key], adds: landed)
                == FavoriteList(entries: [third, second], total: 5))
        #expect(
            list.shown(keys: [second.key], adds: landed)
                == FavoriteList(entries: [second], total: 4))
        #expect(none.after(.full, adding: third) == none)
        #expect(landed.dropping([third.key]) == none)
        #expect(
            list.shown(keys: [first.key], adds: none.after(.added, adding: first))
                == FavoriteList(entries: [first], total: 4))
    }

    @Test("an add landing again for a key keeps one entry for it, the newest, at the front")
    func addLandsAgain() {
        let key = FavoriteKey("k")
        let older = FavoriteEntry(
            key: key,
            ref: FavoriteRef(
                kind: .other, title: "Old", subtitle: nil, imageURL: nil, source: nil,
                section: .track))
        let newer = FavoriteEntry(
            key: key,
            ref: FavoriteRef(
                kind: .other, title: "New", subtitle: nil, imageURL: nil, source: nil,
                section: .track))
        let other = FavoriteEntry(
            key: FavoriteKey("o"),
            ref: FavoriteRef(
                kind: .other, title: "O", subtitle: nil, imageURL: nil, source: nil,
                section: .track))
        let list = FavoriteList(entries: [other], total: 3)

        let adds = FavoriteAdds().after(.added, adding: older).after(.added, adding: newer)

        #expect(adds.keys == [key])
        #expect(
            list.shown(keys: [key, other.key], adds: adds)
                == FavoriteList(entries: [newer, other], total: 4))
    }

    @Test("adds that landed show newest first, ahead of the entries the list kept")
    func newestAddFirst() {
        func entry(_ key: String) -> FavoriteEntry {
            FavoriteEntry(
                key: FavoriteKey(key),
                ref: FavoriteRef(
                    kind: .other, title: key, subtitle: nil, imageURL: nil, source: nil,
                    section: .track))
        }
        let first = entry("a")
        let second = entry("b")
        let kept = entry("o")
        let list = FavoriteList(entries: [kept], total: 3)

        let adds = FavoriteAdds().after(.added, adding: first).after(.added, adding: second)

        #expect(adds.keys == [second.key, first.key])
        #expect(
            list.shown(keys: [first.key, second.key, kept.key], adds: adds)
                == FavoriteList(entries: [second, first, kept], total: 5))
    }

    @Test(
        "the favourites screen shows the newest list read, or the one it asked for when none is newer"
    )
    func newestListShown() {
        func entry(_ key: String) -> FavoriteEntry {
            FavoriteEntry(
                key: FavoriteKey(key),
                ref: FavoriteRef(
                    kind: .other, title: key, subtitle: nil, imageURL: nil, source: nil,
                    section: .track))
        }
        let own = FavoriteList(entries: [entry("a")], total: 1)
        let newest = FavoriteList(entries: [entry("b"), entry("c")], total: 2)

        #expect(
            FavoritesView.state(.loaded(own), newest: newest, keys: nil, adds: FavoriteAdds())
                == .loaded(FavoritesView(list: newest)))
        #expect(
            FavoritesView.state(.loaded(own), newest: nil, keys: nil, adds: FavoriteAdds())
                == .loaded(FavoritesView(list: own)))
    }
}
