import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumSaver {
    public private(set) var isSaving = false
    public private(set) var message: String?

    @ObservationIgnored private let onFinished: @MainActor @Sendable () async -> Void
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let rows: RowActions
    @ObservationIgnored private let signals: SearchSignals

    init(
        library: any LibraryServer,
        rows: RowActions,
        signals: SearchSignals,
        onFinished: @escaping @MainActor @Sendable () async -> Void
    ) {
        self.onFinished = onFinished
        self.library = library
        self.rows = rows
        self.signals = signals
    }

    public func saveAll(_ tracks: [Hit], from album: Hit) async {
        let unsaved = SaveAll.unsaved(tracks)
        let batch = SaveAll.batch(unsaved, from: album)
        guard SaveAll.starts(isSaving: isSaving, batch: batch) else { return }
        isSaving = true
        message = nil
        let added = await rows.saveAll(unsaved) { [library, signals] writing in
            SaveAll.added(
                await Self.save(batch, to: library, signals: signals, writing), of: unsaved)
        }
        message = SaveAllOutcome(asked: batch.count, added: added.count).text
        await onFinished()
        isSaving = false
    }

    private static func save(
        _ tracks: [NewTrack],
        to library: any LibraryServer,
        signals: SearchSignals,
        _ writing: Writing
    ) async -> [Int] {
        let numbered = Array(tracks.enumerated())
        return await withTaskGroup(of: TrackSaved.self) { group in
            for (index, track) in numbered.prefix(SaveAll.maximumInFlight) {
                group.addTask { await Self.saveOne(track, at: index, to: library, writing) }
            }
            var waiting = numbered.dropFirst(SaveAll.maximumInFlight)
            var added: [Int] = []
            for await saved in group {
                if let failure = saved.failure {
                    signals.report(.saveAllTrack, about: saved.about, failure)
                } else {
                    added.append(saved.index)
                }
                if let next = waiting.popFirst() {
                    group.addTask {
                        await Self.saveOne(next.element, at: next.offset, to: library, writing)
                    }
                }
            }
            return added
        }
    }

    private static func saveOne(
        _ track: NewTrack, at index: Int, to library: any LibraryServer, _ writing: Writing
    ) async -> TrackSaved {
        let about = track.about
        do throws(RequestFailure) {
            _ = try await library.addTrack(track, writing)
            return TrackSaved(index: index, about: about, failure: nil)
        } catch {
            return TrackSaved(index: index, about: about, failure: error)
        }
    }
}

private struct TrackSaved: Sendable {
    let index: Int
    let about: FailureSubject?
    let failure: RequestFailure?
}
