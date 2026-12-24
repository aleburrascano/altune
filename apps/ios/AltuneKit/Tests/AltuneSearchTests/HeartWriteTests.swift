import AltuneSearch
import Testing

@Suite("A heart shows on or off as its add or remove lands", .timeLimit(.minutes(1)))
struct HeartWriteTests {
    @Test(
        "a heart add shows on first, then on unless full, off on failure; only a row's remove shows off first"
    )
    func heartWrites() {
        #expect(HeartWrite.add.shownFirst == true)
        #expect(HeartWrite.add.shown(after: .added))
        #expect(!HeartWrite.add.shown(after: .full))
        #expect(HeartWrite.add.shownOnFailure == false)
        #expect(HeartWrite.removeFromRow.shownFirst == false)
        #expect(HeartWrite.removeFromRow.shownOnFailure == true)
        #expect(HeartWrite.removeFromList.shownFirst == nil)
        #expect(HeartWrite.removeFromList.shownOnFailure == nil)
        #expect(!HeartWrite.removeFromList.shown(after: nil))
    }
}
