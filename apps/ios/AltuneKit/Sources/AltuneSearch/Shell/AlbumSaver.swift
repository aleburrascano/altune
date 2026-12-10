import AltuneShared
import Observation

/// "Save all" on an album: saves the tracks the server does not mark as owned, at most
/// `SaveAll.maximumInFlight` at a time, then says how many saved and how many failed. It can be
/// pressed again.
@MainActor
@Observable
public final class AlbumSaver {
    public private(set) var isSaving = false
    public private(set) var message: String?

    @ObservationIgnored public var onFinished: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored private let library: any LibraryServer

    init(library: any LibraryServer) {
        self.library = library
    }

    public func saveAll(_ tracks: [Hit], from album: Hit) async {
        let batch = SaveAll.unsaved(tracks).map { SaveAll.newTrack($0, from: album) }
        guard !isSaving, !batch.isEmpty else { return }
        isSaving = true
        message = nil
        let outcome = await Self.save(batch, to: library)
        message = outcome.text
        isSaving = false
        await onFinished?()
    }

    private static func save(
        _ tracks: [NewTrack],
        to library: any LibraryServer
    ) async -> SaveAllOutcome {
        let saved = await withTaskGroup(of: Bool.self) { group in
            for track in tracks.prefix(SaveAll.maximumInFlight) {
                group.addTask { await Self.saveOne(track, to: library) }
            }
            var waiting = tracks.dropFirst(SaveAll.maximumInFlight)
            var count = 0
            for await done in group {
                if done { count += 1 }
                if let track = waiting.popFirst() {
                    group.addTask { await Self.saveOne(track, to: library) }
                }
            }
            return count
        }
        return SaveAllOutcome(saved: saved, failed: tracks.count - saved)
    }

    private static func saveOne(_ track: NewTrack, to library: any LibraryServer) async -> Bool {
        do throws(RequestFailure) {
            _ = try await library.addTrack(track)
            return true
        } catch {
            return false
        }
    }
}
