import AltuneShared

extension PlayerController {
    func restore(owned: Int) async {
        state.restoring = true
        defer {
            if state.generation == owned { state.restoring = false }
        }
        let startedMs = clock.nowMs()
        do throws(RequestFailure) {
            guard let saved = try await queueState.load(), !saved.trackIDs.isEmpty,
                state.generation == owned
            else { return }
            let fetchedMs = clock.nowMs()
            showPlaceholder(saved)
            let library = try await queueState.libraryTracks()
            guard state.generation == owned else { return }
            rebuild(
                saved, from: library,
                timing: RestoreTiming(
                    fetchSavedQueueMs: fetchedMs - startedMs,
                    loadTracksMs: clock.nowMs() - fetchedMs))
        } catch {
            if error != .cancelled { restoreFailure = error }
        }
    }

    private func showPlaceholder(_ saved: SavedQueue) {
        guard let placeholder = saved.currentTrack else { return }
        setQueue(
            PlayQueue.load(state.queue, keys: [placeholder.key], start: 0),
            entries: [placeholder.key: placeholder])
        startCurrent(
            StartOptions(
                trigger: .resume, measure: false, afterRetry: false, autoplay: false,
                startMs: saved.positionMs))
    }

    private func rebuild(_ saved: SavedQueue, from library: LibraryTracks, timing: RestoreTiming) {
        let available = Set(library.tracks.map(\.key))
        guard let restored = SavedQueueRules.restored(saved, available: available) else {
            return
        }
        let sameCurrent = restored.state.currentKey == state.queue.currentKey
        let entries = Dictionary(
            library.tracks.map { ($0.key, $0) }, uniquingKeysWith: { _, last in last })
        setQueue(restored.state, entries: entries)
        state.source = saved.source
        state.unavailableKey = saved.currentTrackUnavailable ? restored.state.currentKey : nil
        publish()
        if !sameCurrent {
            startCurrent(
                StartOptions(
                    trigger: .resume, measure: false, afterRetry: false, autoplay: false,
                    startMs: restored.positionMs))
        }
        onRestored?(
            QueueRestoreReport(
                sameTrack: sameCurrent, positionMs: restored.positionMs,
                fetchSavedQueueMs: timing.fetchSavedQueueMs, loadTracksMs: timing.loadTracksMs))
    }
}

struct RestoreTiming {
    let fetchSavedQueueMs: Int
    let loadTracksMs: Int
}

public struct QueueRestoreReport: Equatable, Sendable {
    public let sameTrack: Bool
    public let positionMs: Int
    public let fetchSavedQueueMs: Int
    public let loadTracksMs: Int

    public init(sameTrack: Bool, positionMs: Int, fetchSavedQueueMs: Int, loadTracksMs: Int) {
        self.sameTrack = sameTrack
        self.positionMs = positionMs
        self.fetchSavedQueueMs = fetchSavedQueueMs
        self.loadTracksMs = loadTracksMs
    }
}
