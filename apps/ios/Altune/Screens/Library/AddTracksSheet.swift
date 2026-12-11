import AltuneLibrary
import AltuneStrings
import SwiftUI

struct AddTracksSheet: View {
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
        self.onFinished = onFinished
        _model = State(initialValue: feature.makeAddTracks(to: page))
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
                        list: model.tracks.list,
                        action: "load your tracks",
                        emptyText: "No tracks match."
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
            .navigationTitle("Add tracks")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(Strings.Common.Cancel.action) { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    if model.isAdding {
                        ProgressView()
                    } else {
                        Button("Add \(model.chosen.count)", action: add)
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
