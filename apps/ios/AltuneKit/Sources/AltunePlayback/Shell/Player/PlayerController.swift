import AltuneShared
import Foundation
import Observation

/// The player: one queue, one engine, one url book. Screens call it and draw `snapshot`; the
/// AVPlayer adapter is the `PlayerEngine` it drives. The queue rules are `PlayQueue`'s, so the
/// order of play is never decided here.
///
/// Call `start()` once after sign-in to bring back the saved queue, and `reset()` on sign-out.
@MainActor
@Observable
public final class PlayerController {
    public internal(set) var snapshot = PlayerSnapshot.idle
    /// Set while the last attempt to save the queue failed; the next change tries again.
    public internal(set) var queueSaveFailure: RequestFailure?
    /// Why the saved queue could not be brought back, if it could not.
    public internal(set) var restoreFailure: RequestFailure?

    @ObservationIgnored let engine: any PlayerEngine
    @ObservationIgnored let queueState: any QueueStateServer
    @ObservationIgnored let wallClock: any WallClock
    @ObservationIgnored let clock: any MonotonicClock
    @ObservationIgnored let newSeed: @Sendable () -> UInt32
    @ObservationIgnored let book: AudioURLBook
    @ObservationIgnored let localAudio: (any LocalAudioSource)?
    @ObservationIgnored let recovery: AudioRecovery
    @ObservationIgnored let tracker: PlayStartTracker
    @ObservationIgnored let saver: QueueSaver
    @ObservationIgnored let sleep: SleepTimer
    @ObservationIgnored var policy = InterruptionPolicy()
    @ObservationIgnored var state = PlayerState()
    @ObservationIgnored var observers: [@MainActor (PlayerSnapshot) -> Void] = []

    public init(feature: PlaybackFeature, engine: any PlayerEngine) {
        self.engine = engine
        queueState = feature.servers.queueState
        wallClock = feature.wallClock
        clock = feature.clock
        newSeed = feature.newSeed
        book = AudioURLBook(
            server: feature.servers.urls, clock: feature.wallClock, timers: feature.timers)
        localAudio = feature.localAudio
        recovery = AudioRecovery(server: feature.servers.recovery, clock: feature.clock)
        tracker = PlayStartTracker(
            sink: feature.servers.playStarts, clock: feature.clock, timers: feature.timers,
            probes: feature.probes)
        saver = QueueSaver(server: feature.servers.queueState, timers: feature.timers)
        sleep = SleepTimer(clock: feature.clock, timers: feature.timers)
        wireCallbacks()
    }

    private func wireCallbacks() {
        engine.setListener { [weak self] event in
            self?.handleEngine(event)
        }
        saver.provider = { [weak self] in self?.queueToSave() }
        saver.onResult = { [weak self] failure in self?.queueSaveFailure = failure }
        sleep.onChange = { [weak self] in self?.publish() }
        sleep.onElapsed = { [weak self] in self?.pauseNow() }
    }

    public var nowPlaying: NowPlayingSnapshot? {
        NowPlayingSnapshot(snapshot)
    }

    /// Calls `observer` with every snapshot that differs from the one before, for the lock
    /// screen and the listen events. The observer lives as long as the player.
    public func observe(_ observer: @escaping @MainActor (PlayerSnapshot) -> Void) {
        observers.append(observer)
    }

    // MARK: Starting and stopping

    /// Brings back the queue saved last time, paused where it stopped. Does nothing the second
    /// time it is called.
    public func start() {
        guard !state.started else { return }
        state.started = true
        let owned = state.generation
        Task { await restore(owned: owned) }
    }

    /// Sign-out: stops the sound and forgets the queue, the urls, the timer and the settings.
    public func reset() {
        takeOver()
        state.started = false
        sleep.cancel()
        state.rate = PlaybackRate.normal
        state.volume = PlaybackVolume.full
        engine.setRate(state.rate)
        engine.setVolume(state.volume)
        saver.dispose()
        tracker.reset()
        recovery.reset()
        stopAudio()
        setQueue(.empty, entries: [:])
        book.clear()
        queueSaveFailure = nil
        restoreFailure = nil
        publish()
    }

    /// Saves the queue now, for when the app goes to the background.
    public func flush() {
        saver.flush()
    }

    /// Saves the queue now and returns once the server has it, so a caller holding a
    /// background-task assertion knows when it may let go.
    public func flushAndWait() async {
        await saver.flushAndWait()
    }

    // MARK: Queue

    public func playTracks(_ tracks: [QueueTrack], startIndex: Int) {
        guard !tracks.isEmpty else { return }
        takeOver()
        setQueue(
            PlayQueue.load(state.queue, keys: tracks.map(\.key), start: startIndex),
            entries: Dictionary(tracks.map { ($0.key, $0) }, uniquingKeysWith: { _, last in last }))
        saver.request()
        startMeasured(.play, startMs: 0)
    }

