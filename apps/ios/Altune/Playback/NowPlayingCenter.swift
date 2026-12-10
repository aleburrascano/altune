import AltunePlayback
import Foundation
import MediaPlayer
import UIKit

/// The lock screen, Control Center and the headphone buttons. What the lock screen shows is
/// `NowPlayingSnapshot`; each button is a `RemoteCommand` for the player. It lives as long as
/// the app.
@MainActor
final class NowPlayingCenter {
    private static let msPerSecond = 1_000.0

    private let player: PlayerController
    private let info = MPNowPlayingInfoCenter.default()
    private var shown: NowPlayingSnapshot?
    private var artworkURL: URL?
    private var artwork: MPMediaItemArtwork?
    private var artworkTask: Task<Void, Never>?

    init(player: PlayerController) {
        self.player = player
        registerCommands()
        refresh(player.snapshot)
        player.observe { [weak self] snapshot in self?.refresh(snapshot) }
    }

    // MARK: Buttons

    private func registerCommands() {
        let commands = MPRemoteCommandCenter.shared()
        let player = player
        let send: @Sendable (RemoteCommand) -> Void = { command in
            Task { @MainActor in player.handle(command) }
        }
        Buttons.tap(commands.playCommand, as: .play, send: send)
        Buttons.tap(commands.pauseCommand, as: .pause, send: send)
        Buttons.tap(commands.togglePlayPauseCommand, as: .togglePlayPause, send: send)
        Buttons.tap(commands.nextTrackCommand, as: .next, send: send)
        Buttons.tap(commands.previousTrackCommand, as: .previous, send: send)
        Buttons.scrub(commands.changePlaybackPositionCommand, send: send)
    }

    // MARK: Screen

    private func refresh(_ snapshot: PlayerSnapshot) {
        let commands = MPRemoteCommandCenter.shared()
        let skips = snapshot.current?.isPreview == false
        commands.nextTrackCommand.isEnabled = skips && snapshot.hasNext
        commands.previousTrackCommand.isEnabled = skips && snapshot.canGoPrevious
        guard let next = NowPlayingSnapshot(snapshot) else {
            clear()
            return
        }
        guard next.needsRefresh(after: shown) else { return }
        shown = next
        show(next)
    }

    private func clear() {
        shown = nil
        artworkURL = nil
        artwork = nil
        artworkTask?.cancel()
        info.nowPlayingInfo = nil
        info.playbackState = .stopped
    }

    private func show(_ next: NowPlayingSnapshot) {
        var details: [String: Any] = [
            MPMediaItemPropertyTitle: next.title,
            MPMediaItemPropertyArtist: next.artist,
            MPMediaItemPropertyPlaybackDuration: Double(next.durationMs) / Self.msPerSecond,
            MPNowPlayingInfoPropertyElapsedPlaybackTime: Double(next.elapsedMs) / Self.msPerSecond,
            MPNowPlayingInfoPropertyPlaybackRate: next.playbackRate,
            MPNowPlayingInfoPropertyDefaultPlaybackRate: 1.0,
        ]
        if let artwork, artworkURL == next.artworkURL {
            details[MPMediaItemPropertyArtwork] = artwork
        }
        info.nowPlayingInfo = details
        info.playbackState = next.isPlaying ? .playing : .paused
        loadArtwork(for: next.artworkURL)
    }

    private func loadArtwork(for url: URL?) {
        guard url != artworkURL else { return }
        artworkURL = url
        artwork = nil
        artworkTask?.cancel()
        guard let url else { return }
        artworkTask = Task { [weak self] in
            guard let data = try? await URLSession.shared.data(from: url).0 else { return }
            guard let made = Self.makeArtwork(from: data), !Task.isCancelled else { return }
            self?.artworkLoaded(made, for: url)
        }
    }

    private func artworkLoaded(_ made: MPMediaItemArtwork, for url: URL) {
        guard url == artworkURL else { return }
        artwork = made
        if var details = info.nowPlayingInfo {
            details[MPMediaItemPropertyArtwork] = made
            info.nowPlayingInfo = details
        }
    }

    /// Made outside the main actor: the system asks for the image on a queue of its own.
    nonisolated private static func makeArtwork(from data: Data) -> MPMediaItemArtwork? {
        guard let size = UIImage(data: data)?.size else { return nil }
        return MPMediaItemArtwork(boundsSize: size) { _ in UIImage(data: data) ?? UIImage() }
    }
}

/// The handlers the system calls from a queue of its own. They are made here, outside the main
/// actor, so that the main actor is not asserted when the system calls them; each one only
/// passes the command on.
private enum Buttons {
    static func tap(
        _ command: MPRemoteCommand,
        as remote: RemoteCommand,
        send: @escaping @Sendable (RemoteCommand) -> Void
    ) {
        command.addTarget { _ in
            send(remote)
            return .success
        }
    }

    static func scrub(
        _ command: MPChangePlaybackPositionCommand,
        send: @escaping @Sendable (RemoteCommand) -> Void
    ) {
        command.addTarget { event in
            guard let event = event as? MPChangePlaybackPositionCommandEvent else {
                return .commandFailed
            }
            send(.seek(seconds: event.positionTime))
            return .success
        }
    }
}
