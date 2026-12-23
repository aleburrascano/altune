import AltuneSearch
import AltuneShared
import Testing

@MainActor
@Suite(
    "A failed recent-searches read is shown or reported, never both", .timeLimit(.minutes(1)))
struct RecentReadFailureTests {
    private let rig = Rig()
    private let seen = Seen()

    private var feature: SearchFeature {
        SearchFeature(
            servers: SearchServers(
                catalog: CatalogServers(search: rig.search, detail: rig.detail),
                collection: CollectionServers(favorites: rig.favorites, library: rig.library)),
            device: SearchDevice(playback: rig.playback, clock: rig.clock),
            reporting: SearchReporting(signals: seen.signals, makeEventID: { Rig.eventID }))
    }

    @Test("a first history read that fails shows the failure and reports nothing")
    func firstReadFails() async {
        let model = feature.makeSearchModel()
        await rig.search.onHistory { .failure(.offline) }

        await model.appear()

        #expect(
            model.recent.list
                == .failed("Couldn't load recent searches. You seem to be offline. Try again."))
        #expect(!seen.reports.contains(.readHistory))
        #expect(model.recent.refreshFailure == nil)
    }

    @Test("a history read that fails while searches are shown keeps them and reports once")
    func readFailsWhileShown() async {
        let model = feature.makeSearchModel()
        let entry = HistoryEntry(query: "daft punk")
        await rig.search.onHistory { [entry] }
        await model.appear()
        await rig.search.onHistory { .failure(.offline) }

        await model.refresh()

        #expect(model.recent.list == .entries([entry]))
        #expect(seen.reports.filter { $0 == .readHistory }.count == 1)
        #expect(model.recent.refreshFailure != nil)
    }

    @Test("a cancelled history read reports nothing and keeps the searches shown")
    func cancelledRead() async {
        let model = feature.makeSearchModel()
        let entry = HistoryEntry(query: "daft punk")
        await rig.search.onHistory { [entry] }
        await model.appear()
        await rig.search.onHistory { .failure(.cancelled) }

        await model.refresh()

        #expect(model.recent.list == .entries([entry]))
        #expect(!seen.reports.contains(.readHistory))
        #expect(model.recent.refreshFailure == nil)
    }
}
