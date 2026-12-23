import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

private actor Counter {
    private(set) var value = 0
    func bump() { value += 1 }
}

@MainActor
@Suite("Favourites are grouped, opened and removed", .timeLimit(.minutes(1)))
struct FavoritesTests {
    let rig = Rig()

    private static func entry(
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

    private static let source = HitSource(provider: "deezer", externalID: "42")

    @Test("favourites are grouped as artists, albums, songs, playlists, in the server's order")
    func groupsInOrder() {
        let list = FavoriteList(
            entries: [
                Self.entry("Song B", .track), Self.entry("Playlist", .playlist),
                Self.entry("Artist", .artist), Self.entry("Song A", .track),
                Self.entry("Album", .album),
            ], total: 5)

        let view = FavoritesView(list: list)

        #expect(view.groups.map(\.section) == [.artist, .album, .track, .playlist])
        #expect(view.groups[2].entries.map(\.title) == ["Song B", "Song A"])
        #expect(
            view.groups.map(\.title) == ["Artists", "Albums", "Songs", "Playlists"])
    }

    @Test("a group with no favourites is left out, and an unknown kind is skipped")
    func dropsEmptyGroups() {
        let list = FavoriteList(
            entries: [Self.entry("Song", .track), Self.entry("Mystery", nil)], total: 2)

        let view = FavoritesView(list: list)

        #expect(view.groups.map(\.section) == [.track])
        #expect(view.groups[0].entries.map(\.title) == ["Song"])
        #expect(!view.isEmpty)
    }

    @Test("no favourites is an empty view")
    func empty() {
        #expect(FavoritesView(list: FavoriteList(entries: [], total: 0)).isEmpty)
    }

    @Test("the count comes from the server's total")
    func countFromTotal() {
        let one = FavoritesView(list: FavoriteList(entries: [Self.entry("Song", .track)], total: 1))
        let many = FavoritesView(
            list: FavoriteList(entries: [Self.entry("Song", .track)], total: 12))

        #expect(one.countText == "1 favourite")
        #expect(many.countText == "12 favourites")
    }

