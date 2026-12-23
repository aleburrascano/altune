import AltuneIcons
import AltuneLibrary
import AltuneOffline
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct SelectionBar: View {
    let tracks: TrackListModel
    let playlists: PlaylistsModel
    let onNotice: (String?) -> Void

    enum Dialog {
        case addToPlaylist
        case delete
    }

    @State private var dialog: Dialog?

    @Environment(\.palette) private var palette
    @Environment(\.offline) private var offline

    init(
        tracks: TrackListModel,
        playlists: PlaylistsModel,
        onNotice: @escaping (String?) -> Void,
        dialog: Dialog? = nil
    ) {
        self.tracks = tracks
        self.playlists = playlists
        self.onNotice = onNotice
        _dialog = State(initialValue: dialog)
    }

    var body: some View {
        let selection = tracks.selection
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack(spacing: Tokens.Spacing.sm) {
                Text(Strings.Library.Selection.Selected.status(count: selection.count))
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityIdentifier("selected-count")
                Spacer(minLength: 0)
                ActionButton(
                    tracks.isEverythingSelected
                        ? Strings.Library.Selection.DeselectAll.action
                        : Strings.Library.Selection.SelectAll.action,
                    action: .librarySelectionSelectAll
                ) {
                    tracks.toggleSelectAll()
                }
                .textStyle(.label)
                .frame(minHeight: Tokens.Size.touchTarget)
                .disabled(selection.isDeleting)
                ActionButton(Strings.Common.Cancel.action, action: .librarySelectionCancel) {
                    selection.clear()
                }
                .textStyle(.label)
                .frame(minHeight: Tokens.Size.touchTarget)
                .disabled(selection.isDeleting)
                .accessibilityIdentifier("selection-cancel")
            }
            ScrollView(.horizontal, showsIndicators: false) {
                actionRow
            }
            .scrollBounceBehavior(.basedOnSize)
            if let failure = selection.failure {
                Text(failure)
                    .textStyle(.label)
                    .foregroundStyle(palette.danger)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .padding(Tokens.Spacing.lg)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(palette.surface)
        .overlay(alignment: .top) { Rectangle().fill(palette.border).frame(height: 1) }
        .accessibilityElement(children: .contain)
        .confirmationDialog(
            Strings.Library.Selection.DeleteDialog.title(count: selection.count),
            isPresented: $dialog.shows(.delete),
            titleVisibility: .visible
        ) {
            ActionButton(
                Strings.Library.Delete.action, action: .librarySelectionDeleteConfirm,
                role: .destructive
            ) {
                Task { await selection.deleteSelected() }
            }
            ActionButton(
                Strings.Common.Cancel.action, action: .librarySelectionDeleteCancel, role: .cancel
            ) {}
        } message: {
            Text(Strings.Library.Selection.DeleteDialog.body)
        }
        .sheet(isPresented: $dialog.shows(.addToPlaylist)) {
            AddToPlaylistSheet(
                playlists: playlists, trackIDs: tracks.selectedTracks.map(\.id)
            ) { text in
                onNotice(text)
                selection.clear()
            }
        }
    }

    private var actionRow: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            ActionButton(.librarySelectionPlaylistAdd) {
                dialog = .addToPlaylist
            } label: {
                Label(Strings.Library.AddToPlaylist.action, systemImage: Icon.addToQueue.systemName)
            }
            .accessibilityIdentifier("selection-add-to-playlist")
            if let offline {
                offlineButton(offline)
            }
            ActionButton(.librarySelectionQueue) {
                tracks.addSelectedToQueue()
                onNotice(tracks.playback.notice)
            } label: {
                Label(Strings.Library.Queue.Last.action, systemImage: Icon.queue.systemName)
            }
            .accessibilityIdentifier("selection-add-to-queue")
            if tracks.selection.isDeleting {
                ProgressView()
                    .frame(minHeight: Tokens.Size.touchTarget)
            } else {
                ActionButton(.librarySelectionDeleteOpen, role: .destructive) {
                    dialog = .delete
                } label: {
                    Label(Strings.Library.Delete.action, systemImage: Icon.delete.systemName)
                }
                .accessibilityIdentifier("selection-delete")
            }
        }
        .buttonStyle(PillButtonStyle(kind: .secondary))
        .disabled(tracks.selection.isDeleting)
    }

    private func offlineButton(_ offline: OfflineControls) -> some View {
        let eligibility = offline.eligibility(of: tracks.selectedTracks)
        return ActionButton(.librarySelectionOfflineApply) {
            Task {
                await offline.apply(eligibility)
                tracks.selection.clear()
            }
        } label: {
            Label(
                eligibility.selectionLabel,
                systemImage: (eligibility.allSaved ? Icon.cancelCircle : Icon.download).systemName)
        }
        .disabled(eligibility.downloadableIDs.isEmpty)
        .accessibilityIdentifier("selection-offline")
    }
}
