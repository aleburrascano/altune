import AltuneIcons
import AltuneLibrary
import AltuneSearch
import AltuneShared
import SwiftUI

struct FeaturingScreen: View {
    let onOpen: (DetailTarget) -> Void

    @State private var model: FeaturingModel
    @State private var topMatch: TopMatchModel
    @State private var playlists: PlaylistsModel
    @State private var removing: LibraryEntry?
    @State private var adding: [String] = []
    @State private var isAdding = false
    @State private var notice: String?

    @Environment(\.palette) private var palette

    init(
        artist: FeaturedArtist,
        feature: LibraryFeature,
        search: SearchFeature,
        onOpen: @escaping (DetailTarget) -> Void
    ) {
        self.onOpen = onOpen
        _model = State(initialValue: feature.makeFeaturing(artist))
        _topMatch = State(initialValue: search.makeTopMatch())
        _playlists = State(initialValue: feature.makePlaylistsModel())
    }

    private var name: String {
        model.artist.name.isEmpty ? "this artist" : model.artist.name
    }

    var body: some View {
        DetailPage {
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text("Featuring")
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                Text(name)
                    .textStyle(.displayL)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityAddTraits(.isHeader)
            }
            content
        }
        .task { await model.loadIfNeeded() }
        .refreshable { await model.refresh() }
        .reloadsOnLibraryChange { await model.refresh() }
        .onChange(of: topMatch.match) { _, target in
            if let target { onOpen(target) }
        }
        .onDisappear {
            model.stopPolling()
            topMatch.cancel()
        }
        .confirmationDialog(
            "Delete \(removing?.title ?? "this track")?",
            isPresented: isRemoving,
            titleVisibility: .visible,
            presenting: removing
        ) { track in
            Button("Delete", role: .destructive) {
                Task { await model.actions.delete(track) }
            }
        } message: { _ in
            Text("It leaves your library. This cannot be undone.")
        }
        .sheet(isPresented: $isAdding) {
            AddToPlaylistSheet(playlists: playlists, trackIDs: adding) { text in
                notice = text
            }
        }
    }

    private var isRemoving: Binding<Bool> {
        Binding(get: { removing != nil }, set: { if !$0 { removing = nil } })
    }

    @ViewBuilder private var content: some View {
        if model.linkIsIncomplete {
            MutedText("This link is incomplete, so there is no artist to show.")
        } else {
            switch model.state {
            case .loading:
                LoadingRow(label: "Loading tracks\u{2026}")
            case .failed(let failure):
                ErrorNotice(
                    message: failure.message(whileTrying: "load tracks"),
                    onRetry: { Task { await model.load() } }
                )
            case .loaded(let list):
                loaded(list)
            }
        }
    }

    @ViewBuilder private func loaded(_ list: FeaturingList) -> some View {
        if list.items.isEmpty {
            empty
        } else {
            MutedText(LibraryDisplay.countLabel(list.items.count, "track"))
            PlayControls(
                isLoading: false,
                onPlayAll: { model.playback.playAll(list.items) },
                onShuffle: { model.playback.shuffle(list.items) }
            )
            ActionMessages(
                failure: model.actions.failure, notice: notice ?? model.playback.notice)
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                ForEach(list.items) { track in
                    row(track, among: list.items)
                }
            }
        }
    }

    @ViewBuilder private var empty: some View {
        MutedText("None of your library features \(name) yet.")
        if !model.artist.name.isEmpty {
            Button(exploreLabel, action: explore)
                .buttonStyle(PillButtonStyle(kind: .primary))
                .disabled(topMatch.isSearching)
                .accessibilityIdentifier("featuring-explore")
            if let failure = topMatch.failure {
                Text(failure)
                    .textStyle(.label)
                    .foregroundStyle(palette.danger)
                    .fixedSize(horizontal: false, vertical: true)
            }
            if let missing = topMatch.missing {
                MutedText(missing)
            }
        }
    }

    private var exploreLabel: String {
        topMatch.isSearching ? "Searching\u{2026}" : "Search for \(name)"
    }

    private func explore() {
        topMatch.explore(model.artist.name)
    }

    private func row(_ track: LibraryEntry, among tracks: [LibraryEntry]) -> some View {
        TrackRow(
            track: track,
            mode: .browsing,
            isBusy: model.actions.isBusy(track.id),
            onTap: { model.playback.play(track, in: tracks) },
            menuItems: {
                TrackMenuItems(
                    track: track,
                    among: tracks,
                    playback: model.playback,
                    actions: model.actions,
                    onAddToPlaylist: {
                        adding = [track.id]
                        isAdding = true
                    },
                    removal: TrackMenuItems.Removal(
                        title: "Delete from library", icon: Icon.delete,
                        action: { removing = track })
                )
            }
        )
    }
}