    public func playNext(_ tracks: [QueueTrack]) {
        if state.queue.order.isEmpty {
            addAndStart(tracks, apply: PlayQueue.enqueue)
        } else {
            addAndStart(Array(tracks.reversed()), apply: PlayQueue.playNext)
        }
    }

    public func enqueue(_ tracks: [QueueTrack]) {
        addAndStart(tracks, apply: PlayQueue.enqueue)
    }

    public func jump(to index: Int) {
        stepTo(PlayQueue.jump(state.queue, to: index), trigger: .queue)
    }

    public func moveEntry(from: Int, to target: Int) {
        takeOver()
        setQueue(PlayQueue.moveEntry(state.queue, from: from, to: target), entries: state.entries)
        publish()
        saver.request()
        prefetchAhead()
    }

    public func removeEntry(at index: Int) {
        let wasCurrent = index == state.queue.current
        let next = PlayQueue.removeEntry(state.queue, at: index)
        guard next != state.queue else { return }
        takeOver()
        setQueue(next, entries: state.entries)
        saver.request()
        if !wasCurrent {
            publish()
            prefetchAhead()
        } else if next.order.isEmpty {
            stopAudio()
            publish()
        } else {
            startCurrent(
                StartOptions(
                    trigger: .queue, measure: state.isActive, afterRetry: false,
                    autoplay: state.isActive, startMs: 0))
        }
    }

    public func toggleShuffle() {
        takeOver()
        let next =
            state.queue.shuffled
            ? PlayQueue.unshuffle(state.queue) : PlayQueue.shuffle(state.queue, seed: newSeed())
        setQueue(next, entries: state.entries)
        publish()
        saver.request()
        prefetchAhead()
    }

    public func cycleRepeat() {
        takeOver()
        var next = state.queue
        next.repeatMode = next.repeatMode.next
        setQueue(next, entries: state.entries)
        publish()
        saver.request()
    }

    // MARK: Transport

    public func toggle(trigger: PlayTrigger = .resume) {
        if state.phase == .ended {
            startMeasured(.play, startMs: 0)
        } else if state.isActive {
            pauseNow()
        } else {
            resumeNow(trigger)
        }
    }

    public func pause() {
        pauseNow()
    }

    public func resume(trigger: PlayTrigger = .resume) {
        resumeNow(trigger)
    }

    public func seek(toMs target: Int) {
        guard state.currentTrack != nil else { return }
        let position = limitedSeek(target)
        if state.isExpired(at: wallClock.now()) || !engine.hasSource {
            startCurrent(
                StartOptions(
                    trigger: .resume, measure: false, afterRetry: false,
                    autoplay: state.isActive, startMs: position))
            return
        }
        engine.seek(toMs: position)
        state.positionMs = position
        publish()
    }

    public func skipNext(trigger: PlayTrigger = .queue) {
        stepTo(PlayQueue.skipNext(state.queue), trigger: trigger)
    }

    /// Past three seconds into a track, previous restarts it instead of going back.
    public func skipPrevious(trigger: PlayTrigger = .queue) {
        if state.positionMs > Self.restartThresholdMs {
            engine.seek(toMs: 0)
            state.positionMs = 0
            publish()
            return
        }
        stepTo(PlayQueue.skipPrevious(state.queue), trigger: trigger)
    }

    /// Tries the current track again, from where it stopped.
    public func retry() {
        if state.currentTrack != nil { startMeasured(.play, startMs: state.positionMs) }
    }

    /// The lock screen and headphone buttons.
    public func handle(_ command: RemoteCommand) {
        switch command {
        case .play:
            resumeNow(.remote)
        case .pause:
            pauseNow()
        case .togglePlayPause:
            toggle(trigger: .remote)
        case .next:
            skipNext(trigger: .remote)
        case .previous:
            skipPrevious(trigger: .remote)
        case .seek(let positionMs):
            seek(toMs: positionMs)
        }
    }

    // MARK: Speed, volume and sleep

    /// A speed the app does not offer is ignored.
    public func setRate(_ rate: Double) {
        guard PlaybackRate.isOffered(rate) else { return }
        state.rate = rate
        engine.setRate(rate)
        publish()
    }

    public func setVolume(_ volume: Double) {
        state.volume = PlaybackVolume.clamped(volume)
        engine.setVolume(state.volume)
        publish()
    }

    /// Pauses after `minutes`. Only the lengths in `SleepRules.minuteOptions` are accepted.
    public func startSleep(minutes: Int) {
        guard SleepRules.minuteOptions.contains(minutes) else { return }
        sleep.start(minutes: minutes)
    }

    public func cancelSleep() {
        sleep.cancel()
    }

    /// Asks early for the urls of tracks on screen, so a tap starts fast.
    public func warm(trackIDs: [String]) {
        book.warm(Array(trackIDs.prefix(Self.maxWarmedTracks)))
    }

    static let restartThresholdMs = 3_000
    static let maxWarmedTracks = 10
}
