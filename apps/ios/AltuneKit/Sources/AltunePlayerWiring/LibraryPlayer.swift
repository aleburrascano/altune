import AltuneLibrary
import AltunePlayback
import Foundation

extension QueueTrack {
    public init(_ entry: LibraryEntry) {
        self = .library(
            id: entry.id,
            title: entry.title,
            artist: entry.artist,
            artworkURL: entry.artworkURL,
            durationSeconds: entry.durationSeconds.map(Double.init))
    }
}

public struct LibraryPlayer: LibraryPlayback {
    private let player: PlayerController
    private let randomStart: @Sendable (Int) -> Int

    /// `randomStart` picks the first track of a shuffle from a list of the given length, because the
    /// queue keeps the current track first and shuffles only the rest.
    public init(
        player: PlayerController,
        randomStart: @escaping @Sendable (Int) -> Int = { Int.random(in: 0..<$0) }
    ) {
        self.player = player
        self.randomStart = randomStart
    }

    public func play(_ track: LibraryEntry, in tracks: [LibraryEntry]) -> String? {
        MainActor.assumeIsolated {
            let start = tracks.firstIndex { $0.id == track.id } ?? 0
            player.playTracks(tracks.map(QueueTrack.init), startIndex: start)
            return nil
        }
    }

    public func play(all tracks: [LibraryEntry]) -> String? {
        MainActor.assumeIsolated {
            player.playTracks(tracks.map(QueueTrack.init), startIndex: 0)
            return nil
        }
    }

    public func shuffle(_ tracks: [LibraryEntry]) -> String? {
        MainActor.assumeIsolated {
            guard !tracks.isEmpty else { return nil }
            let start = min(max(randomStart(tracks.count), 0), tracks.count - 1)
            player.playTracks(tracks.map(QueueTrack.init), startIndex: start)
            if !player.snapshot.shuffled { player.toggleShuffle() }
            return nil
        }
    }

    public func addToQueue(_ tracks: [LibraryEntry]) -> String? {
        MainActor.assumeIsolated {
            player.enqueue(tracks.map(QueueTrack.init))
            let count = tracks.count
            return count == 1 ? "Added to your queue." : "Added \(count) tracks to your queue."
        }
    }
}
