import AltuneShared

extension PlayerController {
    private static let positionSaveIntervalMs = 30_000

    func handleEngine(_ event: EngineEvent) {
        switch event {
        case .state(let transport):
            handleTransport(transport)
        case .time(let positionMs):
            onTime(positionMs)
        case .duration(let durationMs):
            state.durationMs = durationMs
            publish()
        case .failed(let reason):
            onFailed(reason)
        case .interruption(let interruption):
            apply(policy.interruption(interruption, isPlaying: state.isActive))
        case .routeChange(let change):
            apply(policy.routeChange(change, isPlaying: state.isActive))
        }
    }

    private func handleTransport(_ transport: TransportState) {
        switch transport {
        case .playing:
            onPlaying()
        case .buffering:
            if state.phase == .playing {
                state.phase = .loading
                publish()
            }
        case .paused:
            onPaused()
        case .ended:
            onEnded()
        case .ready:
            tracker.noteReady()
        }
    }

    private func apply(_ action: InterruptionPolicy.Action) {
        switch action {
        case .none:
            break
        case .pause:
            pauseEngine()
        case .resume:
            resumeEngine(.resume)
        }
    }

    private func onPlaying() {
        state.phase = .playing
        state.failure = nil
        state.loaded?.retried = false
        tracker.notePlaying()
        publish()
        prefetchAhead()
        saver.request()
    }

    /// The engine paused by itself, such as the person pressing pause on the lock screen.
    private func onPaused() {
        guard state.phase == .playing else { return }
        state.phase = .paused
        tracker.noteNotPlaying()
        publish()
        saver.flush()
    }

    private func onTime(_ positionMs: Int) {
        state.positionMs = positionMs
        tracker.noteProgress(positionMs: positionMs)
        publish()
        let now = clock.nowMs()
        let due = now - state.lastPositionSaveAtMs >= Self.positionSaveIntervalMs
        if state.phase == .playing, due {
            state.lastPositionSaveAtMs = now
            saver.request()
        }
    }

    private func onEnded() {
        let step = PlayQueue.advance(state.queue)
        state.queue = step.state
        guard step.play != nil else {
            state.phase = .ended
            publish()
            saver.flush()
            return
        }
        let canReplay = state.loaded != nil && !state.isExpired(at: wallClock.now())
        if state.queue.repeatMode == .one, canReplay {
            engine.seek(toMs: 0)
            engine.play()
            return
        }
        startMeasured(.queue, startMs: 0)
        saver.request()
    }

    /// One more try with a fresh url, then the failure shows and the server is asked to repair
    /// the audio (within the recovery budget).
    private func onFailed(_ reason: EngineFailure) {
        if let loaded = state.loaded, loaded.isLocal, let trackID = loaded.trackID {
            // The kept file is bad, not the server's audio: stream this track instead.
            localAudio?.markUnplayable(trackID: trackID)
            resumeWithFreshSource(loaded)
            return
        }
        if let loaded = state.loaded, !loaded.retried, reason != .decode {
            resumeWithFreshSource(loaded)
            return
        }
        tracker.cancel()
        state.phase = .failed
        state.failure = Self.failure(of: reason)
        publish()
        if let trackID = state.loaded?.trackID {
            let recovery = recovery
            Task { _ = await recovery.recover(trackID: trackID) }
        }
    }

    private func resumeWithFreshSource(_ loaded: LoadedSource) {
        if let trackID = loaded.trackID { book.forget(trackID) }
        startCurrent(
            StartOptions(
                trigger: .resume, measure: false, afterRetry: true,
                autoplay: state.isActive, startMs: engine.positionMs))
    }

    private static func failure(of reason: EngineFailure) -> PlayFailure {
        reason == .network ? .request(.offline) : .unplayable
    }
}
