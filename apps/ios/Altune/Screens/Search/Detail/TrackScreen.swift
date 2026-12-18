import AltuneLibrary
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct TrackScreen: View {
    @State private var model: TrackDetailModel

    init(target: DetailTarget, feature: SearchFeature) {
        _model = State(initialValue: feature.makeTrackDetail(target))
    }

    var body: some View {
        DetailPage {
            DetailGate(
                resolution: model.resolution, kind: .track, retryAction: .trackDetailLoadRetry,
                onRetry: retry
            ) { hit in
                TrackBody(hit: hit, model: model)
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

private struct TrackBody: View {
    let hit: Hit
    let model: TrackDetailModel

    @Environment(\.palette) private var palette

    private var enrichment: Enrichment {
        model.enrichment.enrichment
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing._2xl) {
            DetailHeader(
                title: hit.title,
                line: hit.line(enrichment: enrichment),
                imageURL: hit.imageURL
            ) {
                HitControls(row: model.rows.row(for: hit, at: 0), actions: model.rows)
                ActionMessages(failure: model.rows.failure, notice: model.rows.notice)
                Text(hit.saveState.explanation)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .multilineTextAlignment(.center)
                WrongAlbumButton(hit: hit, model: model.wrongAlbum)
            }
            FactsList(
                facts: hit.facts(enrichment: enrichment),
                guests: enrichment.guests(of: hit)
            )
            HitListSection(
                title: Strings.Search.Track.Related.title,
                view: model.relatedView,
                emptyText: Strings.Search.Track.Related.empty,
                actions: model.rows,
                retryAction: .trackDetailListRetry,
                settles: .relatedTracks,
                onRetry: { Task { await model.related.load() } }
            )
        }
    }
}

private struct WrongAlbumButton: View {
    let hit: Hit
    let model: WrongAlbumModel

    var body: some View {
        if hit.album != nil {
            VStack(spacing: Tokens.Spacing.sm) {
                ActionButton(.artistDetailWrongAlbumReport) {
                    Task { await model.report(hit) }
                } label: {
                    if model.state == .sending {
                        ProgressView()
                    } else {
                        Text(
                            model.state == .reported
                                ? Strings.Search.WrongAlbum.Thanks.status
                                : Strings.Search.WrongAlbum.action)
                    }
                }
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .disabled(model.state != .idle)
                .accessibilityIdentifier("wrong-album")
                if let failure = model.failure {
                    ErrorNotice(message: failure)
                }
            }
        }
    }
}

private struct FactsList: View {
    @Environment(\.openSearchRoute) private var openRoute
    let facts: [FactValue]
    let guests: [String]

    @Environment(\.palette) private var palette

    var body: some View {
        if !facts.isEmpty {
            VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
                ForEach(facts) { fact in
                    VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                        Text(fact.label)
                            .textStyle(.caption)
                            .foregroundStyle(palette.textSecondary)
                        value(of: fact)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
    }

    @ViewBuilder private func value(of fact: FactValue) -> some View {
        if fact.label == Strings.Library.Featuring.title {
            ForEach(guests, id: \.self) { guest in
                ActionButton(.trackDetailFeaturingOpen) {
                    openRoute(.featuring(FeaturedArtist(name: guest)))
                } label: {
                    Text(guest)
                        .textStyle(.body)
                        .foregroundStyle(palette.accentText)
                        .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
                }
                .buttonStyle(.plain)
                .accessibilityLabel(Strings.Search.Track.Featuring.label(name: guest))
                .accessibilityIdentifier("featuring-\(guest)")
            }
        } else {
            Text(fact.value)
                .textStyle(.body)
                .foregroundStyle(palette.textPrimary)
        }
    }
}
