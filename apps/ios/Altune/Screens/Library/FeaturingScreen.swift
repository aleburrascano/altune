import AltuneIcons
import AltuneLibrary
import AltuneSearch
import AltuneShared
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct FeaturingScreen: View {
    let onOpen: (DetailTarget) -> Void

    @State private var model: FeaturingModel
    @State private var topMatch: TopMatchModel
    @State private var playlists: PlaylistsModel
    @State private var removing: LibraryEntry?
    @State private var detailing: LibraryEntry?
    @State private var adding: [String] = []
    @State private var showsAddToPlaylist = false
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
        model.artist.name.isEmpty ? Strings.Library.Featuring.ThisArtist.title : model.artist.name
    }

    var body: some View {
        DetailPage {
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(Strings.Library.Featuring.title)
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
            Strings.Library.Track.DeleteDialog.title(title: removing?.title ?? ""),
            isPresented: isRemoving,
            titleVisibility: .visible,
            presenting: removing
        ) { track in
            ActionButton(
                Strings.Library.Delete.action, action: .libraryBrowseTrackDelete,
                role: .destructive
            ) {
                Task { await model.actions.delete(track) }
            }
        } message: { _ in
            Text(Strings.Library.Track.DeleteDialog.body)
        }
        .sheet(item: $detailing) { track in
            TrackDetailsSheet(model: model.actions.details(of: track))
        }
        .sheet(isPresented: $showsAddToPlaylist) {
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
            MutedText(Strings.Library.Featuring.Incomplete.failed)
        } else {
            switch model.state {
            case .loading:
                LoadingRow(label: Strings.Library.Featuring.Loading.status)
            case .failed(let failure):
                ErrorNotice(
                    message: Strings.Library.Featuring.failed(reason: failure.reason),
                    onRetry: { Task { await model.load() } },
                    retryAction: .featuringLoadRetry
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
            MutedText(Strings.Library.Tracks.count(count: list.items.count))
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
        MutedText(Strings.Library.Featuring.empty(name: name))
        if !model.artist.name.isEmpty {
            ActionButton(exploreLabel, action: .featuringExplore, perform: explore)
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
        topMatch.isSearching
            ? Strings.Library.Featuring.Searching.status
            : Strings.Library.Featuring.Explore.action(name: name)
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
                        showsAddToPlaylist = true
                    },
                    onShowDetails: { detailing = track },
                    removal: TrackMenuItems.Removal(
                        name: .libraryBrowseTrackDeleteOpen,
                        title: Strings.Library.Track.DeleteFromLibrary.action, icon: Icon.delete,
                        action: { removing = track })
                )
            }
        )
    }
}
