import AltuneIcons
import AltuneLibrary
import AltuneOffline
import AltuneShared
import AltuneStrings
import SwiftUI

struct PlaylistScreen: View {
    let feature: LibraryFeature

    @State private var page: PlaylistDetailModel
    @State private var isRenaming = false
    @State private var isAddingTracks = false
    @State private var isDeleting = false
    @State private var removing: LibraryEntry?
    @State private var notice: String?
    @State private var failure: String?

    @Environment(\.dismiss) private var dismiss
    @Environment(\.offline) private var offline

    init(id: String, feature: LibraryFeature, playlists: PlaylistsModel) {
        self.feature = feature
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
        .sheet(isPresented: $isRenaming) {
            NameSheet(
                title: Strings.Library.Playlist.Rename.title, initial: page.playlist?.name ?? "",
                submitLabel: Strings.Library.Playlist.Rename.action
            ) { name in
                await page.rename(to: name).failureText
            }
        }
        .sheet(isPresented: $isAddingTracks) {
            AddTracksSheet(feature: feature, page: page) { text in
                notice = text
            }
        }
        .confirmationDialog(
            Strings.Library.Playlist.Delete.title,
            isPresented: $isDeleting,
            titleVisibility: .visible
        ) {
            Button(Strings.Library.Playlist.Delete.action, role: .destructive) {
                Task { await delete() }
            }
        } message: {
            if let name = page.playlist?.name {
                Text(Strings.Library.Playlist.Delete.confirm(name: name))
            }
        }
        .confirmationDialog(
            Strings.Library.Playlist.RemoveTrack.title,
            isPresented: isRemoving,
            titleVisibility: .visible,
            presenting: removing
        ) { track in
            Button(Strings.Library.Playlist.RemoveTrack.action, role: .destructive) {
                Task { failure = await page.remove(track).failureText }
            }
        } message: { track in
            Text(
                Strings.Library.Playlist.RemoveTrack.confirm(
                    track: track.title, playlist: page.playlist?.name ?? ""))
        }
    }

    private var isRemoving: Binding<Bool> {
        Binding(get: { removing != nil }, set: { if !$0 { removing = nil } })
    }

    @ViewBuilder private func failed(_ failure: RequestFailure) -> some View {
        if failure.isGone {
            EmptyStateView(
                icon: Icon.playlist,
                title: "This playlist no longer exists",
                message: "It was deleted. Go back to your library."
            )
        } else {
            ErrorNotice(
                message: failure.message(whileTrying: "load the playlist"),
                onRetry: { Task { await page.load() } }
            )
        }
    }

    @ViewBuilder private func loaded(_ detail: PlaylistDetail) -> some View {
        DetailHeader(
            title: detail.playlist.name,
            line: LibraryDisplay.summary(
                trackCount: detail.playlist.trackCount,
                totalDurationSeconds: detail.totalDurationSeconds),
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
            Button {
                isAddingTracks = true
            } label: {
                Label(Strings.Library.Playlist.AddTracks.action, systemImage: Icon.add.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityIdentifier("playlist-add-tracks")
            Menu {
                if let offline {
                    offlineAction(offline, tracks: tracks)
                }
                Button {
                    isRenaming = true
                } label: {
                    Label(
                        Strings.Library.Playlist.Rename.action, systemImage: Icon.rename.systemName)
                }
                Button(role: .destructive) {
                    isDeleting = true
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
        return Button {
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
                    removal: TrackMenuItems.Removal(
                        title: Strings.Library.Playlist.RemoveTrack.title, icon: Icon.removeCircle,
                        action: { removing = track })
                )
            }
        )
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
