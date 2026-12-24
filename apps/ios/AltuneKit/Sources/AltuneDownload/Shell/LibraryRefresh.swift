@MainActor
struct LibraryRefresh {
    private static let delayMilliseconds = 300

    let life: Lifetime<SessionTimer>
    let onLibraryChanged: @MainActor @Sendable () -> Void

    func ask() {
        guard !life.has(.libraryRefresh) else { return }
        life.after(.libraryRefresh, milliseconds: Self.delayMilliseconds, onLibraryChanged)
    }
}
