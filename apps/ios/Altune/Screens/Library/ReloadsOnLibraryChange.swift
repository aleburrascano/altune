import AltuneLibrary
import SwiftUI

private struct ReloadsOnLibraryChange: ViewModifier {
    let reload: () async -> Void

    @Environment(\.libraryInvalidator) private var invalidator
    @State private var watch = ChangeWatch()

    func body(content: Content) -> some View {
        content.task(id: invalidator?.generation) {
            guard let generation = invalidator?.generation else { return }
            if watch.hasChanged(to: generation) { await reload() }
        }
    }
}

extension View {
    func reloadsOnLibraryChange(_ reload: @escaping () async -> Void) -> some View {
        modifier(ReloadsOnLibraryChange(reload: reload))
    }
}
