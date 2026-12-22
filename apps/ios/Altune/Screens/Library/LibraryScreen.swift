import AltuneIcons
import AltuneLibrary
import AltunePlayerWiring
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct LibraryTab: View {
    let feature: LibraryFeature

    let confirmingDelete: Bool

    @State private var model: LibraryModel
    @State private var path: [LibraryRoute]
    @Binding var requestedPlaylistID: String?

    init(
        feature: LibraryFeature,
        model: LibraryModel? = nil,
        path: [LibraryRoute] = [],
        confirmingDelete: Bool = false,
        requestedPlaylistID: Binding<String?> = .constant(nil)
    ) {
        self.feature = feature
        _requestedPlaylistID = requestedPlaylistID
        self.confirmingDelete = confirmingDelete
        _model = State(initialValue: model ?? feature.makeLibraryModel())
        _path = State(initialValue: path)
    }

    var body: some View {
        NavigationStack(path: $path) {
            LibraryScreen(
                model: model, confirmingDelete: confirmingDelete, onOpen: { path.append($0) }
            )
            .shellChrome()
            .navigationDestination(for: LibraryRoute.self) { route in
                LibraryDestination(
                    route: route, feature: feature, playlists: model.playlistsModel,
                    onOpen: { path.append($0) })
            }
        }
        .onChange(of: requestedPlaylistID, initial: true) { _, id in
            guard let id else { return }
            path = [.playlist(id)]
            requestedPlaylistID = nil
        }
    }
}

struct LibraryDestination: View {
    let route: LibraryRoute
    let feature: LibraryFeature
    let playlists: PlaylistsModel
    let onOpen: @MainActor (LibraryRoute) -> Void

    var body: some View {
        destination.screenView(route.screen)
    }

    @ViewBuilder private var destination: some View {
        switch route {
        case .playlist(let id):
            PlaylistScreen(id: id, feature: feature, playlists: playlists, onOpen: onOpen)
        case .album(let target):
            GroupTracksScreen(
                target: target, scope: .album(identityKey: target.identityKey), isArtist: false,
                feature: feature, playlists: playlists, onOpen: onOpen)
        case .artist(let target):
            GroupTracksScreen(
                target: target, scope: .artist(identityKey: target.identityKey), isArtist: true,
                feature: feature, playlists: playlists, onOpen: onOpen)
        }
    }
}

struct LibraryScreen: View {
    let model: LibraryModel
    let confirmingDelete: Bool
    let onOpen: @MainActor (LibraryRoute) -> Void

    @State private var text = ""
    @State private var notice: String?
    @State private var showsNewPlaylist = false
    @State private var opened: Journey<LibraryOpenedStart>?

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry

    private static var debounce: Duration { .milliseconds(300) }

    private var listIdentity: String {
        "\(model.chip.rawValue)-\(model.sort.rawValue)-\(model.query)"
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            header
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
                    LibraryControls(model: model, text: $text)
                    messages
                    content
                }
                .padding(.top, Tokens.Spacing.sm)
                .padding(.bottom, Tokens.Spacing._3xl)
            }
            .scrollDismissesKeyboard(.interactively)
            .scrollBounceBehavior(.basedOnSize)
            .refreshable { await model.refresh() }
        }
        .padding(.horizontal, Tokens.Spacing.lg)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .background(palette.canvas)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if let tracks = model.tracks, tracks.selection.isSelecting {
                SelectionBar(
                    tracks: tracks, playlists: model.playlistsModel, onNotice: { notice = $0 },
                    dialog: confirmingDelete ? .delete : nil)
            }
        }
        .onAppear { opened = telemetry.begin { ClientEvent.beginLibraryOpened(env: $0) } }
        .task(id: listIdentity) {
            await model.loadIfNeeded()
            if let opened, model.hasLoadedFirstPage {
                telemetry.record(ClientEvent.endLibraryFirstPageShown(journey: opened))
                self.opened = nil
            }
        }
        .task(id: text) { await search() }
        .reloadsOnLibraryChange { await model.refresh() }
        .onDisappear { model.stopPolling() }
        .sheet(isPresented: $showsNewPlaylist) {
            NameSheet(
                title: Strings.Library.Playlist.New.title, initial: "",
                submitLabel: Strings.Library.Name.Create.action, action: .playlistsCreate
            ) { name in
                await create(named: name)
            }
        }
    }

    private var header: some View {
        HStack(alignment: .center, spacing: Tokens.Spacing.md) {
            Text(Strings.Library.Screen.title)
                .textStyle(.displayL)
                .foregroundStyle(palette.textPrimary)
                .accessibilityAddTraits(.isHeader)
            Spacer(minLength: 0)
            ActionButton(.playlistsNewOpen) {
                showsNewPlaylist = true
            } label: {
                Label(Strings.Library.Playlist.New.action, systemImage: Icon.add.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .primary))
            .accessibilityIdentifier("new-playlist")
        }
        .padding(.top, Tokens.Spacing.sm)
    }

    @ViewBuilder private var messages: some View {
        if let tracks = model.tracks {
            ActionMessages(
                failure: tracks.actions.failure, notice: notice ?? tracks.playback.notice)
        } else if let notice {
            ActionMessages(failure: nil, notice: notice)
        }
    }

    @ViewBuilder private var content: some View {
        switch model.chip {
        case .playlists:
            if let list = model.playlists {
                PlaylistsGrid(list: list)
            }
        case .tracks:
            if let tracks = model.tracks {
                trackSection(tracks)
            }
        case .albums:
            if let list = model.albums {
                AlbumsGrid(list: list, isSearching: !model.query.isEmpty)
            }
        case .artists:
            if let list = model.artists {
                ArtistsGrid(list: list, isSearching: !model.query.isEmpty)
            }
        }
    }

    @ViewBuilder private func trackSection(_ tracks: TrackListModel) -> some View {
        if !tracks.list.items.isEmpty {
            PlayControls(
                isLoading: tracks.playback.isLoadingAll,
                onPlayAll: { Task { await tracks.playAll() } },
                onShuffle: { Task { await tracks.shuffle() } }
            )
        }
        TrackListView(
            tracks: tracks,
            playlists: model.playlistsModel,
            emptyText: model.query.isEmpty
                ? Strings.Library.Tracks.empty : Strings.Library.Tracks.NoMatch.empty,
            links: TrackLinks(scope: .all, onOpen: onOpen),
            onNotice: { notice = $0 }
        )
    }

    private func search() async {
        try? await Task.sleep(for: Self.debounce)
        guard !Task.isCancelled else { return }
        model.setQuery(text)
    }

    private func create(named name: String) async -> String? {
        let outcome = await model.playlistsModel.create(name: name)
        guard case .done(let created) = outcome else { return outcome.failureText }
        onOpen(.playlist(created.playlist.id))
        return nil
    }
}

