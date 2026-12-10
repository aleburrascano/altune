import AltuneLibrary
import SwiftUI

/// Picks the playlist some tracks go into, or makes a new one for them. `onFinished` gets what
/// to tell the person once it is done; a failure stays in the sheet so they can try again.
struct AddToPlaylistSheet: View {
    let playlists: PlaylistsModel
    let trackIDs: [String]
    let onFinished: (String) -> Void

    @State private var failure: String?
    @State private var isCreating = false

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                    newPlaylistRow
                    PagedBody(
                        list: playlists.list,
                        action: "load your playlists",
                        emptyText: "You have no playlists yet. Make one above."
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
            .navigationTitle("Add to playlist")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel") { dismiss() }
                }
            }
            .task { await playlists.list.loadIfNeeded() }
            .sheet(isPresented: $isCreating) {
                NameSheet(title: "New playlist", initial: "", submitLabel: "Create") { name in
                    await create(named: name)
                }
            }
        }
        .presentationDetents([.medium, .large])
    }

    private var newPlaylistRow: some View {
        Button {
            isCreating = true
        } label: {
            row(systemImage: "plus.circle.fill", title: "New playlist", line: nil)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("add-new-playlist")
    }

    private func pickRow(_ playlist: Playlist) -> some View {
        Button {
            Task { await add(to: playlist) }
        } label: {
            row(
                systemImage: "music.note.list", title: playlist.name,
                line: LibraryDisplay.line(playlist))
        }
        .buttonStyle(.plain)
        .disabled(playlists.isBusy)
        .accessibilityIdentifier("add-to-\(playlist.name)")
    }

    private func row(systemImage: String, title: String, line: String?) -> some View {
        HStack(spacing: Tokens.Spacing.md) {
            Image(systemName: systemImage)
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
