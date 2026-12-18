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
        Task {
            await model.resolution.retry()
            await model.load()
        }
    }
}

private struct ArtistBody: View {
    let hit: Hit
    let model: ArtistDetailModel
    let target: DetailTarget

    @Environment(\.palette) private var palette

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
            }
            HitListSection(
                title: Strings.Search.Artist.TopTracks.title,
                view: model.topTracks,
                emptyText: Strings.Search.Artist.TopTracks.empty,
                actions: model.rows,
                retryAction: .artistDetailListRetry,
                settles: .artistContent,
                onRetry: { Task { await model.content.load() } }
            )
            ForEach(model.releaseSections) { section in
                HitListSection(
                    title: section.group.title,
                    view: section.view,
                    emptyText: Strings.Search.Artist.Albums.empty,
                    actions: model.rows,
                    retryAction: .artistDetailListRetry,
                    onRetry: { Task { await model.content.load() } }
                )
            }
            UnreleasedRail(model: model, target: target)
            LibraryTracksSection(loader: model.library)
        }
    }
}

private struct UnreleasedRail: View {
    @Environment(\.openSearchRoute) private var openRoute
    let model: ArtistDetailModel
    let target: DetailTarget

    @Environment(\.palette) private var palette

    var body: some View {
        if let loader = model.unreleased {
            switch loader.state {
            case .loading:
                MutedText(Strings.Search.Unreleased.Checking.status)
            case .failed:
                ErrorNotice(
                    message: Strings.Search.Unreleased.Unavailable.failed,
                    onRetry: { Task { await loader.load() } },
                    retryAction: .artistDetailListRetry)
            case .loaded(let list):
                loaded(list)
            }
        }
    }

    @ViewBuilder private func loaded(_ list: UnreleasedList) -> some View {
        if list.items.isEmpty {
            if list.isPending {
                MutedText(Strings.Search.Unreleased.StillChecking.status)
            }
        } else {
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
}
