import AltuneSearch
import SwiftUI

struct AlbumScreen: View {
    @State private var model: AlbumDetailModel

    init(target: DetailTarget, feature: SearchFeature) {
        _model = State(initialValue: feature.makeAlbumDetail(target))
    }

    var body: some View {
        DetailPage {
            DetailGate(resolution: model.resolution, onRetry: retry) { hit in
                AlbumBody(hit: hit, model: model)
            }
        }
        .task { await model.load() }
        .onDisappear { model.stopPolling() }
        .refreshable { await model.refresh() }
    }

    private func retry() {
        Task {
            await model.resolution.retry()
            await model.load()
        }
    }
}

private struct AlbumBody: View {
    let hit: Hit
    let model: AlbumDetailModel

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing._2xl) {
            DetailHeader(
                title: hit.title,
                line: hit.line(enrichment: model.enrichment.enrichment),
                imageURL: hit.imageURL
            ) {
                if let note = hit.libraryCountText {
                    Text(note)
                        .textStyle(.label)
                        .foregroundStyle(palette.accentText)
                }
                controls
                notes
            }
            HitListSection(
                title: "Tracks",
                view: model.tracksView,
                emptyText: "No tracks found for this album.",
                actions: model.rows,
                savesDisabled: model.saver.isSaving,
                onRetry: { Task { await model.tracks?.load() } }
            )
            LibraryTracksSection(loader: model.library)
        }
    }

    private var controls: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: Tokens.Spacing.sm) { buttons }
            VStack(spacing: Tokens.Spacing.sm) { buttons }
        }
    }

    @ViewBuilder private var buttons: some View {
        Button {
            model.playAll()
        } label: {
            Label(playTitle, systemImage: "play.fill")
        }
        .buttonStyle(PillButtonStyle(kind: .primary))
        .disabled(model.playable.isEmpty)
        .accessibilityIdentifier("play-album")
        if !model.unsavedTracks.isEmpty {
            Button(saveAllTitle) { Task { await model.saveAll() } }
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .disabled(model.saver.isSaving)
                .accessibilityLabel(
                    "Save \(Format.count(model.unsavedTracks.count, noun: "track")) to your library"
                )
                .accessibilityIdentifier("save-all")
        }
        FavoriteButton(row: model.rows.row(for: hit, at: 0), actions: model.rows)
    }

    @ViewBuilder private var notes: some View {
        if let year = model.enrichment.enrichment.year(of: hit), year != hit.year {
            Text("Released \(String(year))")
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
        }
        if let message = model.saver.message {
            Text(message)
                .textStyle(.label)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.updatesFrequently)
        }
        if model.playable.isEmpty {
            Text("Save tracks to your library to play them here.")
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .multilineTextAlignment(.center)
        }
        ActionMessages(failure: model.rows.failure, notice: model.rows.notice)
    }

    private var playTitle: String {
        model.playable.isEmpty ? "Play" : "Play \(model.playable.count)"
    }

    private var saveAllTitle: String {
        model.saver.isSaving ? "Saving…" : "Save \(model.unsavedTracks.count)"
    }
}
