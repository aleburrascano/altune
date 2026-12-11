import AltuneIcons
import AltuneLibrary
import AltuneOffline
import AltuneStrings
import SwiftUI

struct SelectionBar: View {
    let tracks: TrackListModel
    let playlists: PlaylistsModel
    let onNotice: (String?) -> Void

    @State private var isConfirming: Bool
    @State private var isAdding = false

    @Environment(\.palette) private var palette
    @Environment(\.offline) private var offline

    init(
        tracks: TrackListModel,
        playlists: PlaylistsModel,
        onNotice: @escaping (String?) -> Void,
        isConfirming: Bool = false
    ) {
        self.tracks = tracks
        self.playlists = playlists
        self.onNotice = onNotice
        _isConfirming = State(initialValue: isConfirming)
    }

    var body: some View {
        let selection = tracks.selection
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack(spacing: Tokens.Spacing.sm) {
                Text("\(selection.count) selected")
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityIdentifier("selected-count")
                Spacer(minLength: 0)
                Button(tracks.isEverythingSelected ? "Deselect all" : "Select all") {
                    tracks.toggleSelectAll()
                }
                .textStyle(.label)
                .frame(minHeight: Tokens.Size.touchTarget)
                .disabled(selection.isDeleting)
                Button(Strings.Common.Cancel.action) { selection.clear() }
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
            "Delete \(LibraryDisplay.countLabel(selection.count, "track"))?",
            isPresented: $isConfirming,
            titleVisibility: .visible
        ) {
            Button(
                "Delete \(LibraryDisplay.countLabel(selection.count, "track"))", role: .destructive
            ) {
                Task { await selection.deleteSelected() }
            }
        } message: {
            Text("They leave your library. This cannot be undone.")
        }
        .sheet(isPresented: $isAdding) {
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
            Button {
                isAdding = true
            } label: {
                Label("Playlist", systemImage: Icon.addToQueue.systemName)
            }
            .accessibilityLabel("Add to playlist")
            .accessibilityIdentifier("selection-add-to-playlist")
            if let offline {
                offlineButton(offline)
            }
            Button {
                tracks.addSelectedToQueue()
                onNotice(tracks.playback.notice)
            } label: {
                Label("Queue", systemImage: Icon.queue.systemName)
            }
            .accessibilityLabel("Add to queue")
            .accessibilityIdentifier("selection-add-to-queue")
            if tracks.selection.isDeleting {
                ProgressView()
                    .frame(minHeight: Tokens.Size.touchTarget)
            } else {
                Button(role: .destructive) {
                    isConfirming = true
                } label: {
                    Label("Delete", systemImage: Icon.delete.systemName)
                }
                .accessibilityIdentifier("selection-delete")
            }
        }
        .buttonStyle(PillButtonStyle(kind: .secondary))
        .disabled(tracks.selection.isDeleting)
    }

    private func offlineButton(_ offline: OfflineControls) -> some View {
        let eligibility = offline.eligibility(of: tracks.selectedTracks)
        return Button {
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
