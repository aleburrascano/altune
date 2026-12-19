import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumSaver {
    public private(set) var isSaving = false
    public private(set) var message: String?

    @ObservationIgnored public var onFinished: (@MainActor @Sendable () async -> Void)?
    @ObservationIgnored package var onAdded: (@MainActor ([Hit]) -> Void)?
    @ObservationIgnored private let library: any LibraryServer
    @ObservationIgnored private let signals: SearchSignals

    init(library: any LibraryServer, signals: SearchSignals) {
        self.library = library
        self.signals = signals
    }

    public func saveAll(_ tracks: [Hit], from album: Hit) async {
        let unsaved = SaveAll.unsaved(tracks)
        let batch = unsaved.map { NewTrack(hit: $0, from: album) }
        guard SaveAll.starts(isSaving: isSaving, batch: batch) else { return }
        isSaving = true
        message = nil
        let added = await Self.save(batch, to: library, signals: signals)
        message = SaveAllOutcome(saved: added.count, failed: batch.count - added.count).text
        onAdded?(added.map { unsaved[$0] })
        await onFinished?()
        isSaving = false
    }

    private static func save(
        _ tracks: [NewTrack],
        to library: any LibraryServer,
        signals: SearchSignals
    ) async -> [Int] {
        let numbered = Array(tracks.enumerated())
        return await withTaskGroup(of: TrackSaved.self) { group in
            for (index, track) in numbered.prefix(SaveAll.maximumInFlight) {
                group.addTask { await Self.saveOne(track, at: index, to: library) }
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
                    group.addTask { await Self.saveOne(next.element, at: next.offset, to: library) }
                }
            }
            return added.sorted()
        }
    }

    private static func saveOne(
        _ track: NewTrack, at index: Int, to library: any LibraryServer
    ) async -> TrackSaved {
        let about = track.about
        do throws(RequestFailure) {
            _ = try await library.addTrack(track)
            return TrackSaved(index: index, about: about, failure: nil)
        } catch {
            return TrackSaved(index: index, about: about, failure: error)
        }
    }
}

private struct TrackSaved: Sendable {
    let index: Int
    let about: String?
    let failure: RequestFailure?
}
