import AltuneStrings
import Observation

@MainActor
@Observable
public final class PlaybackActions {
    public static let nothingReady = Strings.Library.PlayAll.NothingReady.status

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
        if !complete { addPartialNotice(of: list) }
    }

    public func shuffle(of list: PagedList<LibraryEntry>) async {
        guard let complete = await loadEverything(of: list) else { return }
        shuffle(list.items)
        if !complete { addPartialNotice(of: list) }
    }

    private func addPartialNotice(of list: PagedList<LibraryEntry>) {
        let readyCount = Self.ready(list.items).count
        guard readyCount > 0 else { return }
        let partial = Strings.Library.PlayAll.Partial.failed(count: readyCount)
        notice = [notice, partial].compactMap { $0 }.joined(separator: " ")
    }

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
