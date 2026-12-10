import AltunePlayback
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class PlayerCaptureTests: CaptureTestCase {
    private func player<Content: View>(
        _ name: String,
        needsLyrics: Bool = false,
        @ViewBuilder screen: () -> Content
    ) async throws {
        try await capture(name) { _ in
            let services = CaptureFixtures.services(playing: true)
            return Shot(
                screen().appEnvironment(services),
                ready: {
                    CaptureFixtures.isPlaying(services)
                        && (!needsLyrics || services.lyrics.view == .synced)
                })
        }
    }

    func testCapturesTheFullPlayer() async throws {
        try await player("player-full") { FullPlayerView() }
    }

    func testCapturesTheQueue() async throws {
        try await player("player-queue") { QueueSheet() }
    }

    func testCapturesTheLyrics() async throws {
        try await player("player-lyrics", needsLyrics: true) { LyricsSheet() }
    }

    func testCapturesTheOptions() async throws {
        try await player("player-options") { PlayerOptionsSheet() }
    }
}
