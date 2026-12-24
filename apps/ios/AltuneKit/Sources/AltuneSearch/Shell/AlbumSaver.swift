import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumSaver {
    private var state = SaveAllState.idle

    @ObservationIgnored private let send: AlbumSend
    @ObservationIgnored private let rows: RowActions

    public var isSaving: Bool {
        state.isSaving
    }

    public var message: String? {
        state.outcome?.text
    }

    init(send: AlbumSend, rows: RowActions) {
        self.send = send
        self.rows = rows
    }

    func saveAll(
        _ tracks: [Hit], from album: Hit, then finish: @MainActor () async -> Void
    ) async {
        let unsaved = SaveAll.unsaved(tracks)
        let batch = SaveAll.batch(unsaved, from: album)
        guard SaveAll.starts(isSaving: isSaving, batch: batch) else { return }
        state = .saving
        let added = await rows.saveAll(unsaved) { [send] writing in
            SaveAll.added(await send.save(batch, writing), of: unsaved)
        }
        let outcome = SaveAllOutcome(asked: batch.count, added: added.count)
        state = .finishing(outcome)
        await finish()
        state = .ended(outcome)
    }
}

struct AlbumSend: Sendable {
    let library: any LibraryServer
    let signals: SearchSignals

    @MainActor
    func save(_ tracks: [NewTrack], _ writing: Writing) async -> [Int] {
        let numbered = Array(tracks.enumerated())
        return await withTaskGroup(of: TrackSaved.self) { group in
            for (index, track) in numbered.prefix(SaveAll.maximumInFlight) {
                group.addTask { await saveOne(track, at: index, writing) }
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
                    group.addTask { await saveOne(next.element, at: next.offset, writing) }
                }
            }
            return added
        }
    }

    @MainActor
    private func saveOne(_ track: NewTrack, at index: Int, _ writing: Writing) async -> TrackSaved {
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
