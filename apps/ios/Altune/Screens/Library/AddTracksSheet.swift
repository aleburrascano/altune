import AltuneLibrary
import SwiftUI

/// Picks tracks from the library to put in one playlist. The choice survives a new search.
struct AddTracksSheet: View {
    let feature: LibraryFeature
    let page: PlaylistDetailModel
    let onFinished: (String) -> Void

    @State private var text = ""
    @State private var tracks: TrackListModel
    @State private var searched: String?
    @State private var chosen: [String] = []
    @State private var failure: String?
    @State private var isAdding = false

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette

    init(
        feature: LibraryFeature,
        page: PlaylistDetailModel,
        onFinished: @escaping (String) -> Void
    ) {
        self.feature = feature
        self.page = page
        self.onFinished = onFinished
        _tracks = State(initialValue: feature.makeTrackList(scope: .all))
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                    SearchBox(
                        prompt: "Search your library",
                        text: $text,
                        onSubmit: {},
                        onClear: { text = "" }
                    )
                    PagedBody(
                        list: tracks.list,
                        action: "load your tracks",
                        emptyText: "No tracks match."
                    ) { items in
                        ForEach(items) { track in
                            TrackRow(
                                track: track,
                                mode: .choosing(isChosen: chosen.contains(track.id)),
                                isBusy: false,
                                onTap: { toggle(track) },
                                menuItems: { EmptyView() }
                            )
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
            .scrollDismissesKeyboard(.interactively)
            .background(palette.canvas)
            .navigationTitle("Add tracks")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    if isAdding {
                        ProgressView()
                    } else {
                        Button("Add \(chosen.count)", action: add)
                            .disabled(chosen.isEmpty)
                            .accessibilityIdentifier("add-tracks-submit")
                    }
                }
            }
            .task(id: text) { await search() }
            .onDisappear { tracks.stopPolling() }
        }
        .presentationDetents([.large])
    }

    private func toggle(_ track: LibraryEntry) {
        if let index = chosen.firstIndex(of: track.id) {
            chosen.remove(at: index)
        } else {
            chosen.append(track.id)
        }
    }

    private func search() async {
        if !text.isEmpty {
            try? await Task.sleep(for: .milliseconds(300))
            guard !Task.isCancelled else { return }
        }
        let query = LibraryText.searchable(text)
        guard searched != query else { return }
        searched = query
        tracks.stopPolling()
        let next = feature.makeTrackList(scope: .all, query: query)
        tracks = next
        await next.load()
    }

    private func add() {
        guard !isAdding, !chosen.isEmpty else { return }
        isAdding = true
        failure = nil
        Task {
            let outcome = await page.add(chosen)
            isAdding = false
            if case .done(let result) = outcome {
                let name = page.playlist?.name ?? "the playlist"
                onFinished(PlaylistRules.addedText(result, playlistName: name))
                dismiss()
            } else {
                failure = outcome.failureText
            }
        }
    }
}
