import AltuneSearch
import AltuneShared
import Testing

@MainActor
@Suite("The listed results say which one is the top result", .timeLimit(.minutes(1)))
struct ListedTopTests {
    private let rig = Rig()

    @Test("[discover.query.submit] a found page lists its top result as top and the rest as not")
    func topIsListed() async {
        let top = Hit(kind: .track, title: "Top") { $0.resultSignature = "sig-top" }
        let other = Hit(kind: .track, title: "Other") { $0.resultSignature = "sig-other" }
        let listed = Listed()
        let signals = SearchSignals {
            $0.resultsListed = { _, results in listed.tops.append(results.map(\.isTop)) }
        }
        let model = rig.feature(signals: signals).makeSearchModel()
        await rig.search.onSearch { request in
            Fixture.page([top, other], query: request.query.text) { $0.topResult = top }
        }

        await model.submit("daft")

        #expect(listed.tops == [[true, false]])
    }
}

@MainActor
private final class Listed {
    var tops: [[Bool]] = []
}
