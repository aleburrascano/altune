import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private let unshownSave =
    "Saved. Couldn't show it yet. The server had a problem. Pull down to refresh."

@MainActor
@Suite(
    "Each reader stamps its read when it is asked, so a write that lands meanwhile stays shown",
    .timeLimit(.minutes(1)))
struct ReaderStampTests {
    let rig = Rig()

    @Test("a load more asked before an add keeps the add guarded when the add's own read fails")
    func loadMoreStamp() async throws {
        let first = Fixture.page([Fixture.track("t0")]) {
            $0.hasMore = true
            $0.searchID = "s-1"
        }
        let target = Fixture.track("t1")
        let second = Fixture.page([target]) {
            $0.offset = 1
            $0.searchID = "s-1"
        }
        await rig.search.onSearch { _ in first }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        let gate = Gate()
        let laterPages = Counter()
        await rig.search.onSearch { request in
            guard request.offset == 1 else { return .success(first) }
            guard await laterPages.next() == 1 else { return .failure(.refused(.server)) }
            await gate.pass()
            return .success(second)
        }

        let paging = Task { await results.loadMore() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(1, matching: { $0.isAdd })
        await gate.open()
        await ended(paging)
        await ended(saving)
        model.disappear()

        #expect(model.rows.row(for: target, at: 0).save?.state == .saving)
        #expect(model.rows.row(for: target, at: 0).error == unshownSave)
    }

    @Test("a download look asked before an add keeps the add guarded when the add's own read fails")
    func pollStamp() async throws {
        let pending = Fixture.track("p1", owned: Fixture.owned(.pending))
        let target = Fixture.track("t1")
        let page = Fixture.page([pending, target])
        await rig.search.onSearch { _ in page }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let gate = Gate()
        let looks = Counter()
        await rig.search.onSearch { _ in
            guard await looks.next() == 1 else { return .failure(.refused(.server)) }
            await gate.pass()
            return .success(page)
        }

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(1, matching: { $0.isAdd })
        await gate.open()
        await ended(saving)
        model.disappear()

        #expect(model.rows.row(for: target, at: 0).save?.state == .saving)
        #expect(model.rows.row(for: target, at: 0).error == unshownSave)
    }

    @Test("another save's read asked before an add keeps the add guarded when its own read fails")
    func saveReadStamp() async throws {
        let earlier = Fixture.track("t1")
        let target = Fixture.track("t2")
        let page = Fixture.page([earlier, target])
        await rig.search.onSearch { _ in page }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let gate = Gate()
        let reads = Counter()
        await rig.search.onSearch { _ in
            guard await reads.next() == 1 else { return .failure(.refused(.server)) }
            await gate.pass()
            return .success(page)
        }

        let savingEarlier = Task { await model.rows.save(earlier) }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(2, matching: { $0.isAdd })
        await gate.open()
        await ended(savingEarlier)
        await ended(saving)
        model.disappear()

        #expect(model.rows.row(for: target, at: 0).save?.state == .saving)
        #expect(model.rows.row(for: target, at: 0).error == unshownSave)
    }

    @Test(
        "an unreleased list read asked before an add keeps the add guarded when its own read fails")
    func unreleasedListStamp() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.artist("r1")]) }
        let model = rig.feature.makeUnreleasedList(
            try #require(DetailTarget(hit: Fixture.artist("r1"))))
        let song = UnreleasedHit(identityKey: IdentityKey("a"), title: "Leak a") {
            $0.versions = []
        }
        let list = UnreleasedList(items: [song])
        await rig.detail.set(unreleased: .success(list))
        await ended { await model.load() }
        let target = try #require(model.view.rows.first?.saveHit)
        let gate = Gate()
        await rig.detail.onUnreleasedAsked { _ in .success(list) }
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(
            2,
            matching: { $0.isArtistUnreleased })
        await rig.detail.onUnreleasedAsked { _ in .failure(.refused(.server)) }
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(1, matching: { $0.isAdd })
        await gate.open()
        await ended(pulling)
        await ended(saving)
        model.stop()

        #expect(model.view.rows.map(\.card) == [.saving])
        #expect(model.view.rows.map(\.error) == [unshownSave])
    }

    @Test("a favourites list asked before a remove does not bring the removed one back")
    func favouritesRemoveStamp() async throws {
        let first = FavoriteFixtures.entry("A", .track)
        let second = FavoriteFixtures.entry("B", .track)
        await rig.favorites.holding([first, second])
        let model = rig.feature.makeFavoritesModel()
        await ended { await model.load() }
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        await rig.favorites.failList(with: .refused(.server))
        let removing = Task { await model.remove(first) }
        try await eventually { model.state.value?.groups.flatMap(\.entries).map(\.title) == ["B"] }
        await gate.open()
        await ended(pulling)
        await ended(removing)

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["B"])
    }

    @Test(
        "a favourites list asked before an add shows the add once it lands, though the add's read fails"
    )
    func favouritesAddStamp() async throws {
        let first = FavoriteFixtures.entry("A", .track)
        await rig.favorites.holding([first])
        let feature = rig.feature
        let model = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await ended { await model.load() }
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        await rig.favorites.failList(with: .refused(.server))
        let adding = Task { await rows.toggleFavorite(Fixture.track("t2")) }
        try await eventually {
            model.state.value?.groups.flatMap(\.entries).map(\.title).contains("Song t2") == true
        }
        await gate.open()
        await ended(pulling)
        await ended(adding)

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["Song t2", "A"])
    }

    @Test("a read asked while Save all is in flight answers late and leaves the saved rows guarded")
    func saveAllStamp() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1"), Fixture.track("t2")]
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        let sending = Gate()
        let answering = Gate()
        let later = Gate()
        await rig.library.hold(behind: sending)

        let saving = Task { await model.saveAll() }
        try await rig.library.log.waitForCalls(2, matching: { $0.isAdd })
        await rig.detail.holdAlbumTracks(behind: answering)
        let pulling = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(2, matching: { $0.isAlbumTracks })
        await rig.detail.holdAlbumTracks(behind: later)
        await sending.open()
        try await eventually { model.saver.message != nil }
        await answering.open()
        try await rig.detail.log.waitForCalls(3, matching: { $0.isAlbumTracks })

        #expect(model.rows.row(for: tracks[0], at: 0).save?.state == .saving)
        #expect(model.rows.row(for: tracks[1], at: 0).save?.state == .saving)
        await later.open()
        await ended(pulling)
        await ended(saving)
    }
}
