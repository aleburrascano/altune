import AltuneDownload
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

private struct DownloadsKey: EnvironmentKey {
    static var defaultValue: DownloadsService? { nil }
}

private struct LibraryInvalidatorKey: EnvironmentKey {
    static var defaultValue: LibraryInvalidator? { nil }
}

extension EnvironmentValues {
    var downloads: DownloadsService? {
        get { self[DownloadsKey.self] }
        set { self[DownloadsKey.self] = newValue }
    }

    var libraryInvalidator: LibraryInvalidator? {
        get { self[LibraryInvalidatorKey.self] }
        set { self[LibraryInvalidatorKey.self] = newValue }
    }
}
