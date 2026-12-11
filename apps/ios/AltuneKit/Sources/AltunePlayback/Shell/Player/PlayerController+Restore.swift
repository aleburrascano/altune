import AltuneShared

extension PlayerController {
    func restore(owned: Int) async {
        state.restoring = true
        defer {
            if state.generation == owned { state.restoring = false }
        }
        do throws(RequestFailure) {
            guard let saved = try await queueState.load(), !saved.trackIDs.isEmpty,
                state.generation == owned
            else { return }
            showPlaceholder(saved)
            let library = try await queueState.libraryTracks()
            guard state.generation == owned else { return }
            rebuild(saved, from: library)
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

    private func rebuild(_ saved: SavedQueue, from library: LibraryTracks) {
        let available = Set(library.tracks.map(\.key))
        guard let restored = SavedQueueRules.restored(saved, available: available) else {
            return
        }
        let sameCurrent = restored.state.currentKey == state.queue.currentKey
        let entries = Dictionary(
            library.tracks.map { ($0.key, $0) }, uniquingKeysWith: { _, last in last })
        setQueue(restored.state, entries: entries)
        publish()
        if !sameCurrent {
            startCurrent(
                StartOptions(
                    trigger: .resume, measure: false, afterRetry: false, autoplay: false,
                    startMs: restored.positionMs))
        }
    }
}