struct PlaylistsGrid: View {
    let list: PagedList<Playlist>

    var body: some View {
        PagedBody(
            list: list,
            failed: Strings.Library.Playlists.failed(reason:),
            retryAction: .libraryBrowsePlaylistsRetry,
            emptyText: Strings.Library.Playlists.empty
        ) { items in
            LazyVGrid(
                columns: [GridItem(.adaptive(minimum: 140), spacing: Tokens.Spacing.md)],
                spacing: Tokens.Spacing.lg
            ) {
                ForEach(items) { playlist in
                    NavigationLink(value: LibraryRoute.playlist(playlist.id)) {
                        CoverTile(
                            url: playlist.artworkURLs.first,
                            icon: Icon.playlist,
                            title: playlist.name,
                            line: LibraryDisplay.line(playlist)
                        )
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("playlist-\(playlist.name)")
                }
            }
        }
    }
}

struct AlbumsGrid: View {
    let list: PagedList<AlbumGroup>
    let isSearching: Bool

    var body: some View {
        PagedBody(
            list: list,
            failed: Strings.Library.Albums.failed(reason:),
            retryAction: .libraryBrowseAlbumsRetry,
            emptyText: isSearching
                ? Strings.Library.Albums.NoMatch.empty : Strings.Library.Albums.empty
        ) { items in
            LazyVGrid(
                columns: [GridItem(.adaptive(minimum: 140), spacing: Tokens.Spacing.md)],
                spacing: Tokens.Spacing.lg
            ) {
                ForEach(items) { album in
                    NavigationLink(value: LibraryRoute.album(GroupTarget(album))) {
                        CoverTile(
                            url: album.artworkURL,
                            icon: Icon.track,
                            title: album.album,
                            line: albumLine(album)
                        )
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("album-\(album.album)")
                }
            }
        }
    }

    private func albumLine(_ album: AlbumGroup) -> String {
        album.year.map { "\(album.artist) \u{00B7} \($0)" } ?? album.artist
    }
}

struct ArtistsGrid: View {
    let list: PagedList<ArtistGroup>
    let isSearching: Bool

    var body: some View {
        PagedBody(
            list: list,
            failed: Strings.Library.Artists.failed(reason:),
            retryAction: .libraryBrowseArtistsRetry,
            emptyText: isSearching
                ? Strings.Library.Artists.NoMatch.empty : Strings.Library.Artists.empty
        ) { items in
            LazyVGrid(
                columns: [GridItem(.adaptive(minimum: 100), spacing: Tokens.Spacing.md)],
                spacing: Tokens.Spacing.lg
            ) {
                ForEach(items) { artist in
                    NavigationLink(value: LibraryRoute.artist(GroupTarget(artist))) {
                        CoverTile(
                            url: artist.artworkURL,
                            icon: Icon.artistFilled,
                            title: artist.artist,
                            line: nil,
                            isRound: true
                        )
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("artist-\(artist.artist)")
                }
            }
        }
    }
}
