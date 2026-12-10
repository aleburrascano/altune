import SwiftUI

private struct ReloadsOnLibraryChange: ViewModifier {
    let reload: () async -> Void

    @Environment(\.libraryInvalidator) private var invalidator

    func body(content: Content) -> some View {
        content.task(id: invalidator?.generation) {
            guard let generation = invalidator?.generation, generation > 0 else { return }
            await reload()
        }
    }
}

extension View {
    func reloadsOnLibraryChange(_ reload: @escaping () async -> Void) -> some View {
        modifier(ReloadsOnLibraryChange(reload: reload))
    }
}
