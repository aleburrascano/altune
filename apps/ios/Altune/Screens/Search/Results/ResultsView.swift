import AltunePlayerWiring
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct ResultsView: View {
    let model: ResultsModel
    let actions: RowActions

    @Environment(\.telemetry) private var telemetry
    @Environment(\.searchEvents) private var searchEvents

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            switch model.view {
            case .idle:
                EmptyView()
            case .loading:
                LoadingRow(label: Strings.Search.Results.Loading.status)
            case .error(let message):
                ErrorNotice(
                    message: message,
                    onRetry: { Task { await model.reload() } },
                    retryAction: .discoverRetry
                )
            case .empty:
                emptyNotice
            case .results:
                if let failure = model.refreshFailure {
                    ErrorNotice(message: failure)
                }
                loaded
            }
        }
        .onChange(of: model.announcement) { _, announcement in
            if !announcement.isEmpty { AccessibilityNotification.Announcement(announcement).post() }
        }
        .environment(\.rowAppeared) { [model] in model.rowAppeared() }
        .environment(\.resultTapped) { [telemetry, searchEvents, model] hit in
            ResultTaps.record(
                model.pick(hit), firstSearchID: model.page?.searchID, telemetry: telemetry,
                events: searchEvents)
        }
    }

    private var emptyNotice: some View {
        MutedText(Strings.Search.Results.NoMatch.empty(query: model.query))
    }

    private var loaded: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            FilterChips(
                filters: model.chips, selected: model.filter, onSelect: { model.select($0) })
            ActionMessages(failure: actions.listFailure, notice: actions.notice)
            switch model.filter {
            case .all:
                AllResultsView(model: model, actions: actions)
            case .unreleased:
                UnreleasedResultsView(
                    model: model, actions: actions, content: model.unreleasedList)
            case .track, .album, .artist:
                KindResultsView(model: model, actions: actions)
            }
        }
    }
}
