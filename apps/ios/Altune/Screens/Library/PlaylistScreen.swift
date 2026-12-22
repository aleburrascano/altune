import AltuneIcons
import AltuneLibrary
import AltuneOffline
import AltuneShared
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct PlaylistScreen: View {
    let feature: LibraryFeature
    let onOpen: @MainActor (LibraryRoute) -> Void

    private enum Dialog {
        case rename
        case addTracks
        case delete
    }

    @State private var page: PlaylistDetailModel
    @State private var dialog: Dialog?
    @State private var removing: LibraryEntry?
    @State private var detailing: LibraryEntry?
    @State private var notice: String?
    @State private var failure: String?

    @Environment(\.dismiss) private var dismiss
    @Environment(\.offline) private var offline

    init(
        id: String,
        feature: LibraryFeature,
        playlists: PlaylistsModel,
        onOpen: @escaping @MainActor (LibraryRoute) -> Void
    ) {
        self.feature = feature
        self.onOpen = onOpen
        _page = State(initialValue: feature.makePlaylistDetail(id: id, playlists: playlists))
    }

    var body: some View {
        DetailPage {
            switch page.state {
            case .loading:
                LoadingRow(label: Strings.Library.Playlist.Loading.status)
            case .failed(let failure):
                failed(failure)
            case .loaded(let detail):
                loaded(detail)
            }
        }
        .task { await page.loadIfNeeded() }
        .refreshable { await page.refresh() }
        .reloadsOnLibraryChange { await page.refresh() }
        .onDisappear { page.stopPolling() }
        .sheet(isPresented: $dialog.shows(.rename)) {
            NameSheet(
                title: Strings.Library.Playlist.Rename.title, initial: page.playlist?.name ?? "",
                submitLabel: Strings.Library.Playlist.Rename.action, action: .playlistsRename
            ) { name in
                await page.rename(to: name).failureText
            }
        }
        .sheet(item: $detailing) { track in
            TrackDetailsSheet(model: page.actions.details(of: track))
        }
        .sheet(isPresented: $dialog.shows(.addTracks)) {
            AddTracksSheet(feature: feature, page: page) { text in
                notice = text
            }
        }
        .confirmationDialog(
            Strings.Library.Playlist.DeleteDialog.title(name: page.playlist?.name ?? ""),
            isPresented: $dialog.shows(.delete),
            titleVisibility: .visible
        ) {
            ActionButton(
                Strings.Library.Playlist.Delete.action, action: .playlistsDelete, role: .destructive
            ) {
                Task { await delete() }
            }
            ActionButton(
                Strings.Common.Cancel.action, action: .playlistsDeleteCancel, role: .cancel
            ) {}
        } message: {
            Text(Strings.Library.Playlist.DeleteDialog.body)
        }
        .confirmationDialog(
            Strings.Library.Track.RemoveDialog.title(title: removing?.title ?? ""),
            isPresented: isRemoving,
            titleVisibility: .visible,
            presenting: removing
        ) { track in
            ActionButton(
                Strings.Library.Playlist.RemoveTrack.action, action: .playlistsTrackRemove,
                role: .destructive
            ) {
                Task { await remove(track) }
            }
            ActionButton(
                Strings.Common.Cancel.action, action: .playlistsTrackRemoveCancel, role: .cancel
            ) {}
        } message: { _ in
            Text(Strings.Library.Track.RemoveDialog.body)
        }
    }

    private var isRemoving: Binding<Bool> {
        Binding(get: { removing != nil }, set: { if !$0 { removing = nil } })
    }

    @ViewBuilder private func failed(_ failure: RequestFailure) -> some View {
        if failure.isGone {
            EmptyStateView(
                icon: Icon.playlist,
                title: Strings.Library.Playlist.Gone.title,
                message: Strings.Library.Playlist.Gone.body
            )
        } else {
            ErrorNotice(
                message: Strings.Library.Playlist.Load.failed(reason: failure.reason),
                onRetry: { Task { await page.load() } },
                retryAction: .playlistsLoadRetry
            )
        }
    }

    @ViewBuilder private func loaded(_ detail: PlaylistDetail) -> some View {
        DetailHeader(
            title: detail.playlist.name,
            line: LibraryDisplay.summary(
                trackCount: detail.playlist.trackCount,
                totalDurationSeconds: detail.totalDurationSeconds),
            note: LibraryDisplay.dates(detail.playlist),
            imageURL: detail.playlist.artworkURLs.first
        ) {
            if !detail.tracks.isEmpty {
                PlayControls(isLoading: false, onPlayAll: page.playAll, onShuffle: page.shuffle)
            }
            manage(tracks: detail.tracks)
            ActionMessages(
                failure: failure ?? page.actions.failure, notice: notice ?? page.playback.notice)
        }
        if detail.tracks.isEmpty {
            MutedText(Strings.Library.Playlist.empty)
        } else {
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                ForEach(detail.tracks) { track in
                    row(track, among: detail.tracks)
                }
            }
        }
    }

    private func manage(tracks: [LibraryEntry]) -> some View {
        HStack(spacing: Tokens.Spacing.sm) {
            ActionButton(.playlistsAddTracksOpen) {
                dialog = .addTracks
            } label: {
                Label(Strings.Library.Playlist.AddTracks.action, systemImage: Icon.add.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityIdentifier("playlist-add-tracks")
            Menu {
                if let offline {
                    offlineAction(offline, tracks: tracks)
                }
                ActionButton(.playlistsRenameOpen) {
                    dialog = .rename
                } label: {
                    Label(
                        Strings.Library.Playlist.Rename.action, systemImage: Icon.rename.systemName)
                }
                ActionButton(.playlistsDeleteOpen, role: .destructive) {
                    dialog = .delete
                } label: {
                    Label(
                        Strings.Library.Playlist.Delete.action, systemImage: Icon.delete.systemName)
                }
            } label: {
                Label(Strings.Library.Playlist.More.action, systemImage: Icon.more.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityIdentifier("playlist-more")
        }
        .disabled(page.isBusy)
    }

    private func offlineAction(_ offline: OfflineControls, tracks: [LibraryEntry]) -> some View {
        let eligibility = offline.eligibility(of: tracks)
        let action = eligibility.groupAction
        return ActionButton(.playlistsOfflineApply) {
            Task { await offline.apply(eligibility) }
        } label: {
            Label(
                action.label,
                systemImage: (eligibility.allSaved ? Icon.cancelCircle : Icon.download).systemName)
        }
        .disabled(action == .nothing)
        .accessibilityIdentifier("playlist-offline")
    }

    private func row(_ track: LibraryEntry, among tracks: [LibraryEntry]) -> some View {
        TrackRow(
            track: track,
            mode: .browsing,
            isBusy: page.actions.isBusy(track.id),
            onTap: { page.playback.play(track, in: tracks) },
            menuItems: {
                TrackMenuItems(
                    track: track,
                    among: tracks,
                    playback: page.playback,
                    actions: page.actions,
                    onShowDetails: { detailing = track },
                    links: TrackLinks(scope: .all, onOpen: onOpen),
                    move: TrackMenuItems.Move(
                        canMoveUp: page.canMove(track, by: -1),
                        canMoveDown: page.canMove(track, by: 1),
                        perform: { step in
                            Task { failure = await page.move(track, by: step).failureText }
                        }),
                    removal: TrackMenuItems.Removal(
                        name: .playlistsTrackRemoveOpen,
                        title: Strings.Library.Playlist.RemoveTrack.title, icon: Icon.removeCircle,
                        action: { removing = track })
                )
            }
        )
    }

    private func remove(_ track: LibraryEntry) async {
        let outcome = await page.remove(track)
        failure = outcome.failureText
        if case .done(let text) = outcome { notice = text }
    }

    private func delete() async {
        let outcome = await page.delete()
        if case .done = outcome {
            dismiss()
        } else {
            failure = outcome.failureText
        }
    }
}
