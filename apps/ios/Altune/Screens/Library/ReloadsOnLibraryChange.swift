import AltuneLibrary
import SwiftUI

private struct ReloadsOnLibraryChange: ViewModifier {
    let reload: () async -> Void

    @Environment(\.libraryInvalidator) private var invalidator
    @State private var watch = ChangeWatch()

    func body(content: Content) -> some View {
        content.task(id: invalidator?.generation) {
            guard let generation = invalidator?.generation else { return }
            let changed = watch.hasChanged(to: generation)
            watch.record(generation)
            if changed { await reload() }
        }
    }
}

extension View {
    func reloadsOnLibraryChange(_ reload: @escaping () async -> Void) -> some View {
        modifier(ReloadsOnLibraryChange(reload: reload))
    }
}
