import AltuneIcons
import AltuneLibrary
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct TrackListView: View {
    let tracks: TrackListModel
    let playlists: PlaylistsModel
    let emptyText: String
    let links: TrackLinks
    let onNotice: (String?) -> Void

    @State private var removing: LibraryEntry?
    @State private var adding: [String] = []
    @State private var showsAddToPlaylist = false
    @State private var numbering: LibraryEntry?
    @State private var numberText = ""
    @State private var detailing: LibraryEntry?

    var body: some View {
        PagedBody(
            list: tracks.list,
            failed: Strings.Library.Tracks.failed(reason:),
            retryAction: .libraryBrowseTracksRetry,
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
            ActionButton(
                Strings.Library.Delete.action, action: .libraryBrowseTrackDelete, role: .destructive
            ) {
                Task { await tracks.actions.delete(track) }
            }
            ActionButton(
                Strings.Common.Cancel.action, action: .libraryBrowseTrackDeleteCancel,
                role: .cancel
            ) {}
        } message: { _ in
            Text(Strings.Library.Track.DeleteDialog.body)
        }
        .alert(
            Strings.Library.Track.Number.title,
            isPresented: Binding(
                get: { numbering != nil }, set: { if !$0 { numbering = nil } }),
            presenting: numbering
        ) { track in
            TextField(Strings.Library.Track.Number.title, text: $numberText)
                .keyboardType(.numberPad)
            ActionButton(
                Strings.Library.Track.Number.action, action: .libraryBrowseTrackNumberSave
            ) {
                guard let number = Int(numberText), number > 0 else { return }
                Task { await tracks.actions.setTrackNumber(track, to: number) }
            }
            ActionButton(
                Strings.Common.Cancel.action, action: .libraryBrowseTrackNumberCancel,
                role: .cancel
            ) {}
        }
        .sheet(item: $detailing) { track in
            TrackDetailsSheet(model: tracks.actions.details(of: track))
        }
        .sheet(isPresented: $showsAddToPlaylist) {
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
                        showsAddToPlaylist = true
                    },
                    onSetTrackNumber: {
                        numberText = ""
                        numbering = track
                    },
                    onShowDetails: { detailing = track },
                    links: links,
                    removal: TrackMenuItems.Removal(
                        name: .libraryBrowseTrackDeleteOpen,
                        title: Strings.Library.Track.DeleteFromLibrary.action, icon: Icon.delete,
                        action: { removing = track })
                )
            }
        )
    }
}
