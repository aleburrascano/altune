import Observation
import SwiftUI

@MainActor
@Observable
final class LibraryInvalidator {
    private(set) var generation = 0

    func invalidate() {
        generation += 1
    }
}

private struct LibraryInvalidatorKey: EnvironmentKey {
    static var defaultValue: LibraryInvalidator? { nil }
}

extension EnvironmentValues {
    var libraryInvalidator: LibraryInvalidator? {
        get { self[LibraryInvalidatorKey.self] }
        set { self[LibraryInvalidatorKey.self] = newValue }
    }
}
