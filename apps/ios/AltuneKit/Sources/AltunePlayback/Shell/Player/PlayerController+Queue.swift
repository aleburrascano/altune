extension PlayerController {
    func takeOver() {
        state.generation += 1
        state.restoring = false
    }

    func setQueue(_ next: QueueState, entries: [String: QueueTrack]) {
        state.queue = next
        state.entries = entries
        state.ordered = next.order.compactMap { entries[$0] }
    }

    func addAndStart(
        _ tracks: [QueueTrack],
        apply: (QueueState, String) -> QueueState
    ) {
        guard !tracks.isEmpty else { return }
        takeOver()
        let wasEmpty = state.queue.order.isEmpty
        if wasEmpty { state.source = nil }
        var next = state.queue
        for track in tracks { next = apply(next, track.key) }
        let added = Dictionary(tracks.map { ($0.key, $0) }, uniquingKeysWith: { _, last in last })
        setQueue(next, entries: state.entries.merging(added) { _, new in new })
        publish()
        saver.request()
        if wasEmpty {
            startMeasured(.play, startMs: 0)
        } else {
            prefetchAhead()
        }
    }

    func stepTo(_ step: QueueStep, trigger: PlayTrigger) {
        guard step.play != nil else { return }
        takeOver()
        state.queue = step.state
        startMeasured(trigger, startMs: 0)
        saver.request()
    }

    func prefetchAhead() {
        guard state.phase == .playing, book.allowsPrefetch,
            let nextID = state.nextTrack?.trackID
        else { return }
        book.warm([nextID])
    }

    func queueToSave() -> QueueToSave? {
        guard !state.restoring else { return nil }
        return SavedQueueRules.toSave(
            state.queue, entries: state.entries, positionMs: state.positionMs,
            source: state.source)
    }

    func limitedSeek(_ target: Int) -> Int {
        let upper = state.durationMs > 0 ? state.durationMs : Int.max
        return min(max(target, 0), upper)
    }
}
