import AltuneDownload
import Observation
import SwiftUI

/// Counts the times the server said the library changed. A screen that shows library data
/// reloads when `generation` changes; the app bumps it from `DownloadsService.onLibraryChanged`.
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
