import AltuneLibrary
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct AddTracksSheet: View {
    let playlistName: String
    let onFinished: (String) -> Void

    @State private var model: AddTracksModel
    @State private var text = ""

    @Environment(\.dismiss) private var dismiss
    @Environment(\.palette) private var palette

    init(
        feature: LibraryFeature,
        page: PlaylistDetailModel,
        onFinished: @escaping (String) -> Void
    ) {
        playlistName = page.playlist?.name ?? ""
        self.onFinished = onFinished
        _model = State(initialValue: feature.makeAddTracks(to: page))
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                    SearchBox(
                        prompt: Strings.Library.Search.placeholder,
                        text: $text,
                        onSubmit: {},
                        onClear: { text = "" },
                        clearAction: .discoverQueryClear
                    )
                    PagedBody(
                        list: model.tracks.list,
                        failed: Strings.Library.Tracks.failed(reason:),
                        retryAction: .playlistsAddTracksRetry,
                        emptyText: Strings.Library.Tracks.NoMatch.empty
                    ) { items in
                        ForEach(items) { track in
                            TrackRow(
                                track: track,
                                mode: .choosing(isChosen: model.isChosen(track.id)),
                                isBusy: false,
                                onTap: { model.toggle(track.id) },
                                menuItems: { EmptyView() }
                            )
                        }
                    }
                    if let failure = model.failure {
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
            .navigationTitle(Strings.Library.AddTracks.title(name: playlistName))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    ActionButton(Strings.Common.Cancel.action, action: .playlistsAddTracksCancel) {
                        dismiss()
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    if model.isAdding {
                        ProgressView()
                    } else {
                        ActionButton(
                            Strings.Library.AddTracks.action(count: model.chosen.count),
                            action: .playlistsTrackAdd, perform: add
                        )
                        .disabled(model.chosen.isEmpty)
                        .accessibilityIdentifier("add-tracks-submit")
                    }
                }
            }
            .task(id: text) { await model.search(text) }
            .onDisappear { model.stopPolling() }
        }
        .presentationDetents([.large])
    }

    private func add() {
        Task {
            guard let notice = await model.add() else { return }
            onFinished(notice)
            dismiss()
        }
    }
}
