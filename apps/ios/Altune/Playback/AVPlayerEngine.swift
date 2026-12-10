import AVFoundation
import AltunePlayback
import Foundation

/// The `PlayerEngine` on `AVPlayer`: one item at a time, and nothing decided here. It tells the
/// player what happened (`EngineEvent`) and does what the player asks. What the audio session
/// says is read by `AudioSessionBridge`; what a failure means by `EngineFailureRules`.
///
/// Every callback AVFoundation makes on its own queues comes back to the main actor before it
/// touches state, and an event from an item that was replaced or released is dropped
/// (`generation`).
@MainActor
final class AVPlayerEngine: PlayerEngine {
    private static let tickSeconds = 0.25
    private static let timescale: CMTimeScale = 600
    private static let msPerSecond = 1_000.0
    private static let pauseGrace = Duration.milliseconds(400)

    private let player = AVPlayer()
    private var session: AudioSessionBridge?
    private var listener: (@MainActor (EngineEvent) -> Void)?
    private var item: AVPlayerItem?
    private var playerObservation: NSKeyValueObservation?
    private var itemObservations: [NSKeyValueObservation] = []
    private var itemNotifications: [any NSObjectProtocol] = []
    private var pendingPause: Task<Void, Never>?
    private var generation = 0
    private var failedGeneration = -1
    private var position = 0
    private var seeking = false
    /// The position to start from, held until the item is ready to be moved.
    private var pendingStartMs: Int?
    private var wantsPlay = false
    private var rate = 1.0

    init() {
        session = AudioSessionBridge { [weak self] event in self?.forward(event) }
        observePlayer()
    }

    var positionMs: Int { position }

    var hasSource: Bool { item != nil }

    func setListener(_ listener: @escaping @MainActor (EngineEvent) -> Void) {
        self.listener = listener
    }

    func load(_ source: EngineSource) {
        dropItem()
        generation += 1
        position = source.startMs
        wantsPlay = source.autoplay
        let item = AVPlayerItem(url: source.url)
        item.audioTimePitchAlgorithm = .spectral
        self.item = item
        observe(item, generation: generation)
        player.replaceCurrentItem(with: item)
        player.defaultRate = Float(rate)
        if source.startMs > 0 {
            // A saved position is applied once the item can be moved; play follows it.
            pendingStartMs = source.startMs
        } else if source.autoplay {
            session?.activate()
            player.play()
        }
    }

    func play() {
        guard item != nil else { return }
        wantsPlay = true
        guard pendingStartMs == nil else { return }
        session?.activate()
        player.play()
    }

    func pause() {
        wantsPlay = false
        pendingPause?.cancel()
        player.pause()
    }

    func seek(toMs positionMs: Int) {
        guard item != nil else { return }
        position = positionMs
        if pendingStartMs != nil {
            pendingStartMs = nil
            if wantsPlay {
                session?.activate()
                player.play()
            }
        }
        move(toMs: positionMs)
    }

    func setRate(_ rate: Double) {
        self.rate = rate
        player.defaultRate = Float(rate)
        if wantsPlay, player.timeControlStatus != .paused { player.rate = Float(rate) }
    }

    func setVolume(_ volume: Double) {
        player.volume = Float(volume)
    }

    func release() {
        generation += 1
        dropItem()
        wantsPlay = false
        position = 0
        player.replaceCurrentItem(with: nil)
        session?.deactivate()
    }

    // MARK: Moving

    private func move(toMs target: Int) {
        seeking = true
        let generation = generation
        let time = CMTime(
            seconds: Double(target) / Self.msPerSecond, preferredTimescale: Self.timescale)
        Watch.seek(player, to: time) { [weak self] in
            Task { @MainActor in self?.seekFinished(generation: generation) }
        }
    }

    private func seekFinished(generation: Int) {
        if generation == self.generation { seeking = false }
    }

    // MARK: Watching

    private func observePlayer() {
        playerObservation = Watch.timeControl(of: player) { [weak self] in
            Task { @MainActor in self?.timeControlChanged() }
        }
        let interval = CMTime(seconds: Self.tickSeconds, preferredTimescale: Self.timescale)
        _ = player.addPeriodicTimeObserver(
            forInterval: interval, queue: .main
        ) { [weak self] time in
            let seconds = time.seconds
            MainActor.assumeIsolated { self?.tick(seconds: seconds) }
        }
    }

    private func observe(_ item: AVPlayerItem, generation: Int) {
        itemObservations.append(
            Watch.status(of: item) { [weak self] status, reason in
                Task { @MainActor in
                    self?.statusChanged(status, reason: reason, generation: generation)
                }
            })
        itemObservations.append(
            Watch.duration(of: item) { [weak self] seconds in
                Task { @MainActor in
                    self?.durationChanged(seconds: seconds, generation: generation)
                }
            })
        let center = NotificationCenter.default
        itemNotifications.append(
            center.addObserver(
                forName: .AVPlayerItemDidPlayToEndTime, object: item, queue: .main
            ) { [weak self] _ in
                MainActor.assumeIsolated { self?.itemEnded(generation: generation) }
            })
        itemNotifications.append(
            center.addObserver(
                forName: .AVPlayerItemFailedToPlayToEndTime, object: item, queue: .main
            ) { [weak self] note in
                let error = note.userInfo?[AVPlayerItemFailedToPlayToEndTimeErrorKey] as? any Error
                let reason = Watch.failure(of: error)
                MainActor.assumeIsolated { self?.itemFailed(reason, generation: generation) }
            })
    }

