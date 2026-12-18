import AltunePlayerWiring
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct ResultsView: View {
    let model: ResultsModel
    let actions: RowActions
    let onSearchInstead: (String) -> Void

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry
    @Environment(\.searchEvents) private var searchEvents

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            switch model.view {
            case .idle:
                EmptyView()
            case .loading:
                LoadingRow(label: Strings.Search.Results.Loading.status)
            case .error(let failure):
                ErrorNotice(
                    message: Strings.Search.Results.Search.failed(reason: failure.reason),
                    onRetry: { Task { await model.reload() } },
                    retryAction: .discoverRetry
                )
            case .empty:
                emptyNotice
            case .results:
                loaded
            }
        }
        .onChange(of: model.announcement) { _, announcement in
            if !announcement.isEmpty { AccessibilityNotification.Announcement(announcement).post() }
        }
        .environment(\.rowAppeared) { [model] in model.rowAppeared() }
        .environment(\.resultTapped) { [telemetry, searchEvents, model] hit in
            DetailEntryEvents.resultTapped(
                telemetry, searchEvents, hit: hit, searchID: model.firstPage?.searchID)
            let pick = model.pick(hit)
            DetailEntryEvents.resultPicked(searchEvents, pick)
            telemetry.record(
                ResultClicks.event(tapped: hit, among: pick.among, searchID: pick.searchID))
        }
    }

    private var emptyNotice: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            MutedText(Strings.Search.Results.NoMatch.empty(query: model.query))
            correction
        }
    }

    private var loaded: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            correction
            if model.firstPage?.isPartial == true {
                MutedText(Strings.Search.Results.Partial.failed)
            }
            FilterChips(
                filters: model.chips, selected: model.filter, onSelect: { model.select($0) })
            ActionMessages(failure: actions.listFailure, notice: actions.notice)
            switch model.filter {
            case .all:
                AllResultsView(model: model, actions: actions)
            case .unreleased:
                UnreleasedResultsView(model: model, actions: actions, isPreview: false)
            case .track, .album, .artist:
                KindResultsView(model: model, actions: actions, filter: model.filter)
            }
        }
    }

    @ViewBuilder private var correction: some View {
        if let correction = model.correction {
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text(Strings.Search.Results.Corrected.status(query: correction.corrected))
                    .textStyle(.body)
                    .foregroundStyle(palette.textPrimary)
                ActionButton(
                    Strings.Search.Results.Original.action(query: correction.original),
                    action: .discoverOriginalSearch
                ) {
                    onSearchInstead(correction.original)
                }
                .textStyle(.bodyStrong)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
            }
        }
    }
}
