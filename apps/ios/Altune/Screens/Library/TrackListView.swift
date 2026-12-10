import AltuneLibrary
import SwiftUI

/// The library tracks of one list: rows that play on a tap, choose while choosing, and open a
/// menu. Deleting asks first. What an add did is handed to `onNotice` for the screen to show.
struct TrackListView: View {
    let tracks: TrackListModel
    let playlists: PlaylistsModel
    let emptyText: String
    let onNotice: (String?) -> Void

    @State private var removing: LibraryEntry?
    @State private var adding: [String] = []
    @State private var isAdding = false

    var body: some View {
        PagedBody(
            list: tracks.list,
            action: "load your tracks",
            emptyText: emptyText
        ) { items in
            ForEach(items) { track in
                row(track, among: items)
            }
        }
        .onChange(of: tracks.list.items) {
            tracks.startPolling()
        }
        .confirmationDialog(
            "Delete \(removing?.title ?? "this track")?",
            isPresented: isRemoving,
            titleVisibility: .visible,
            presenting: removing
        ) { track in
            Button("Delete", role: .destructive) {
                Task { await tracks.actions.delete(track) }
            }
        } message: { _ in
            Text("It leaves your library. This cannot be undone.")
        }
        .sheet(isPresented: $isAdding) {
            AddToPlaylistSheet(playlists: playlists, trackIDs: adding) { text in
                onNotice(text)
            }
        }
    }

    private var isRemoving: Binding<Bool> {
        Binding(get: { removing != nil }, set: { if !$0 { removing = nil } })
    }

    private func row(_ track: LibraryEntry, among items: [LibraryEntry]) -> some View {
        let selection = tracks.selection
        return TrackRow(
            track: track,
            mode: selection.isSelecting
                ? .choosing(isChosen: selection.isSelected(track.id)) : .browsing,
            isBusy: tracks.actions.isBusy(track.id),
            onTap: {
                if selection.isSelecting {
                    selection.toggle(track.id)
                } else {
                    tracks.playback.play(track, in: items)
                }
            },
            menuItems: {
                TrackMenuItems(
                    track: track,
                    among: items,
                    playback: tracks.playback,
                    actions: tracks.actions,
                    onSelect: { selection.toggle(track.id) },
                    onAddToPlaylist: {
                        adding = [track.id]
                        isAdding = true
                    },
                    removal: TrackMenuItems.Removal(
                        title: "Delete from library", systemImage: "trash",
                        action: { removing = track })
                )
            }
        )
    }
}
