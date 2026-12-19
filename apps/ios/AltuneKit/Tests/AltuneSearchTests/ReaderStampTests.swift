import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private actor Counter {
    private var made = 0

    func next() -> Int {
        made += 1
        return made
    }
}

private func isSearch(_ call: FakeSearchServer.Call) -> Bool {
    if case .search = call { return true }
    return false
}

private func isAdd(_ call: FakeLibraryServer.Call) -> Bool {
    if case .add = call { return true }
    return false
}

private func isFavoriteAdd(_ call: FakeFavoritesServer.Call) -> Bool {
    if case .add = call { return true }
    return false
}

private func isAlbumTracks(_ call: FakeDetailServer.Call) -> Bool {
    if case .albumTracks = call { return true }
    return false
}

private func isRemove(_ call: FakeFavoritesServer.Call) -> Bool {
    if case .remove = call { return true }
    return false
}

private func favorite(_ title: String) -> FavoriteEntry {
    FakeFavoritesServer.entry(
        FavoriteRef(
            kind: .other, title: title, subtitle: nil, imageURL: nil, source: nil,
            section: .track))
}

@MainActor
@Suite(
    "Each reader stamps its read when it is asked, so a write that lands meanwhile stays shown",
    .timeLimit(.minutes(1)))
struct ReaderStampTests {
    let rig = Rig()

    @Test("a load more asked before an add keeps the add guarded when the add's own read fails")
    func loadMoreStamp() async throws {
        let first = Fixture.page([Fixture.track("t0")], hasMore: true, searchID: "s-1")
        let target = Fixture.track("t1")
        let second = Fixture.page([target], offset: 1, searchID: "s-1")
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
        try await rig.search.log.waitForCalls(2, matching: isSearch)
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(1, matching: isAdd)
        await gate.open()
        await ended(paging)
        await ended(saving)
        results.stopPolling()

        #expect(!model.rows.canSave(target))
        #expect(model.rows.error(for: target) != nil)
    }

    @Test("a download look asked before an add keeps the add guarded when the add's own read fails")
    func pollStamp() async throws {
        let pending = Fixture.track("p1", owned: Fixture.owned(.pending))
        let target = Fixture.track("t1")
        let page = Fixture.page([pending, target])
        await rig.search.onSearch { _ in page }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        let gate = Gate()
        let looks = Counter()
        await rig.search.onSearch { _ in
            guard await looks.next() == 1 else { return .failure(.refused(.server)) }
            await gate.pass()
            return .success(page)
        }

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: isSearch)
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(1, matching: isAdd)
        await gate.open()
        await ended(saving)
        results.stopPolling()

        #expect(!model.rows.canSave(target))
        #expect(model.rows.error(for: target) != nil)
    }

    @Test("another save's read asked before an add keeps the add guarded when its own read fails")
    func saveReadStamp() async throws {
        let earlier = Fixture.track("t1")
        let target = Fixture.track("t2")
        let page = Fixture.page([earlier, target])
        await rig.search.onSearch { _ in page }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        let gate = Gate()
        let reads = Counter()
        await rig.search.onSearch { _ in
            guard await reads.next() == 1 else { return .failure(.refused(.server)) }
            await gate.pass()
            return .success(page)
        }

        let savingEarlier = Task { await model.rows.save(earlier) }
        try await rig.search.log.waitForCalls(2, matching: isSearch)
        let saving = Task { await model.rows.save(target) }
        try await rig.library.log.waitForCalls(2, matching: isAdd)
        await gate.open()
        await ended(savingEarlier)
        await ended(saving)
        results.stopPolling()

        #expect(!model.rows.canSave(target))
        #expect(model.rows.error(for: target) != nil)
    }

    @Test(
        "an unreleased list read asked before an add keeps the add guarded when its own read fails")
    func unreleasedListStamp() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.artist("r1")]) }
        let model = rig.feature.makeUnreleasedList(
            try #require(DetailTarget(hit: Fixture.artist("r1"))))
        let song = UnreleasedHit(identityKey: IdentityKey("a"), title: "Leak a", versions: [])
        let list = UnreleasedList(items: [song], isPending: false)
        await rig.detail.set(unreleased: .success(list))
        await ended { await model.load() }
        let target = UnreleasedRowValue(song).saveHit
        let gate = Gate()
        await rig.detail.onUnreleasedAsked { _ in .success(list) }
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(
            2,
            matching: {
                if case .artistUnreleased = $0 { return true }
                return false
            })
        await rig.detail.onUnreleasedAsked { _ in .failure(.refused(.server)) }
        let saving = Task { await model.actions.save(target) }
        try await rig.library.log.waitForCalls(1, matching: isAdd)
        await gate.open()
        await ended(pulling)
        await ended(saving)
        model.stop()

        #expect(!model.actions.canSave(target))
        #expect(model.actions.error(for: target) != nil)
    }

    @Test("a favourites list asked before a remove does not bring the removed one back")
    func favouritesRemoveStamp() async throws {
        let first = favorite("A")
        let second = favorite("B")
        await rig.favorites.holding([first, second])
        let model = rig.feature.makeFavoritesModel()
        await ended { await model.load() }
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        await rig.favorites.failList(with: .refused(.server))
        let removing = Task { await model.remove(first) }
        try await rig.favorites.log.waitForCalls(1, matching: isRemove)
        try await eventually { model.waitingReads == 1 }
        await gate.open()
        await ended(pulling)
        await ended(removing)

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["B"])
    }

    @Test(
        "a favourites list asked before an add shows the add once it lands, though the add's read fails"
    )
    func favouritesAddStamp() async throws {
        let first = favorite("A")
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
        try await rig.favorites.log.waitForCalls(1, matching: isFavoriteAdd)
        try await eventually { model.waitingReads == 1 }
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
        try await rig.library.log.waitForCalls(2, matching: isAdd)
        await rig.detail.holdAlbumTracks(behind: answering)
        let pulling = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(2, matching: isAlbumTracks)
        await rig.detail.holdAlbumTracks(behind: later)
        await sending.open()
        try await eventually { model.tracks?.waitingReads == 1 }
        await answering.open()
        try await rig.detail.log.waitForCalls(3, matching: isAlbumTracks)

        #expect(!model.rows.canSave(tracks[0]))
        #expect(!model.rows.canSave(tracks[1]))
        await later.open()
        await ended(pulling)
        await ended(saving)
    }
}
