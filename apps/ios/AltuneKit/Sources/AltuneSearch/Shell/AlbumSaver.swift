import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumSaver {
    public private(set) var isSaving = false
    public private(set) var message: String?

    @ObservationIgnored public var onFinished: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let signals: SearchSignals

    init(library: any LibraryServer, signals: SearchSignals) {
        self.library = library
        self.signals = signals
    }

    public func saveAll(_ tracks: [Hit], from album: Hit) async {
        let batch = SaveAll.unsaved(tracks).map { SaveAll.newTrack($0, from: album) }
        guard !isSaving, !batch.isEmpty else { return }
        isSaving = true
        message = nil
        let outcome = await Self.save(batch, to: library, signals: signals)
        message = outcome.text
        isSaving = false
        await onFinished?()
    }

    private static func save(
        _ tracks: [NewTrack],
        to library: any LibraryServer,
        signals: SearchSignals
    ) async -> SaveAllOutcome {
        let saved = await withTaskGroup(of: (String?, RequestFailure?).self) { group in
            for track in tracks.prefix(SaveAll.maximumInFlight) {
                group.addTask { await Self.saveOne(track, to: library) }
            }
            var waiting = tracks.dropFirst(SaveAll.maximumInFlight)
            var count = 0
            for await (about, failure) in group {
                if let failure {
                    signals.report(.saveAllTrack, about: about, failure)
                } else {
                    count += 1
                }
                if let track = waiting.popFirst() {
                    group.addTask { await Self.saveOne(track, to: library) }
                }
            }
            return count
        }
        return SaveAllOutcome(saved: saved, failed: tracks.count - saved)
    }

    private static func saveOne(
        _ track: NewTrack, to library: any LibraryServer
    ) async -> (String?, RequestFailure?) {
        let about = track.sources.first?.reference
        do throws(RequestFailure) {
            _ = try await library.addTrack(track)
            return (about, nil)
        } catch {
            return (about, error)
        }
    }
}
