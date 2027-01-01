import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite("Reads asked while one runs wait as one read, not a growing line", .timeLimit(.minutes(1)))
struct WaitingReadBoundTests {
    let rig = Rig()

    @Test("many reloads while a read is held send exactly one more read, and every reload ends")
    func manyReloadsSendOneRead() async throws {
        let entry = HistoryEntry(query: "daft")
        await rig.search.onHistory { [entry] }
        let model = rig.searchModel()
        await model.refresh()
        let gate = Gate()
        await rig.search.onHistory {
            await gate.pass()
            return [entry]
        }
        let reading = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })

        let reloads = (0..<5).map { _ in started { await model.recent.reload() } }
        await gate.open()
        await ended(reading)
        for reload in reloads { await ended(reload) }

        #expect(await rig.search.log.count(matching: { $0 == .history }) == 3)
        #expect(model.recent.list == .entries([entry]))
    }

    @Test("a reload cancelled while it waits leaves no read behind")
    func cancelledWaiterSendsNothing() async throws {
        let entry = HistoryEntry(query: "daft")
        await rig.search.onHistory { [entry] }
        let model = rig.searchModel()
        await model.refresh()
        let gate = Gate()
        await rig.search.onHistory {
            await gate.pass()
            return [entry]
        }
        let reading = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })

        let reloading = started { await model.recent.reload() }
        reloading.cancel()
        await ended(reloading)
        await gate.open()
        await ended(reading)

        #expect(await rig.search.log.count(matching: { $0 == .history }) == 2)
        #expect(model.recent.list == .entries([entry]))
    }

    @Test("the newest of two waiting reloads cancelled still lets the earlier one read")
    func earlierReloadReadsWhenTheNewestLeaves() async throws {
        let old = HistoryEntry(query: "daft")
        let new = HistoryEntry(query: "punk")
        await rig.search.onHistory { [old] }
        let model = rig.searchModel()
        await model.refresh()
        let gate = Gate()
        await rig.search.onHistory {
            await gate.pass()
            return [old]
        }
        let reading = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })
        await rig.search.onHistory { [new] }

        let earlier = started { await model.recent.reload() }
        let newest = started { await model.recent.reload() }
        newest.cancel()
        await ended(newest)
        await gate.open()
        await ended(reading)
        await ended(earlier)

        #expect(await rig.search.log.count(matching: { $0 == .history }) == 3)
        #expect(model.recent.list == .entries([new]))
    }

    @Test("a reload cancelled while it reads hands the read to the reload that joined it")
    func joinedReloadReadsWhenTheReadingOneIsCancelled() async throws {
        let old = HistoryEntry(query: "daft")
        let new = HistoryEntry(query: "punk")
        await rig.search.onHistory { [old] }
        let model = rig.searchModel()
        await model.refresh()
        let held = Gate()
        await rig.search.onHistory {
            await held.pass()
            return [old]
        }
        let reading = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })
        let joined = started { await model.recent.reload() }
        let newest = started { await model.recent.reload() }
        let cancelled = Gate()
        await rig.search.onHistory {
            await cancelled.pass()
            return [old]
        }
        await held.open()
        try await rig.search.log.waitForCalls(3, matching: { $0 == .history })
        await rig.search.onHistory { [new] }

        newest.cancel()
        await ended(newest)
        await ended(joined)
        await ended(reading)

        #expect(await rig.search.log.count(matching: { $0 == .history }) == 4)
        #expect(model.recent.list == .entries([new]))
    }

    @Test("a hearts read waiting with a favourites page load behind it still clears its failure")
    func heartsReadKeepsItsOwnPlace() async throws {
        let feature = rig.feature
        let favourites = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await rig.favorites.failList(with: .refused(.server))
        await rows.loadFavorites()
        let failedFirst = rows.listFailure
        await rig.favorites.failList(with: nil)
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)
        let held = Task { await favourites.load() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })

        let hearts = started { await rows.loadFavorites() }
        let page = started { await favourites.load() }
        await gate.open()
        await ended(held)
        await ended(hearts)
        await ended(page)

        #expect(failedFirst != nil)
        #expect(rows.listFailure == nil)
    }
}