    private func dropItem() {
        pendingPause?.cancel()
        for token in itemNotifications { NotificationCenter.default.removeObserver(token) }
        itemNotifications.removeAll()
        itemObservations.removeAll()
        item = nil
        seeking = false
        pendingStartMs = nil
    }

    // MARK: What happened

    private func forward(_ event: EngineEvent) {
        pendingPause?.cancel()
        listener?(event)
    }

    private func statusChanged(
        _ status: AVPlayerItem.Status,
        reason: EngineFailure,
        generation: Int
    ) {
        guard generation == self.generation else { return }
        switch status {
        case .readyToPlay:
            if let start = pendingStartMs {
                pendingStartMs = nil
                move(toMs: start)
                if wantsPlay {
                    session?.activate()
                    player.play()
                }
            }
            listener?(.state(.ready))
            if let seconds = item?.duration.seconds {
                durationChanged(seconds: seconds, generation: generation)
            }
        case .failed:
            itemFailed(reason, generation: generation)
        default:
            break
        }
    }

    private func durationChanged(seconds: Double, generation: Int) {
        guard generation == self.generation, seconds.isFinite, seconds > 0 else { return }
        listener?(.duration(Int(seconds * Self.msPerSecond)))
    }

    private func timeControlChanged() {
        switch player.timeControlStatus {
        case .playing:
            pendingPause?.cancel()
            listener?(.state(.playing))
        case .waitingToPlayAtSpecifiedRate:
            if wantsPlay { listener?(.state(.buffering)) }
        case .paused:
            if wantsPlay { holdPause() }
        @unknown default:
            break
        }
    }

    /// The system paused the sound without being asked. An interruption or a route change tells
    /// the player why a moment later, and says what to do after; only a pause with no such news
    /// is passed on as the engine pausing by itself.
    private func holdPause() {
        pendingPause?.cancel()
        let generation = generation
        pendingPause = Task { @MainActor [weak self] in
            try? await Task.sleep(for: Self.pauseGrace)
            guard !Task.isCancelled else { return }
            self?.pausedBySystem(generation: generation)
        }
    }

    private func pausedBySystem(generation: Int) {
        guard generation == self.generation, wantsPlay, player.timeControlStatus == .paused else {
            return
        }
        wantsPlay = false
        listener?(.state(.paused))
    }

    private func tick(seconds: Double) {
        guard item != nil, !seeking, seconds.isFinite, player.timeControlStatus == .playing else {
            return
        }
        position = Int(max(0, seconds) * Self.msPerSecond)
        listener?(.time(positionMs: position))
    }

    private func itemEnded(generation: Int) {
        guard generation == self.generation else { return }
        pendingPause?.cancel()
        wantsPlay = false
        if let seconds = item?.duration.seconds, seconds.isFinite {
            position = Int(seconds * Self.msPerSecond)
        }
        listener?(.state(.ended))
    }

    /// Both the status and the notification can report one failure; the player hears it once.
    private func itemFailed(_ reason: EngineFailure, generation: Int) {
        guard generation == self.generation, generation != failedGeneration else { return }
        failedGeneration = generation
        pendingPause?.cancel()
        listener?(.failed(reason))
    }

}

/// The callbacks AVFoundation makes on queues of its own. They are made here, outside the main
/// actor, so that the main actor is not asserted when AVFoundation calls them from elsewhere;
/// each one only passes plain values on.
private enum Watch {
    private static let maxCauses = 8

    static func timeControl(
        of player: AVPlayer,
        _ changed: @escaping @Sendable () -> Void
    ) -> NSKeyValueObservation {
        player.observe(\.timeControlStatus) { _, _ in changed() }
    }

    static func status(
        of item: AVPlayerItem,
        _ changed: @escaping @Sendable (AVPlayerItem.Status, EngineFailure) -> Void
    ) -> NSKeyValueObservation {
        item.observe(\.status) { item, _ in changed(item.status, failure(of: item.error)) }
    }

    static func duration(
        of item: AVPlayerItem,
        _ changed: @escaping @Sendable (Double) -> Void
    ) -> NSKeyValueObservation {
        item.observe(\.duration) { item, _ in changed(item.duration.seconds) }
    }

    static func seek(
        _ player: AVPlayer,
        to time: CMTime,
        done: @escaping @Sendable () -> Void
    ) {
        player.seek(to: time, toleranceBefore: .zero, toleranceAfter: .zero) { _ in done() }
    }

    static func failure(of error: (any Error)?) -> EngineFailure {
        var chain: [EngineFailureRules.Cause] = []
        var current = error.map { $0 as NSError }
        while let next = current, chain.count < maxCauses {
            chain.append(EngineFailureRules.Cause(domain: next.domain, code: next.code))
            current = next.userInfo[NSUnderlyingErrorKey] as? NSError
        }
        return EngineFailureRules.classify(chain)
    }
}
