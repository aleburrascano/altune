import AltuneSearch
import AltuneShared
import Testing

@Suite(
    "A list on a detail page tells loading, failure, pending and empty apart",
    .timeLimit(.minutes(1)))
struct ListViewTests {
    private static let hit = Hit(kind: .track, title: "Song")

    @Test(
        "a list shows its items, or says why it has none",
        arguments: [
            (Load<HitList>.loading, ListView.loading),
            (.loaded(HitList(items: [hit], outcome: .pending)), .items([hit])),
            (.loaded(HitList(items: [], outcome: .answered)), .empty),
            (.loaded(HitList(items: [], outcome: .pending)), .pending),
            (.loaded(HitList(items: [], outcome: .failed)), .failed),
            (
                .failed(.refused(.server)),
                .error("Couldn't load. The server had a problem. Try again.")
            ),
        ]
    )
    func listView(load: Load<HitList>, view: ListView) {
        #expect(load.listView == view)
    }
}
