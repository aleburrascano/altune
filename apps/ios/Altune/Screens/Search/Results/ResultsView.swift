import AltunePlayerWiring
import AltuneSearch
import AltuneStrings
import SwiftUI

struct ResultsView: View {
    private static let chipOrder: [ResultsFilter] = [.all, .album, .track, .artist]

    let model: ResultsModel
    let actions: RowActions
    let onSearchInstead: (String) -> Void

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            switch model.view {
            case .idle:
                EmptyView()
            case .loading:
                LoadingRow(label: Strings.Search.Results.Loading.status)
            case .error(let failure):
                ErrorNotice(
                    message: failure.message(whileTrying: "search"),
                    onRetry: { Task { await model.reload() } }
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
        .environment(\.resultTapped) { [telemetry, model] hit in
            telemetry.record(
                ResultClicks.event(
                    tapped: hit, among: model.hits, searchID: model.firstPage?.searchID))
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
                MutedText("Some results may be missing. A music source did not answer in time.")
            }
            FilterChips(filters: chips, selected: model.filter, onSelect: { model.select($0) })
            ActionMessages(failure: actions.failure, notice: actions.notice)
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
                Button(Strings.Search.Results.Original.action(query: correction.original)) {
                    onSearchInstead(correction.original)
                }
                .textStyle(.bodyStrong)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
            }
        }
    }

    private var chips: [ResultsFilter] {
        let hasUnreleased = model.unreleased.value?.isEmpty == false
        return hasUnreleased || model.filter == .unreleased
            ? Self.chipOrder + [.unreleased] : Self.chipOrder
    }
}
