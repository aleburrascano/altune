import AltuneSearch
import Testing

@Suite("A search names the query the server corrected", .timeLimit(.minutes(1)))
struct CorrectionTests {
    @Test("a correction needs both the corrected and the original query")
    func correction() {
        #expect(Correction(page: nil) == nil)
        #expect(
            Correction(
                page: SearchPage(query: "a") { $0.correctedQuery = "x" }) == nil)
        let corrected = SearchPage(query: "a") {
            $0.correctedQuery = "x"
            $0.originalQuery = "y"
        }
        let correction = Correction(page: corrected)
        #expect(correction?.corrected == "x")
        #expect(correction?.original == "y")
    }
}