    @Test("a favourite with a source opens its detail screen")
    func opensDetail() {
        let opening = Self.entry("Discovery", .album, subtitle: "Daft Punk", source: Self.source)
            .opening

        #expect(
            opening
                == .detail(
                    DetailTarget(kind: .album, source: Self.source, query: "Discovery Daft Punk")))
    }

    @Test("each kind with a detail screen opens it")
    func opensEachDetailKind() {
        let kinds = [
            (FavoriteSection.artist, DetailKind.artist), (.album, .album), (.track, .track),
        ]
        for (section, detail) in kinds {
            let opening = Self.entry("Name", section, source: Self.source).opening
            guard case .detail(let target) = opening else {
                Issue.record("\(section) did not open a detail")
                continue
            }
            #expect(target.kind == detail)
        }
    }

    @Test("a favourite saved with no source opens a search for its title and subtitle")
    func opensSearchWithoutSource() {
        let opening = Self.entry("Discovery", .album, subtitle: "Daft Punk").opening

        #expect(opening == .search("Discovery Daft Punk"))
    }

    @Test("a favourite with no subtitle searches for its title alone")
    func searchesTitleAlone() {
        #expect(Self.entry("Daft Punk", .artist).opening == .search("Daft Punk"))
    }

    @Test("a playlist opens a search even when it has a source")
    func playlistOpensSearch() {
        let opening = Self.entry("Mix", .playlist, subtitle: "Me", source: Self.source).opening

        #expect(opening == .search("Mix Me"))
    }

    @Test("the model loads the groups and the total")
    func modelLoads() async throws {
        await rig.favorites.holding([
            FavoriteEntry(
                key: "k1",
                ref: FavoriteRef(kind: .track, title: "Song") { $0.subtitle = "Ada" }),
            FavoriteEntry(
                key: "k2",
                ref: FavoriteRef(kind: .artist, title: "Ada")),
        ])
        let model = rig.feature.makeFavoritesModel()
        try #require(model.state == .loading)

        await model.load()

        #expect(model.state.value?.countText == "2 favourites")
        #expect(model.state.value?.groups.map(\.section) == [.artist, .track])
    }

    @Test("a failed load says so, and a retry loads")
    func modelFailsThenRetries() async throws {
        await rig.favorites.failList(with: .timedOut)
        let model = rig.feature.makeFavoritesModel()

        await model.load()
        try #require(model.state == .failed(.timedOut))

        await rig.favorites.failList(with: nil)
        await model.load()
        #expect(model.state.value?.isEmpty == true)
    }

    @Test("removing a favourite sends it to the server and reloads the list")
    func modelRemoves() async {
        let kept = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Keep"))
        let gone = FakeFavoritesServer.entry(
            FavoriteRef(kind: .album, title: "Gone") {
                $0.subtitle = "Ada"
                $0.source = Self.source
            })
        await rig.favorites.holding([kept, gone])
        let model = rig.feature.makeFavoritesModel()
        await model.load()

        await model.remove(gone)

        #expect(await rig.favorites.log.calls.contains(.remove(gone.ref)))
        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["Keep"])
        #expect(model.removeFailure == nil)
    }

    @Test("a removal the server refuses keeps the list and says so")
    func modelRemoveFails() async {
        let entry = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Song"))
        await rig.favorites.holding([entry])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        await rig.favorites.failChanges(with: .refused(.server))

        await model.remove(entry)

        #expect(model.state.value?.countText == "1 favourite")
        #expect(
            model.removeFailure
                == "Couldn't remove the favourite. The server had a problem. Try again.")
        #expect(model.state.value?.isRemoving(entry) == false)
    }

    @Test("a removal failure leaves once its entry leaves the list another way")
    func removalFailureLeavesWithItsEntry() async throws {
        let entry = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Song"))
        await rig.favorites.holding([entry])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        await rig.favorites.failChanges(with: .refused(.server))
        await model.remove(entry)
        try #require(model.removeFailure != nil)
        await rig.favorites.failChanges(with: nil)
        await rig.favorites.holding([])
        await model.refresh()
        try #require(model.state.value?.isEmpty == true)
        try #require(model.removeFailure == nil)

        await rig.favorites.holding([entry])
        await model.refresh()

        #expect(model.state.value?.countText == "1 favourite")
        #expect(model.removeFailure == nil)
    }

    @Test("a removal that ends well keeps another entry's removal failure on screen")
    func overlappingRemovalsKeepEachFailure() async throws {
        let first = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "First"))
        let second = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Second"))
        await rig.favorites.holding([first, second])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        let firstGate = Gate()
        let secondGate = Gate()
        await rig.favorites.holdChanges(behind: firstGate)

        let removingFirst = Task { await model.remove(first) }
        try await rig.favorites.log.waitForCalls(2)
        await rig.favorites.holdChanges(behind: secondGate)
        let removingSecond = Task { await model.remove(second) }
        try await rig.favorites.log.waitForCalls(3)
        await rig.favorites.failChanges(with: .refused(.server))
        await firstGate.open()
        await removingFirst.finished()
        await rig.favorites.failChanges(with: nil)
        await secondGate.open()
        await removingSecond.finished()

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["First"])
        #expect(
            model.removeFailure
                == "Couldn't remove the favourite. The server had a problem. Try again.")
    }

    @Test("a fallback search leaves Discover at its root, and a detail leaves it as it is")
    func searchResetsDiscoverPath() {
        let open = ["track", "album"]
        let target = DetailTarget(kind: .album, source: Self.source, query: "Discovery")

        #expect(FavoriteOpening.search("Mix").discoverPath(from: open).isEmpty)
        #expect(FavoriteOpening.detail(target).discoverPath(from: open) == open)
    }

    @Test("a removal tells Discover's favourites to look again, and a refused one does not")
    func removalNotifies() async throws {
        let entry = FakeFavoritesServer.entry(
            FavoriteRef(kind: .track, title: "Song"))
        await rig.favorites.holding([entry])
        let model = rig.feature.makeFavoritesModel()
        let told = Counter()
        model.onRemoved = { await told.bump() }
        await model.load()

        await rig.favorites.failChanges(with: .refused(.server))
        await model.remove(entry)
        try #require(await told.value == 0)

        await rig.favorites.failChanges(with: nil)
        await model.remove(entry)
        #expect(await told.value == 1)
    }

}

extension FavoritesTests {
    @Test("a favourite with a source but a name too short to find again opens a search")
    func shortNameOpensSearch() {
        let opening = Self.entry("A", .album, source: Self.source).opening

        #expect(opening == .search("A"))
    }
}

