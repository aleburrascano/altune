import AltuneIcons
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct AlbumScreen: View {
    @State private var model: AlbumDetailModel

    init(target: DetailTarget, feature: SearchFeature) {
        _model = State(initialValue: feature.makeAlbumDetail(target))
    }

    var body: some View {
        DetailPage {
            DetailGate(
                resolution: model.resolution, kind: .album, retryAction: .albumDetailLoadRetry,
                onRetry: retry
            ) { hit in
                AlbumBody(hit: hit, model: model)
            }
        }
        .task { await model.load() }
        .onDisappear { model.stopPolling() }
        .refreshable { await model.refresh() }
    }

    private func retry() {
        Task { await model.retryLoad() }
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
                title: Strings.Library.Chip.Tracks.title,
                view: model.tracksView,
                emptyText: Strings.Search.Album.Tracks.empty,
                actions: model.rows,
                savesDisabled: model.saver.isSaving,
                retryAction: .albumDetailListRetry,
                settles: .albumTracks,
                onRetry: { Task { await model.tracks?.load() } }
            )
            LibraryTracksSection(library: model.library.tracks)
        }
    }

    private var controls: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: Tokens.Spacing.sm) { buttons }
            VStack(spacing: Tokens.Spacing.sm) { buttons }
        }
    }

    @ViewBuilder private var buttons: some View {
        ActionButton(.albumDetailTracksPlayAll) {
            model.playAll()
        } label: {
            Label(model.buttons.playTitle, systemImage: Icon.play.systemName)
        }
        .buttonStyle(PillButtonStyle(kind: .primary))
        .disabled(!model.buttons.canPlay)
        .accessibilityIdentifier("play-album")
        if let saveAllTitle = model.buttons.saveAllTitle {
            ActionButton(saveAllTitle, action: .albumDetailTracksSaveAll) {
                Task { await model.saveAll() }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .disabled(!model.buttons.canSaveAll)
            .accessibilityLabel(model.buttons.saveAllLabel)
            .accessibilityIdentifier("save-all")
        }
        FavoriteButton(row: model.rows.row(for: hit, at: 0), actions: model.rows)
    }

    @ViewBuilder private var notes: some View {
        if let message = model.saver.message {
            Text(message)
                .textStyle(.label)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.updatesFrequently)
        }
        if let note = model.buttons.saveToPlayNote {
            Text(note)
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .multilineTextAlignment(.center)
        }
        ActionMessages(failure: model.rows.listFailure, notice: model.rows.notice)
        if let failure = model.refreshFailure {
            ErrorNotice(message: failure)
        }
    }
}
