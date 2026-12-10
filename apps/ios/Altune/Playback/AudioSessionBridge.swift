import AVFoundation
import AltunePlayback
import Foundation
import OSLog

/// The audio session for playback: it activates it, and turns its interruption and route-change
/// notifications into the engine events the player understands. It reads only raw numbers out
/// of the notifications; `AudioSessionSignals` says what they mean. It lives as long as the app.
@MainActor
final class AudioSessionBridge {
    private let session = AVAudioSession.sharedInstance()
    private let log = Logger(subsystem: "com.altune.app.native", category: "audio-session")
    private let onEvent: @MainActor (EngineEvent) -> Void

    init(onEvent: @escaping @MainActor (EngineEvent) -> Void) {
        self.onEvent = onEvent
        observe()
    }

    /// Takes the audio session for playback. When it cannot, the engine's own failure event says
    /// that the sound did not start, the next play asks again, and the log says why.
    func activate() {
        do {
            try session.setCategory(.playback, mode: .default)
            try session.setActive(true)
        } catch {
            log.warning("audio session not activated: \(error.localizedDescription)")
        }
    }

    func deactivate() {
        do {
            try session.setActive(false, options: .notifyOthersOnDeactivation)
        } catch {
            log.warning("audio session not released: \(error.localizedDescription)")
        }
    }

    private func observe() {
        let center = NotificationCenter.default
        _ = center.addObserver(
            forName: AVAudioSession.interruptionNotification, object: session, queue: .main
        ) { [weak self] note in
            let type = (note.userInfo?[AVAudioSessionInterruptionTypeKey] as? NSNumber)?.uintValue
            let options =
                (note.userInfo?[AVAudioSessionInterruptionOptionKey] as? NSNumber)?.uintValue
            MainActor.assumeIsolated {
                self?.interrupted(typeRaw: type, optionsRaw: options)
            }
        }
        _ = center.addObserver(
            forName: AVAudioSession.routeChangeNotification, object: session, queue: .main
        ) { [weak self] note in
            let reason =
                (note.userInfo?[AVAudioSessionRouteChangeReasonKey] as? NSNumber)?.uintValue
            MainActor.assumeIsolated {
                self?.routeChanged(reasonRaw: reason)
            }
        }
    }

    private func interrupted(typeRaw: UInt?, optionsRaw: UInt?) {
        guard let event = AudioSessionSignals.interruption(typeRaw: typeRaw, optionsRaw: optionsRaw)
        else { return }
        if case .ended = event { activate() }
        onEvent(.interruption(event))
    }

    private func routeChanged(reasonRaw: UInt?) {
        onEvent(.routeChange(AudioSessionSignals.routeChange(reasonRaw: reasonRaw)))
    }
}
