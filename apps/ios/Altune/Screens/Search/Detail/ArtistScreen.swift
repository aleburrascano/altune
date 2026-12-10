import AltuneSearch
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
            DetailGate(resolution: model.resolution, onRetry: retry) { hit in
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
                ActionMessages(failure: model.rows.failure, notice: model.rows.notice)
            }
            HitListSection(
                title: "Top tracks",
                view: model.topTracks,
                emptyText: "No top tracks found.",
                actions: model.rows,
                onRetry: { Task { await model.content.load() } }
            )
            HitListSection(
                title: "Albums",
                view: model.albums,
                emptyText: "No albums found.",
                actions: model.rows,
                onRetry: { Task { await model.content.load() } }
            )
            UnreleasedRail(model: model, target: target)
            LibraryTracksSection(loader: model.library)
        }
    }
}

private struct UnreleasedRail: View {
    let model: ArtistDetailModel
    let target: DetailTarget

    @Environment(\.palette) private var palette

    var body: some View {
        if let loader = model.unreleased {
            switch loader.state {
            case .loading:
                MutedText("Checking for unreleased tracks…")
            case .failed:
                MutedText("Unreleased tracks aren't available right now.")
            case .loaded(let list):
                loaded(list)
            }
        }
    }

    @ViewBuilder private func loaded(_ list: UnreleasedList) -> some View {
        if list.items.isEmpty {
            if list.isPending {
                MutedText("Still checking for unreleased tracks. Check back in a moment.")
            }
        } else {
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                SectionTitle("Unreleased")
                NavigationLink(value: SearchRoute.unreleased(target)) {
                    Text("See all (\(model.unreleasedTotal))")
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
