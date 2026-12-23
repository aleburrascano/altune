import AltuneIcons
import AltuneLibrary
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct AddToPlaylistSheet: View {
    let playlists: PlaylistsModel
    let trackIDs: [String]
    let onFinished: (String) -> Void

    @State private var failure: String?
    @State private var showsNewPlaylist = false

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                    newPlaylistRow
                    PagedBody(
                        list: playlists.list,
                        failed: Strings.Library.Playlists.failed(reason:),
                        retryAction: .playlistsPickerRetry,
                        emptyText: Strings.Library.AddToPlaylist.empty
                    ) { items in
                        ForEach(items) { playlist in
                            pickRow(playlist)
                        }
                    }
                    if let failure {
                        Text(failure)
                            .textStyle(.label)
                            .foregroundStyle(palette.danger)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
                .padding(Tokens.Spacing.lg)
            }
            .background(palette.canvas)
            .navigationTitle(Strings.Library.AddToPlaylist.title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    ActionButton(Strings.Common.Cancel.action, action: .playlistsPickerCancel) {
                        dismiss()
                    }
                }
            }
            .task { await playlists.list.loadIfNeeded() }
            .sheet(isPresented: $showsNewPlaylist) {
                NameSheet(
                    title: Strings.Library.Playlist.New.title, initial: "",
                    submitLabel: Strings.Library.Name.Create.action, action: .playlistsCreate
                ) { name in
                    await create(named: name)
                }
            }
        }
        .presentationDetents([.medium, .large])
    }

    private var newPlaylistRow: some View {
        ActionButton(.playlistsNewOpen) {
            showsNewPlaylist = true
        } label: {
            row(icon: Icon.addCircleFilled, title: Strings.Library.Playlist.New.action, line: nil)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("add-new-playlist")
    }

    private func pickRow(_ playlist: Playlist) -> some View {
        ActionButton(.playlistsTrackAdd) {
            Task { await add(to: playlist) }
        } label: {
            row(
                icon: Icon.playlist, title: playlist.name,
                line: LibraryDisplay.line(playlist))
        }
        .buttonStyle(.plain)
        .disabled(playlists.isBusy)
        .accessibilityIdentifier("add-to-\(playlist.name)")
    }

    private func row(icon: Icon, title: String, line: String?) -> some View {
        HStack(spacing: Tokens.Spacing.md) {
            Image(systemName: icon.systemName)
                .font(.system(size: 22))
                .foregroundStyle(palette.accentText)
                .frame(width: Tokens.Size.touchTarget)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(title)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                if let line {
                    Text(line)
                        .textStyle(.label)
                        .foregroundStyle(palette.textSecondary)
                }
            }
            Spacer(minLength: 0)
        }
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }

    private func add(to playlist: Playlist) async {
        failure = nil
        let outcome = await playlists.addTracks(trackIDs, to: playlist)
        if case .done(let result) = outcome {
            onFinished(PlaylistRules.addedText(result, playlistName: playlist.name))
            dismiss()
        } else {
            failure = outcome.failureText
        }
    }

    private func create(named name: String) async -> String? {
        let outcome = await playlists.create(name: name, adding: trackIDs)
        guard case .done(let created) = outcome else { return outcome.failureText }
        onFinished(created.text)
        dismiss()
        return nil
    }
}
