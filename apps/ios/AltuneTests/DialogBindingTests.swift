import SwiftUI
import Testing

@testable import Altune

private enum Dialog {
    case rename
    case delete
}

@MainActor
private final class Screen {
    var dialog: Dialog?

    func shows(_ dialog: Dialog) -> Binding<Bool> {
        Binding(get: { self.dialog }, set: { self.dialog = $0 }).shows(dialog)
    }
}

@MainActor
struct DialogBindingTests {
    @Test("opening a dialog shows that one alone, and closing it shows none")
    func opensAndCloses() {
        let screen = Screen()

        screen.shows(.rename).wrappedValue = true
        #expect(screen.shows(.rename).wrappedValue)
        #expect(!screen.shows(.delete).wrappedValue)

        screen.shows(.rename).wrappedValue = false
        #expect(screen.dialog == nil)
    }

    @Test("a dialog that closes late does not close the one that opened after it")
    func lateClose() {
        let screen = Screen()
        screen.shows(.rename).wrappedValue = true
        screen.shows(.delete).wrappedValue = true

        screen.shows(.rename).wrappedValue = false

        #expect(screen.dialog == .delete)
    }
}
