import AltuneSearch
import Testing

@MainActor
@Suite("The search screen shows recent searches until a search is sent", .timeLimit(.minutes(1)))
struct SearchPaneTests {
    private let rig = Rig()

    @Test("[discover.query.submit] the pane is the recent searches, then the results")
    func pane() async {
        let model = rig.searchModel()
        await rig.search.onSearch { request in
            Fixture.page([Fixture.track("t1")], query: request.query.text)
        }
        let before = model.pane

        await model.submit("daft")

        #expect(before == .recent)
        #expect(model.pane == .results)
    }
}
