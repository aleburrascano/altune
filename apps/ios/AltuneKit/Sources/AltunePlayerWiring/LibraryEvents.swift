import AltuneLibrary
import AltuneTelemetry

@MainActor
public final class LibraryEvents {
    private let recorder: TelemetryRecorder

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public var signals: LibrarySignals {
        LibrarySignals(
            playlistChange: { [self] kind in playlistChange(kind) },
            selectionDelete: { [self] items in selectionDelete(items) },
            listEndNear: { [self] in listEndNear() })
    }

    private func listEndNear() -> @MainActor @Sendable () -> Void {
        let journey = recorder.begin { ClientEvent.beginListEndNear(env: $0) }
        return { [recorder] in recorder.record(ClientEvent.endNextPageShown(journey: journey)) }
    }

    private func playlistChange(_ kind: PlaylistChangeKind) -> LibrarySignals.Finish {
        let journey = recorder.begin {
            ClientEvent.beginPlaylistChangeRequested(env: $0, kind: Self.wire(kind))
        }
        return { [recorder] succeeded in
            recorder.record(
                ClientEvent.endPlaylistChangeFinished(journey: journey, succeeded: succeeded))
        }
    }

    private func selectionDelete(_ items: Int) -> LibrarySignals.FinishSelection {
        let journey = recorder.begin {
            ClientEvent.beginSelectionActionConfirmed(env: $0, kind: .delete, items: items)
        }
        return { [recorder] done, failed in
            recorder.record(
                ClientEvent.endSelectionActionFinished(
                    journey: journey, allItemsDone: failed == 0, itemsRequested: done + failed,
                    itemsDone: done, itemsFailed: failed))
        }
    }

    private static func wire(_ kind: PlaylistChangeKind) -> EventPlaylistChangeRequestedKind {
        switch kind {
        case .create: .create
        case .rename: .rename
        case .add: .add
        case .remove: .remove
        case .delete: .delete
        case .reorder: .reorder
        }
    }
}
