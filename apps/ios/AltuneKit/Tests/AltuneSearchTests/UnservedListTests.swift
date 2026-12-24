import AltuneSearch
import AltuneStrings
import Testing

@Suite("A list the server could not serve says so", .timeLimit(.minutes(1)))
struct UnservedListTests {
    @Test("an unserved list says it is unavailable, a served one says nothing")
    func unserved() {
        #expect(
            UnreleasedList.unserved.unservedText == Strings.Search.Unreleased.Unavailable.failed)
        #expect(UnreleasedList(items: []).unservedText == nil)
    }
}
