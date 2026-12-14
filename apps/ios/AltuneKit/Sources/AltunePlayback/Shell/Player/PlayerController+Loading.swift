import AltuneShared
import Foundation

struct StartOptions {
    let trigger: PlayTrigger
    let measure: Bool
    let afterRetry: Bool
    let autoplay: Bool
    let startMs: Int
}

private enum Resolution {
    case ready(url: URL, source: LoadedSource)
    case failed(PlayFailure)
}

extension PlayerController {
    func startMeasured(_ trigger: PlayTrigger, startMs: Int) {
        startCurrent(
            StartOptions(
                trigger: trigger, measure: true, afterRetry: false, autoplay: true,
                startMs: startMs))
    }

    func startCurrent(_ options: StartOptions) {
        guard let track = state.currentTrack else {
            stopAudio()
            publish()
            return
        }
        state.loadSeq += 1
        let seq = state.loadSeq
        engine.release()
        state.loaded = nil
        state.phase = options.autoplay ? .loading : .paused
        state.positionMs = options.startMs
        state.durationMs = Int((track.durationSeconds ?? 0) * 1_000)
        state.failure = nil
        if options.measure {
            tracker.begin(options.trigger)
        } else {
            tracker.cancel()
        }
        publish()
        Task { await finishStart(track, options: options, seq: seq) }
    }

    private func finishStart(_ track: QueueTrack, options: StartOptions, seq: Int) async {
        let resolution = await resolve(track, seq: seq)
        guard seq == state.loadSeq else { return }
        switch resolution {
        case .failed(let failure):
            tracker.cancel()
            state.phase = .failed
            state.failure = failure
            publish()
        case .ready(let url, var source):
            source.retried = options.afterRetry
            state.loaded = source
            engine.load(
                EngineSource(url: url, startMs: options.startMs, autoplay: options.autoplay))
        }
    }

    private func resolve(_ track: QueueTrack, seq: Int) async -> Resolution {
        if let preview = track.previewURL {
            return .ready(
                url: preview, source: LoadedSource(trackID: nil, expiresAt: nil, retried: false))
        }
        guard let trackID = track.trackID else { return .failed(.unplayable) }
        if let file = localAudio?.localURL(for: trackID) {
            return .ready(
                url: file,
                source: LoadedSource(
                    trackID: trackID, expiresAt: nil, retried: false, isLocal: true))
        }
        do throws(RequestFailure) {
            let taken = try await book.take(trackID)
            if seq == state.loadSeq {
                if taken.prefetched {
                    tracker.noteURLPrefetched()
                } else {
                    tracker.noteURLsResolved()
                }
            }
            return .ready(
                url: taken.url,
                source: LoadedSource(trackID: trackID, expiresAt: taken.expiresAt, retried: false))
        } catch {
            return .failed(.request(error))
        }
    }

    func stopAudio() {
        state.loadSeq += 1
        tracker.cancel()
        engine.release()
        state.loaded = nil
        state.phase = .idle
        state.positionMs = 0
        state.durationMs = 0
        state.failure = nil
    }

    func pauseNow() {
        policy.personChose()
        pauseEngine()
    }

    func pauseEngine() {
        engine.pause()
        if state.isActive {
            state.phase = .paused
            tracker.cancel()
            publish()
        }
        saver.flush()
    }

    func resumeNow(_ trigger: PlayTrigger) {
        policy.personChose()
        resumeEngine(trigger)
    }

    func resumeEngine(_ trigger: PlayTrigger) {
        guard state.currentTrack != nil else { return }
        if engine.hasSource, !state.isExpired(at: wallClock.now()), state.failure == nil {
            tracker.begin(trigger)
            state.phase = .loading
            publish()
            engine.play()
            return
        }
        startMeasured(trigger, startMs: state.positionMs)
    }

    func publish() {
        if state.phase == .playing || state.unavailableKey != state.queue.currentKey {
            state.unavailableKey = nil
        }
        let next = PlayerSnapshot(
            current: state.currentTrack,
            phase: state.phase,
            positionMs: state.positionMs,
            durationMs: state.durationMs,
            queue: state.ordered,
            currentIndex: state.queue.current,
            repeatMode: state.queue.repeatMode,
            shuffled: state.queue.shuffled,
            failure: state.failure,
            rate: state.rate,
            volume: state.volume,
            sleepMinutesLeft: sleep.minutesLeft,
            playingFrom: PlayingFrom(state.source),
            currentUnavailable: state.unavailableKey != nil && state.failure == nil)
        guard next != snapshot else { return }
        snapshot = next
        for observer in observers { observer(next) }
    }
}