extension FavoritesTests {
    @Test(
        "every favourite of a known kind is kept once, in its group, in the server's order",
        arguments: Seeded.favouriteMixes(seed: 4481, count: 60)
    )
    func groupingKeepsEachFavouriteOnce(mix: FavouriteMix) {
        let entries = mix.sections.enumerated().map { index, section in
            FavoriteEntry(
                key: "k\(index)",
                ref: FavoriteRef(kind: .track, title: "T\(index)") { $0.section = section })
        }

        let view = FavoritesView(list: FavoriteList(entries: entries, total: entries.count))

        let grouped = view.groups.flatMap(\.entries)
        #expect(grouped.count == entries.filter { $0.section != nil }.count)
        #expect(Set(grouped.map(\.key)).count == grouped.count)
        for group in view.groups {
            #expect(!group.entries.isEmpty)
            #expect(group.entries == entries.filter { $0.section == group.section })
        }
        #expect(
            view.groups.map(\.section)
                == [FavoriteSection.artist, .album, .track, .playlist].filter { section in
                    entries.contains { $0.section == section }
                })
    }

    @Test(
        "a failed pull on a shown list keeps the list and says the refresh failed, and a good one clears it"
    )
    func failedPullShown() async throws {
        await rig.favorites.holding([Self.entry("Song", .track)])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        await rig.favorites.failList(with: .offline)

        await model.refresh()

        try #require(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["Song"])
        try #require(
            model.refreshFailure
                == "Couldn't refresh. You seem to be offline. Pull down to try again.")
        await rig.favorites.failList(with: nil)
        await model.refresh()
        #expect(model.refreshFailure == nil)
    }

    @Test(
        "a heart tap keeps a shown list failure until a read works, and shows it when its own read fails"
    )
    func heartTapKeepsListFailure() async throws {
        await rig.favorites.holding([Self.entry("Song", .track)])
        let feature = rig.feature
        let favourites = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await favourites.load()
        await rig.favorites.failList(with: .offline)
        await rows.loadFavorites()
        let shown = rows.listFailure

        await rows.toggleFavorite(Fixture.track("t2"))

        try #require(shown != nil)
        try #require(rows.listFailure == shown)
        await rig.favorites.failList(with: nil)
        await rows.toggleFavorite(Fixture.track("t2"))
        #expect(rows.listFailure == nil)
    }

    @Test("a remove whose own read fails keeps the list and says the refresh failed")
    func removeReadFailureShown() async throws {
        let song = Self.entry("Song", .track)
        await rig.favorites.holding([song, Self.entry("Other", .track)])
        let model = rig.feature.makeFavoritesModel()
        await model.load()
        await rig.favorites.failList(with: .offline)

        await model.remove(song)

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["Other"])
        #expect(
            model.refreshFailure
                == "Couldn't refresh. You seem to be offline. Pull down to try again.")
    }

    @Test("a favourites list that failed says why, and a cancelled one says nothing")
    func favouritesLoadMessage() {
        #expect(
            FailureMessage.favoritesLoad(.offline)
                == "Couldn't load your favourites. You seem to be offline. Try again.")
        #expect(FailureMessage.favoritesLoad(.cancelled) == nil)
        #expect(FailureMessage.favoritesLoad(nil) == nil)
        #expect(FailureMessage.favoritesLoad(after: .cancelled, shown: "shown") == "shown")
        #expect(FailureMessage.favoritesLoad(after: nil, shown: "shown") == nil)
        #expect(
            FailureMessage.favoritesLoad(after: .offline, shown: "shown")
                == "Couldn't load your favourites. You seem to be offline. Try again.")
    }
}

extension FavoritesTests {
    @Test(
        "the favourites screen shows the newest list read, or the one it asked for when none is newer"
    )
    func newestListShown() {
        func entry(_ key: String) -> FavoriteEntry {
            FavoriteEntry(
                key: FavoriteKey(key),
                ref: FavoriteRef(kind: .other, title: key) { $0.section = .track })
        }
        let own = FavoriteList(entries: [entry("a")], total: 1)
        let newest = FavoriteList(entries: [entry("b"), entry("c")], total: 2)

        #expect(
            FavoritesView.state(
                .loaded(own), newest: newest,
                hearts: FavoriteHearts(keys: nil, adds: FavoriteAdds(), removing: []))
                == .loaded(FavoritesView(list: newest)))
        #expect(
            FavoritesView.state(
                .loaded(own), newest: nil,
                hearts: FavoriteHearts(keys: nil, adds: FavoriteAdds(), removing: []))
                == .loaded(FavoritesView(list: own)))
    }
}
