import AltuneIcons
import AltuneLibrary
import AltuneStrings
import SwiftUI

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
            failed: Strings.Library.Tracks.failed(reason:),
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
            Strings.Library.Track.DeleteDialog.title(title: removing?.title ?? ""),
            isPresented: isRemoving,
            titleVisibility: .visible,
            presenting: removing
        ) { track in
            Button(Strings.Library.Delete.action, role: .destructive) {
                Task { await tracks.actions.delete(track) }
            }
        } message: { _ in
            Text(Strings.Library.Track.DeleteDialog.body)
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
                        title: Strings.Library.Track.DeleteFromLibrary.action, icon: Icon.delete,
                        action: { removing = track })
                )
            }
        )
    }
}
