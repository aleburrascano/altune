import AltuneSearch
import Testing

@Suite(
    "A picked result knows its place, whether it was the top one, and its search",
    .timeLimit(.minutes(1)))
struct ResultPickTests {
    @Test("a pick takes its place among the hits, the top flag and the page's search id")
    func pick() {
        let top = Hit(kind: .track, title: "Top") { $0.resultSignature = "sig-top" }
        let other = Hit(kind: .track, title: "Other") { $0.resultSignature = "sig-other" }
        let page = SearchPage(query: "daft") {
            $0.searchID = "s1"
            $0.topResult = top
            $0.results = [top, other]
        }

        let picked = ResultPick(other, among: [top, other], on: page)

        #expect(picked.position == 1)
        #expect(!picked.wasTopResult)
        #expect(picked.searchID == "s1")
        #expect(ResultPick(top, among: [top, other], on: page).wasTopResult)
    }

    @Test("a hit not among the results is placed first, and no page means no search")
    func notAmong() {
        let lone = Fixture.track("t9")

        let picked = ResultPick(lone, among: [Fixture.track("t1")], on: nil)

        #expect(picked.position == 0)
        #expect(!picked.wasTopResult)
        #expect(picked.searchID == nil)
    }
}
