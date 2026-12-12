import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct FeaturingMaintenanceTests {
    let rig = Rig()

    @Test("the featuring list asks the server with the artist's name and ids")
    func featuring() async {
        let artist = FeaturedArtist(name: "Ann", mbid: "m1", deezerID: 7)
        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: Fixture.tracks(1...2), total: 2))
        }
        let model = rig.feature.makeFeaturing(artist)

        await model.loadIfNeeded()

        #expect(model.state.value?.items.count == 2)
        #expect(await rig.library.log.calls == [.featuring(artist)])
    }

    @Test("a link with no name and no id never calls the server")
    func incompleteLink() async {
        let model = rig.feature.makeFeaturing(FeaturedArtist(name: ""))
        await model.load()
        #expect(model.linkIsIncomplete)
        #expect(await rig.library.log.calls.isEmpty)
    }

    @Test("a failed look says so, and removing a track takes it off the list")
    func removeAndFail() async {
        await rig.library.onFeaturing { _ in .failure(.offline) }
        let model = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await model.load()
        #expect(model.state == .failed(.offline))

        await rig.library.onFeaturing { _ in
            .success(FeaturingList(items: Fixture.tracks(1...2), total: 2))
        }
        await model.load()
        #expect(await model.actions.delete(Fixture.track("t1")))
        #expect(model.state.value?.items.map(\.id) == ["t2"])
        #expect(model.state.value?.total == 1)
    }

    @Test("[settings.backfill.run] the backfill goes page by page until the server says it is done")
    func backfill() async {
        await rig.maintenance.onBackfill { offset in
            switch offset {
            case 0:
                return .success(
                    BackfillPage(scanned: 100, updated: 10, truncated: true, nextOffset: 100))
            default:
                return .success(
                    BackfillPage(scanned: 40, updated: 5, truncated: false, nextOffset: 0))
            }
        }
        let model = rig.feature.makeMaintenanceModel()

        await model.backfillFeatured()

        #expect(model.backfill == .done("Updated 15 of 140 songs."))
        #expect(await rig.maintenance.log.calls == [.backfill(0), .backfill(100)])
    }

    @Test("a page that does not move forward stops the backfill instead of looping")
    func backfillStuck() async {
        await rig.maintenance.onBackfill { _ in
            .success(BackfillPage(scanned: 10, updated: 1, truncated: true, nextOffset: 0))
        }
        let model = rig.feature.makeMaintenanceModel()

        await model.backfillFeatured()

        #expect(await rig.maintenance.log.calls == [.backfill(0)])
        guard case .failed(let text) = model.backfill else {
            Issue.record("not failed")
            return
        }
        #expect(text.hasPrefix("Couldn't finish resolving featured artists."))
    }

    @Test("a state says whether it runs, what it reports and whether that is a failure")
    func stateWords() {
        #expect(MaintenanceState.idle.message == nil && !MaintenanceState.idle.isRunning)
        #expect(MaintenanceState.running.isRunning && MaintenanceState.running.message == nil)
        #expect(MaintenanceState.done("Fine.").message == "Fine.")
        #expect(!MaintenanceState.done("Fine.").isFailure)
        #expect(
            MaintenanceState.failed("Bad.").message == "Bad."
                && MaintenanceState.failed("Bad.").isFailure)
    }

    @Test("a failed backfill says so and can be run again")
    func backfillFails() async {
        await rig.maintenance.onBackfill { _ in .failure(.refused(.server)) }
        let model = rig.feature.makeMaintenanceModel()
        await model.backfillFeatured()
        #expect(
            model.backfill
                == .failed(
                    "Couldn't resolve featured artists. The server had a problem. Try again."))

        await rig.maintenance.onBackfill { _ in
            .success(BackfillPage(scanned: 1, updated: 1, truncated: false, nextOffset: 0))
        }
        await model.backfillFeatured()
        #expect(model.backfill == .done("Updated 1 of 1 songs."))
    }

    @Test("a backfill already running is not started twice")
    func backfillOnce() async throws {
        let gate = Gate()
        await rig.maintenance.onBackfill { _ in
            await gate.pass()
            return .success(BackfillPage(scanned: 1, updated: 0, truncated: false, nextOffset: 0))
        }
        let model = rig.feature.makeMaintenanceModel()

        let first = Task { await model.backfillFeatured() }
        try await rig.maintenance.log.waitForCalls(1)
        #expect(model.backfill == .running)
        _ = await model.backfillFeatured()
        await gate.open()
        _ = await first.value

        #expect(await rig.maintenance.log.calls == [.backfill(0)])
    }

    @Test("clearing the history reports done or the failure, and is not run twice at once")
    func clearHistory() async throws {
        let model = rig.feature.makeMaintenanceModel()
        await model.clearSearchHistory()
        #expect(model.history == .done("Search history cleared."))

        await rig.maintenance.onClear { .failure(.offline) }
        await model.clearSearchHistory()
        #expect(
            model.history
                == .failed(
                    "Couldn't clear your search history. You seem to be offline. Try again."))

        let gate = Gate()
        await rig.maintenance.onClear {
            await gate.pass()
            return .success(())
        }
        let first = Task { await model.clearSearchHistory() }
        try await rig.maintenance.log.waitForCalls(3)
        _ = await model.clearSearchHistory()
        await gate.open()
        _ = await first.value
        #expect(await rig.maintenance.log.calls.count == 3)
    }
}
