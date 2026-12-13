import AltuneLibrary
import AltuneStrings
import SwiftUI

struct GroupTracksScreen: View {
    let target: GroupTarget
    let isArtist: Bool
    let playlists: PlaylistsModel
    let links: TrackLinks

    @State private var tracks: TrackListModel
    @State private var notice: String?

    init(
        target: GroupTarget,
        scope: TrackScope,
        isArtist: Bool,
        feature: LibraryFeature,
        playlists: PlaylistsModel,
        onOpen: @escaping @MainActor (LibraryRoute) -> Void
    ) {
        self.target = target
        self.isArtist = isArtist
        self.playlists = playlists
        links = TrackLinks(scope: scope, onOpen: onOpen)
        _tracks = State(initialValue: feature.makeTrackList(scope: scope))
    }

    var body: some View {
        DetailPage {
            DetailHeader(
                title: target.title, line: target.line, imageURL: target.artworkURL,
                isRound: isArtist
            ) {
                if !tracks.list.items.isEmpty {
                    PlayControls(
                        isLoading: tracks.playback.isLoadingAll,
                        onPlayAll: { Task { await tracks.playAll() } },
                        onShuffle: { Task { await tracks.shuffle() } }
                    )
                }
                ActionMessages(
                    failure: tracks.actions.failure, notice: notice ?? tracks.playback.notice)
            }
            TrackListView(
                tracks: tracks,
                playlists: playlists,
                emptyText: isArtist ? Strings.Library.Artist.empty : Strings.Library.Album.empty,
                links: links,
                onNotice: { notice = $0 }
            )
        }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if tracks.selection.isSelecting {
                SelectionBar(tracks: tracks, playlists: playlists, onNotice: { notice = $0 })
            }
        }
        .task { await tracks.loadIfNeeded() }
        .refreshable { await tracks.refresh() }
        .reloadsOnLibraryChange { await tracks.refresh() }
        .onDisappear { tracks.stopPolling() }
    }
}
