import Observation

/// Play, play all, shuffle and add to queue for the tracks a screen shows. Only tracks that are
/// ready go to the player. Play all and shuffle read every page of a list first, so "all" is
/// all; when a page fails they use what loaded and say so.
@MainActor
@Observable
public final class PlaybackActions {
    public static let nothingReady = "Nothing here is ready to play yet."
    public static let partial = "Some tracks did not load, so only the ones that did are used."

    public private(set) var notice: String?
    public private(set) var isLoadingAll = false

    @ObservationIgnored private let playback: any LibraryPlayback

    init(playback: any LibraryPlayback) {
        self.playback = playback
    }

    public func dismissNotice() {
        notice = nil
    }

    public func play(_ track: LibraryEntry, in tracks: [LibraryEntry]) {
        guard track.status == .ready else {
            notice = Self.nothingReady
            return
        }
        notice = playback.play(track, in: Self.ready(tracks))
    }

    public func playAll(_ tracks: [LibraryEntry]) {
        let ready = Self.ready(tracks)
        notice = ready.isEmpty ? Self.nothingReady : playback.play(all: ready)
    }

    public func shuffle(_ tracks: [LibraryEntry]) {
        let ready = Self.ready(tracks)
        notice = ready.isEmpty ? Self.nothingReady : playback.shuffle(ready)
    }

    public func addToQueue(_ tracks: [LibraryEntry]) {
        let ready = Self.ready(tracks)
        notice = ready.isEmpty ? Self.nothingReady : playback.addToQueue(ready)
    }

    public func playAll(of list: PagedList<LibraryEntry>) async {
        guard let complete = await loadEverything(of: list) else { return }
        playAll(list.items)
        if !complete { addPartialNotice() }
    }

    public func shuffle(of list: PagedList<LibraryEntry>) async {
        guard let complete = await loadEverything(of: list) else { return }
        shuffle(list.items)
        if !complete { addPartialNotice() }
    }

    private func addPartialNotice() {
        notice = [notice, Self.partial].compactMap { $0 }.joined(separator: " ")
    }

    /// Nil when a read is already running, so a second tap sends nothing.
    private func loadEverything(of list: PagedList<LibraryEntry>) async -> Bool? {
        guard !isLoadingAll else { return nil }
        isLoadingAll = true
        notice = nil
        defer { isLoadingAll = false }
        return await list.loadAll()
    }

    private static func ready(_ tracks: [LibraryEntry]) -> [LibraryEntry] {
        tracks.filter { $0.status == .ready }
    }
}
