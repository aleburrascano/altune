import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "A saved row says it could not be shown only when its own read failed", .timeLimit(.minutes(1)))
struct RowReadFailureTests {
    @Test("a failed read shows on a row that is still unread and has no message")
    func shown() {
        #expect(
            SaveGuard.readFailureText(.offline, isRowUnread: true, hasMessage: false)
                == Strings.Search.Save.Refresh.failed(reason: RequestFailure.offline.reason))
    }

    @Test("a read row, a row with a message, a cancelled or no failure show nothing")
    func notShown() {
        #expect(SaveGuard.readFailureText(.offline, isRowUnread: false, hasMessage: false) == nil)
        #expect(SaveGuard.readFailureText(.offline, isRowUnread: true, hasMessage: true) == nil)
        #expect(SaveGuard.readFailureText(.cancelled, isRowUnread: true, hasMessage: false) == nil)
        #expect(SaveGuard.readFailureText(nil, isRowUnread: true, hasMessage: false) == nil)
    }
}
