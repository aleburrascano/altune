import AltunePlayerWiring
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct ArtistScreen: View {
    @State private var model: ArtistDetailModel
    private let target: DetailTarget

    init(target: DetailTarget, feature: SearchFeature) {
        self.target = target
        _model = State(initialValue: feature.makeArtistDetail(target))
    }

    var body: some View {
        DetailPage {
            DetailGate(
                resolution: model.resolution, kind: .artist, retryAction: .artistDetailLoadRetry,
                onRetry: retry
            ) { hit in
                ArtistBody(hit: hit, model: model, target: target)
            }
        }
        .task { await model.load() }
        .refreshable { await model.refresh() }
    }

    private func retry() {
        Task { await model.retryLoad() }
    }
}

private struct ArtistBody: View {
    let hit: Hit
    let model: ArtistDetailModel
    let target: DetailTarget

    @Environment(\.palette) private var palette
    @Environment(\.searchEvents) private var searchEvents

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing._2xl) {
            DetailHeader(title: hit.title, line: hit.line, imageURL: hit.imageURL, isRound: true) {
                if let note = hit.libraryCountText {
                    Text(note)
                        .textStyle(.label)
                        .foregroundStyle(palette.accentText)
                }
                FavoriteButton(row: model.rows.row(for: hit, at: 0), actions: model.rows)
                ActionMessages(failure: model.rows.listFailure, notice: model.rows.notice)
                if let failure = model.refreshFailure {
                    ErrorNotice(message: failure)
                }
            }
            ForEach(model.sections) { section in
                VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                    HitListSection(
                        title: section.kind.title,
                        view: section.view,
                        emptyText: section.kind.emptyText,
                        actions: model.rows,
                        retryAction: .artistDetailListRetry,
                        onRetry: { Task { await model.content.load() } }
                    )
                    if section.isPartial {
                        MutedText(Strings.Search.List.Partial.status)
                    }
                }
            }
            UnreleasedRail(model: model, target: target)
            LibraryTracksSection(library: model.library.tracks)
        }
        .onChange(of: model.pageView, initial: true) { _, current in
            searchEvents?.listShown(current, settles: .artistContent, on: hit)
        }
    }
}

private struct UnreleasedRail: View {
    @Environment(\.openSearchRoute) private var openRoute
    let model: ArtistDetailModel
    let target: DetailTarget

    @Environment(\.palette) private var palette

    var body: some View {
        switch model.unreleasedRailState {
        case .checking:
            MutedText(Strings.Search.Unreleased.Checking.status)
        case .unavailable:
            ErrorNotice(
                message: Strings.Search.Unreleased.Unavailable.failed,
                onRetry: { Task { await model.unreleased?.load() } },
                retryAction: .artistDetailListRetry)
        case .stillChecking:
            MutedText(Strings.Search.Unreleased.StillChecking.status)
        case .hidden:
            EmptyView()
        case .shown:
            rail
        }
    }

    private var rail: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            SectionTitle(Strings.Search.Unreleased.title)
            ActionButton(.artistDetailUnreleasedOpen) {
                openRoute(.unreleased(target))
            } label: {
                Text(Strings.Search.Unreleased.SeeAllCount.action(count: model.unreleasedTotal))
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.accentText)
                    .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
            }
            .accessibilityIdentifier("unreleased-see-all")
            ForEach(model.unreleasedRail) { row in
                UnreleasedRowView(row: row, actions: model.rows)
            }
        }
    }
}
